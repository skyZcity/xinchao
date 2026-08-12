package membership

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/stripe/stripe-go/v74"
	"github.com/stripe/stripe-go/v74/checkout/session"
	"github.com/stripe/stripe-go/v74/webhook"
)

var ErrStripeNotConfigured = errors.New("stripe not configured")

type Service struct {
	repo       *Repository
	stripeKey  string
	priceID    string
	webhookSec string
}

func NewService(repo *Repository, stripeKey, priceID, webhookSec string) *Service {
	if stripeKey != "" {
		stripe.Key = stripeKey
	}
	return &Service{
		repo:       repo,
		stripeKey:  stripeKey,
		priceID:    priceID,
		webhookSec: webhookSec,
	}
}

func (s *Service) GetStatus(userID int64) (*MembershipStatus, error) {
	sub, err := s.repo.GetOrCreate(userID)
	if err != nil {
		return nil, err
	}

	// Reset daily messages if new day
	if sub.LastMessageDate != nil {
		lastDate := sub.LastMessageDate.Truncate(24 * time.Hour)
		today := time.Now().Truncate(24 * time.Hour)
		if !lastDate.Equal(today) {
			sub.MessagesToday = 0
		}
	}

	limit := FreeMessagesLimit
	if sub.Plan == PlanPro {
		limit = -1
	}

	canSend := sub.Plan == PlanPro || sub.MessagesToday < FreeMessagesLimit

	var expiredStr *string
	if sub.ExpiredAt != nil {
		str := sub.ExpiredAt.Format("2006-01-02")
		expiredStr = &str
	}

	return &MembershipStatus{
		Plan:           sub.Plan,
		MessagesToday:  sub.MessagesToday,
		MessagesLimit:  limit,
		CanSendMessage: canSend,
		ExpiredAt:      expiredStr,
	}, nil
}

func (s *Service) CreateCheckoutSession(userID int64, successURL, cancelURL string) (string, error) {
	if s.stripeKey == "" || s.priceID == "" {
		return "", ErrStripeNotConfigured
	}

	params := &stripe.CheckoutSessionParams{
		PaymentMethodTypes: stripe.StringSlice([]string{"card"}),
		LineItems: []*stripe.CheckoutSessionLineItemParams{
			{
				Price:    stripe.String(s.priceID),
				Quantity: stripe.Int64(1),
			},
		},
		Mode:       stripe.String("subscription"),
		SuccessURL: stripe.String(successURL),
		CancelURL:  stripe.String(cancelURL),
	}
	params.AddMetadata("user_id", fmt.Sprintf("%d", userID))

	sess, err := session.New(params)
	if err != nil {
		return "", fmt.Errorf("create checkout session: %w", err)
	}

	return sess.URL, nil
}

func (s *Service) HandleWebhook(payload []byte, sig string) error {
	if s.webhookSec == "" {
		return ErrStripeNotConfigured
	}

	event, err := webhook.ConstructEvent(payload, sig, s.webhookSec)
	if err != nil {
		return fmt.Errorf("verify webhook: %w", err)
	}

	if event.Type == "checkout.session.completed" {
		var checkout stripe.CheckoutSession
		if err := json.Unmarshal(event.Data.Raw, &checkout); err != nil {
			return fmt.Errorf("parse event: %w", err)
		}

		userIDStr := checkout.Metadata["user_id"]
		var userID int64
		fmt.Sscanf(userIDStr, "%d", &userID)
		if userID == 0 {
			return nil
		}

		sub, err := s.repo.GetOrCreate(userID)
		if err != nil {
			return err
		}

		expiredAt := time.Now().AddDate(0, 1, 0)
		sub.Plan = PlanPro
		sub.ExpiredAt = &expiredAt
		return s.repo.Update(sub)
	}

	return nil
}

func (s *Service) RecordMessage(userID int64) error {
	return s.repo.IncrementMessages(userID)
}

// IncrementCumulative bumps an all-time counter (total_messages_all /
// total_convs_all / total_vocab_all) by one. Maintained alongside the daily
// counters so total-stats lookups are O(1) reads off the subscription row.
func (s *Service) IncrementCumulative(userID int64, field string) error {
	return s.repo.IncrementCumulative(userID, field)
}

func (s *Service) CheckMessageLimit(userID int64) (bool, error) {
	status, err := s.GetStatus(userID)
	if err != nil {
		return false, err
	}
	return status.CanSendMessage, nil
}

// AllowAndRecordMessage atomically checks the user's daily message limit and,
// if allowed, increments their count in a single DB round-trip. Use this
// instead of CheckMessageLimit + RecordMessage to avoid the check-then-act
// race and save a query on the hot chat path.
func (s *Service) AllowAndRecordMessage(userID int64) (bool, error) {
	return s.repo.IncrementAndCheckMessage(userID)
}