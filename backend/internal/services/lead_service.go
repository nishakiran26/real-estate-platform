package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/rera/property-platform/backend/internal/config"
	"github.com/rera/property-platform/backend/internal/dto"
	"github.com/rera/property-platform/backend/internal/models"
	"github.com/rera/property-platform/backend/internal/notification"
	"github.com/rera/property-platform/backend/internal/repositories"
	"github.com/rera/property-platform/backend/internal/validators"
	"github.com/rera/property-platform/backend/pkg/logger"
)

// LeadService handles general enquiries, which go to the administrators rather
// than to a property owner.
type LeadService struct {
	leads    repositories.LeadRepository
	users    repositories.UserRepository
	accounts repositories.AccountRepository
	notifier *notification.Dispatcher
	cfg      *config.Config
}

func NewLeadService(
	leads repositories.LeadRepository,
	users repositories.UserRepository,
	accounts repositories.AccountRepository,
	notifier *notification.Dispatcher,
	cfg *config.Config,
) *LeadService {
	return &LeadService{leads: leads, users: users, accounts: accounts, notifier: notifier, cfg: cfg}
}

// Create stores a general enquiry and tells every administrator about it.
func (s *LeadService) Create(ctx context.Context, req dto.CreateLeadRequest, v Visitor) (*dto.LeadResponse, error) {
	// The homepage popup exists to capture a budget; without it the lead is
	// not worth following up, so the form marks it required too.
	if req.Source == models.LeadSourceHomePopup && strings.TrimSpace(req.Budget) == "" {
		return nil, Invalid("Please select your budget")
	}

	lead := &models.Lead{
		Requirement: strings.TrimSpace(req.Requirement),
		Purpose:     strings.ToUpper(strings.TrimSpace(req.Purpose)),
		Budget:      strings.TrimSpace(req.Budget),
		Location:    strings.TrimSpace(req.Location),
		Name:        strings.TrimSpace(req.Name),
		Mobile:      validators.NormalizeMobile(req.Mobile),
		Email:       strings.ToLower(strings.TrimSpace(req.Email)),
		Message:     strings.TrimSpace(req.Message),
		Source:      req.Source,
		Status:      models.LeadStatusNew,
		UserID:      v.UserID,
		IPAddress:   v.IP,
	}
	if err := s.leads.Create(ctx, lead); err != nil {
		return nil, Internal("save enquiry", err)
	}
	s.notifyAdmins(ctx, lead)

	resp := ToLeadResponse(lead)
	return &resp, nil
}

// notifyAdmins puts the lead in every administrator's notification list and
// emails the configured administrator address. Delivery problems are logged,
// never shown to the visitor, whose enquiry is already saved.
func (s *LeadService) notifyAdmins(ctx context.Context, lead *models.Lead) {
	title := "New enquiry: " + lead.Name
	summary := strings.TrimSpace(strings.Join(nonEmpty(lead.Requirement, lead.Budget), ", "))
	body := fmt.Sprintf("%s (%s) left an enquiry from the %s form.", lead.Name, lead.Mobile, leadSourceLabel(lead.Source))
	if summary != "" {
		body += " Looking for: " + summary + "."
	}

	admins, _, err := s.users.List(ctx, repositories.UserFilter{RoleCode: "ADMIN", Limit: 50})
	if err != nil {
		logger.Log.Warn("could not load administrators for lead notification", "error", err)
	}
	for _, admin := range admins {
		if err := s.accounts.CreateNotification(ctx, &models.Notification{
			UserID: admin.ID, Type: models.NotificationTypeInApp,
			Title: title, Message: body, Link: "/admin/inquiries?tab=general",
		}); err != nil {
			logger.Log.Warn("could not create lead notification", "user_id", admin.ID, "error", err)
		}
	}

	to := strings.TrimSpace(s.cfg.App.LeadEmail)
	if to == "" {
		return
	}
	msg := notification.Message{
		To:      to,
		Subject: title,
		Body: body + "\n\n" + strings.Join(nonEmpty(
			"Name: "+lead.Name,
			"Mobile: "+lead.Mobile,
			optionalLine("Email", lead.Email),
			optionalLine("Requirement", lead.Requirement),
			optionalLine("Budget", lead.Budget),
			optionalLine("Preferred location", lead.Location),
			optionalLine("Message", lead.Message),
		), "\n"),
	}
	// Sent in the background: a slow mail server must not hold up the visitor.
	go func() {
		sendCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
		defer cancel()
		if err := s.notifier.Send(sendCtx, notification.ChannelEmail, msg); err != nil {
			logger.Log.Error("lead email to administrator failed", "error", err)
		}
	}()
}

// List returns general enquiries for the administrator, newest first.
func (s *LeadService) List(ctx context.Context, q dto.LeadListQuery) ([]dto.LeadResponse, *dto.Meta, error) {
	page, perPage := normalizePage(q.Page, q.PerPage)
	list, total, err := s.leads.List(ctx, repositories.LeadFilter{
		Status: strings.ToUpper(strings.TrimSpace(q.Status)),
		Source: strings.ToUpper(strings.TrimSpace(q.Source)),
		Search: strings.TrimSpace(q.Search),
		Offset: (page - 1) * perPage, Limit: perPage,
	})
	if err != nil {
		return nil, nil, Internal("load enquiries", err)
	}
	out := make([]dto.LeadResponse, 0, len(list))
	for i := range list {
		out = append(out, ToLeadResponse(&list[i]))
	}
	return out, newMeta(page, perPage, total), nil
}

// Update records how the administrator followed the enquiry up.
func (s *LeadService) Update(ctx context.Context, id uint, req dto.UpdateLeadRequest) (*dto.LeadResponse, error) {
	if err := s.leads.UpdateFields(ctx, id, map[string]any{
		"status": req.Status, "remarks": strings.TrimSpace(req.Remarks),
	}); err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, NotFound("Enquiry not found")
		}
		return nil, Internal("update enquiry", err)
	}
	lead, err := s.leads.Get(ctx, id)
	if err != nil {
		return nil, Internal("load enquiry", err)
	}
	resp := ToLeadResponse(lead)
	return &resp, nil
}

// CountNew is the number of enquiries nobody has picked up yet.
func (s *LeadService) CountNew(ctx context.Context) (int64, error) {
	n, err := s.leads.CountByStatus(ctx, models.LeadStatusNew)
	if err != nil {
		return 0, Internal("count enquiries", err)
	}
	return n, nil
}

// ToLeadResponse maps a lead onto its API shape.
func ToLeadResponse(l *models.Lead) dto.LeadResponse {
	return dto.LeadResponse{
		ID: l.ID, Requirement: l.Requirement, Purpose: l.Purpose, Budget: l.Budget, Location: l.Location,
		Name: l.Name, Mobile: l.Mobile, Email: l.Email, Message: l.Message,
		Source: l.Source, Status: l.Status, Remarks: l.Remarks,
		CreatedAt: formatTime(l.CreatedAt),
	}
}

func leadSourceLabel(source string) string {
	switch source {
	case models.LeadSourceHomePopup:
		return "homepage"
	case models.LeadSourceBroker:
		return "broker"
	case models.LeadSourceContact:
		return "contact"
	default:
		return strings.ToLower(source)
	}
}

func optionalLine(label, value string) string {
	if strings.TrimSpace(value) == "" {
		return ""
	}
	return label + ": " + value
}

func nonEmpty(values ...string) []string {
	out := make([]string, 0, len(values))
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			out = append(out, v)
		}
	}
	return out
}
