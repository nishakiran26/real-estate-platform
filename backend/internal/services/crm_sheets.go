package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/rera/property-platform/backend/internal/dto"
	"github.com/rera/property-platform/backend/internal/models"
	"github.com/rera/property-platform/backend/pkg/logger"
)

// The Google Sheets copy of the CRM.
//
// Leads are written through a small Google Apps Script web app attached to
// the sheet (docs/google-sheets-sync.md). The script updates the row whose
// Lead ID matches and appends a row only for a Lead ID it has not seen, under
// a lock, so a lead is never written twice however often it is sent.
//
// A lead is sent when it changes. Each lead carries a version number; the
// sync records the version it wrote, so a lead edited while a sync is in
// flight is simply sent again on the next run.

const (
	sheetBatchSize = 50
	sheetMaxBatch  = 20 // batches per run: 1,000 leads
	// failureNoticeGap is how often a sync that keeps failing tells the
	// administrators again.
	failureNoticeGap = 6 * time.Hour
)

// sheetHeaders are the sheet's columns. The script writes them as the first
// row, so adding a column here adds it to the sheet.
var sheetHeaders = []string{
	"Lead ID", "Lead Date", "Customer Name", "Mobile Number", "Email", "Lead Source",
	"Property Type", "Preferred Location", "Budget", "Property / Project",
	"Call Status", "Lead Stage", "Sub-Status / Outcome", "Priority",
	"Planned Site Visit Day", "Site Visit / Revisit Date", "Next Follow-up Date",
	"Assigned Sales Executive", "Client Remarks", "Latest Note", "Enquiries", "Last Updated",
}

// SheetsEnabled reports whether a Google Sheet is connected.
func (s *CRMService) SheetsEnabled() bool {
	return strings.TrimSpace(s.cfg.CRM.SheetsWebhookURL) != ""
}

// SheetStatus reports how the sync is doing.
func (s *CRMService) SheetStatus(ctx context.Context) (dto.SheetSyncStatus, error) {
	st, err := s.repo.SheetStatus(ctx)
	if err != nil {
		return dto.SheetSyncStatus{}, Internal("read sync status", err)
	}
	out := dto.SheetSyncStatus{Enabled: s.SheetsEnabled(), Pending: st.Pending, Failing: st.Failing, LastError: st.LastError}
	if st.LastSyncedAt != nil {
		out.LastSyncedAt = formatTime(*st.LastSyncedAt)
	}
	return out, nil
}

// ResyncAll sends every lead again, for a new or cleared sheet.
func (s *CRMService) ResyncAll(ctx context.Context) error {
	if err := s.repo.ResyncAll(ctx); err != nil {
		return Internal("queue leads for sync", err)
	}
	return nil
}

// SyncSheets sends every changed lead that is due. With force, leads waiting
// to retry after a failure are sent now too.
func (s *CRMService) SyncSheets(ctx context.Context, force bool) (dto.SheetSyncResult, error) {
	var result dto.SheetSyncResult
	if !s.SheetsEnabled() {
		return result, Invalid("Google Sheets is not connected. Set GOOGLE_SHEETS_WEBHOOK_URL on the server first.")
	}
	sheetSyncMu.Lock()
	defer sheetSyncMu.Unlock()

	due := s.now()
	if force {
		due = due.Add(24 * time.Hour * 365)
	}
	for batch := 0; batch < sheetMaxBatch; batch++ {
		leads, err := s.repo.PendingSheetLeads(ctx, due, sheetBatchSize)
		if err != nil {
			return result, Internal("load leads to sync", err)
		}
		if len(leads) == 0 {
			break
		}
		if err := s.sendBatch(ctx, leads); err != nil {
			ids := make([]uint, 0, len(leads))
			maxAttempts := 0
			for _, l := range leads {
				ids = append(ids, l.ID)
				if l.SheetAttempts > maxAttempts {
					maxAttempts = l.SheetAttempts
				}
			}
			// Retry after 1, 2, 4 … minutes, at most an hour apart.
			wait := time.Duration(1<<min(maxAttempts, 6)) * time.Minute
			if wait > time.Hour {
				wait = time.Hour
			}
			if markErr := s.repo.MarkSheetFailed(ctx, ids, err.Error(), s.now().Add(wait)); markErr != nil {
				logger.Log.Warn("could not record sheet sync failure", "error", markErr)
			}
			result.Failed += len(leads)
			result.Error = err.Error()
			s.noticeFailure(ctx, err)
			return result, nil
		}
		at := s.now()
		for _, l := range leads {
			if err := s.repo.MarkSheetSynced(ctx, l.ID, l.Version, at); err != nil {
				logger.Log.Warn("could not record sheet sync", "lead_id", l.ID, "error", err)
			}
		}
		result.Synced += len(leads)
		if len(leads) < sheetBatchSize {
			break
		}
	}
	if result.Synced > 0 {
		failureNoticeMu.Lock()
		lastFailureNotice = time.Time{}
		failureNoticeMu.Unlock()
	}
	return result, nil
}

type sheetRequest struct {
	Secret  string     `json:"secret"`
	Sheet   string     `json:"sheet"`
	Headers []string   `json:"headers"`
	Rows    [][]string `json:"rows"`
}

type sheetResponse struct {
	OK      bool   `json:"ok"`
	Error   string `json:"error"`
	Written int    `json:"written"`
}

func (s *CRMService) sendBatch(ctx context.Context, leads []models.Lead) error {
	rows := make([][]string, 0, len(leads))
	for i := range leads {
		rows = append(rows, s.sheetRow(ctx, &leads[i]))
	}
	body, err := json.Marshal(sheetRequest{
		Secret: s.cfg.CRM.SheetsSecret, Sheet: s.cfg.CRM.SheetName, Headers: sheetHeaders, Rows: rows,
	})
	if err != nil {
		return fmt.Errorf("encode rows: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.CRM.SheetsWebhookURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("the Google Sheets web app address is not valid: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	// Apps Script answers a POST with a redirect to the result, which the
	// client follows with a GET; that is how the web app is meant to be used.
	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("could not reach Google Sheets: %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Google Sheets answered %d: %s", resp.StatusCode, clip(strings.TrimSpace(string(raw)), 200))
	}
	var out sheetResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		// An HTML page here is usually Google's sign-in page: the web app was
		// not deployed for "Anyone".
		return fmt.Errorf("Google Sheets sent an unexpected answer; check the web app is deployed with access for Anyone")
	}
	if !out.OK {
		msg := strings.TrimSpace(out.Error)
		if msg == "" {
			msg = "unknown error"
		}
		return fmt.Errorf("Google Sheets refused the update: %s", msg)
	}
	return nil
}

func (s *CRMService) sheetRow(ctx context.Context, l *models.Lead) []string {
	latest := ""
	if n, err := s.repo.LatestNote(ctx, l.ID); err == nil {
		latest = n.CreatedAt.In(crmZone).Format("02 Jan 2006 15:04") + " – " + n.Body
	}
	visit, followUp := "", ""
	if l.SiteVisitDate != nil {
		visit = l.SiteVisitDate.Format("02 Jan 2006")
	}
	if l.NextFollowUpAt != nil {
		followUp = l.NextFollowUpAt.In(crmZone).Format("02 Jan 2006 15:04")
	}
	assigned, property := "", ""
	if l.AssignedTo != nil {
		assigned = l.AssignedTo.FullName
	}
	if l.Property != nil {
		property = l.Property.Name
	}
	callStatus, priority := "", ""
	if l.CallStatus != "" {
		callStatus = humanizeEnum(l.CallStatus)
	}
	if l.Priority != "" {
		priority = humanizeEnum(l.Priority)
	}
	row := []string{
		l.Code(), l.CreatedAt.In(crmZone).Format("02 Jan 2006 15:04"), l.Name, l.Mobile, l.Email,
		leadSourceName(l.Source), l.PropertyType, l.Location, l.Budget, property,
		callStatus, stageLabel(l.Stage), l.SubStatus, priority,
		l.PlannedVisitDay, visit, followUp, assigned, l.Remarks, latest,
		strconv.Itoa(l.EnquiryCount), l.UpdatedAt.In(crmZone).Format("02 Jan 2006 15:04"),
	}
	for i := range row {
		row[i] = sheetCell(row[i])
	}
	return row
}

// sheetCell keeps a value as text. A cell starting with = + - or @ would be
// read by Sheets as a formula, which a customer could use to run one.
func sheetCell(v string) string {
	v = clip(v, 5000)
	if v != "" && strings.ContainsRune("=+-@", rune(v[0])) {
		return "'" + v
	}
	return v
}

// noticeFailure tells the administrators the sync is failing, at most once
// every few hours while it keeps failing.
func (s *CRMService) noticeFailure(ctx context.Context, cause error) {
	failureNoticeMu.Lock()
	if !lastFailureNotice.IsZero() && s.now().Sub(lastFailureNotice) < failureNoticeGap {
		failureNoticeMu.Unlock()
		return
	}
	lastFailureNotice = s.now()
	failureNoticeMu.Unlock()

	logger.Log.Error("Google Sheets sync failed", "error", cause)
	s.notifyAdmins(ctx, nil, "Google Sheets sync failed",
		"Leads could not be copied to Google Sheets: "+cause.Error()+". They will be sent again automatically; you can also press Sync now on the CRM page.",
		"/admin/crm?tab=sheets")
}

// RunWorker does the CRM's background work once: copy older enquiries in,
// send due follow-up reminders and sync the sheet.
func (s *CRMService) RunWorker(ctx context.Context) {
	if n, err := s.SendFollowUpReminders(ctx); err != nil {
		logger.Log.Error("follow-up reminders failed", "error", err)
	} else if n > 0 {
		logger.Log.Info("follow-up reminders sent", "count", n)
	}
	if s.SheetsEnabled() {
		if res, err := s.SyncSheets(ctx, false); err != nil {
			logger.Log.Error("Google Sheets sync failed", "error", err)
		} else if res.Synced > 0 || res.Failed > 0 {
			logger.Log.Info("Google Sheets sync", "synced", res.Synced, "failed", res.Failed)
		}
	}
}
