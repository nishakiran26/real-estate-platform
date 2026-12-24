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
	"github.com/rera/property-platform/backend/internal/validators"
	"github.com/rera/property-platform/backend/pkg/logger"
)

// LeadService handles general enquiries, which go to the administrators rather
// than to a property owner.
type LeadService struct {
	crm      *CRMService
	notifier *notification.Dispatcher
	cfg      *config.Config
}

func NewLeadService(crm *CRMService, notifier *notification.Dispatcher, cfg *config.Config) *LeadService {
	return &LeadService{crm: crm, notifier: notifier, cfg: cfg}
}

// Create files a general enquiry in the CRM, on the customer's existing
// profile when the mobile number is already known, and emails the configured
// administrator address. The CRM notifies the administrators in the console.
func (s *LeadService) Create(ctx context.Context, req dto.CreateLeadRequest, v Visitor) (*dto.LeadResponse, error) {
	// The homepage popup exists to capture a budget; without it the lead is
	// not worth following up, so the form marks it required too.
	if req.Source == models.LeadSourceHomePopup && strings.TrimSpace(req.Budget) == "" {
		return nil, Invalid("Please select your budget")
	}
	if s.crm == nil {
		return nil, Internal("save enquiry", errors.New("CRM is not configured"))
	}
	lead, err := s.crm.Capture(ctx, LeadCapture{
		Source: req.Source, Name: req.Name, Mobile: req.Mobile, Email: req.Email,
		Requirement: req.Requirement, Purpose: req.Purpose, Budget: req.Budget,
		Location: req.Location, Message: req.Message, Visitor: v,
	})
	if err != nil {
		return nil, err
	}
	if lead == nil {
		return nil, Invalid("Please give your mobile number")
	}
	s.emailAdmin(ctx, req)
	return &dto.LeadResponse{
		ID: lead.ID, LeadID: lead.Code(), Requirement: lead.Requirement, Purpose: lead.Purpose,
		Budget: lead.Budget, Location: lead.Location, Name: lead.Name, Mobile: lead.Mobile,
		Email: lead.Email, Source: req.Source, Stage: lead.Stage, CreatedAt: formatTime(lead.CreatedAt),
	}, nil
}

// emailAdmin sends a copy of the enquiry to LEAD_NOTIFY_EMAIL, when set.
// Delivery problems are logged, never shown to the visitor, whose enquiry is
// already saved.
func (s *LeadService) emailAdmin(ctx context.Context, req dto.CreateLeadRequest) {
	to := strings.TrimSpace(s.cfg.App.LeadEmail)
	if to == "" {
		return
	}
	name := strings.TrimSpace(req.Name)
	title := "New enquiry: " + name
	body := fmt.Sprintf("%s (%s) left an enquiry from the %s form.", name, validators.NormalizeMobile(req.Mobile), leadSourceLabel(req.Source))
	if summary := strings.Join(nonEmpty(req.Requirement, req.Budget), ", "); summary != "" {
		body += " Looking for: " + summary + "."
	}
	msg := notification.Message{
		To:      to,
		Subject: title,
		Body: body + "\n\n" + strings.Join(nonEmpty(
			"Name: "+name,
			"Mobile: "+validators.NormalizeMobile(req.Mobile),
			optionalLine("Email", req.Email),
			optionalLine("Requirement", req.Requirement),
			optionalLine("Budget", req.Budget),
			optionalLine("Preferred location", req.Location),
			optionalLine("Message", req.Message),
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
