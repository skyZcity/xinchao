package membership

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stripe/stripe-go/v74"
	"github.com/stripe/stripe-go/v74/checkout/session"
	"github.com/stripe/stripe-go/v74/webhook"
)

var ErrStripeNotConfigured = errors.New("stripe not configured")

// statusCacheTTL is how long a membership status snapshot is considered fresh.
// The value is only used to serve the /api/membership read endpoint and
// CheckMessageLimit; the hot chat path uses the atomic IncrementAndCheckMessage
// UPSERT directly so it always sees the source of truth.
const statusCacheTTL = 5 * time.Minute

// cacheKey prefixes the user ID so different entities never collide inside the
// shared Redis database.
func cacheKey(userID int64) string {
	return fmt.Sprintf("membership:status:%d", userID)
}

type Service struct {
	repo       *Repository
	stripeKey  string
	priceID    string
	webhookSec string
	cache      *redis.Client // optional; nil means caching is disabled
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

// SetCache attaches a Redis client used to cache GetStatus results. Call this
// from main.go after the Redis client is created. Passing nil is a no-op and
// leaves the service running without caching (every call hits the database).
func (s *Service) SetCache(rdb *redis.Client) {
	s.cache = rdb
}

// invalidate drops the cached status for a user so the next GetStatus call
// reads fresh data from the database. Called whenever a write (webhook
// upgrade, message count bump) changes the value that GetStatus would return.
func (s *Service) invalidate(ctx context.Context, userID int64) {
	if s.cache == nil {
		return
	}
	_ = s.cache.Del(ctx, cacheKey(userID)).Err()
}

func (s *Service) GetStatus(userID int64) (*MembershipStatus, error) {
	ctx := context.Background()

	// Serve the cached snapshot when a Redis client is attached. The status is
	// derived purely from the subscription row (plan + messages_today), which
	// is stable within the cache window. Writes invalidate the key, so a user
	// who just upgraded through a webhook sees the new plan within 5 minutes.
	if s.cache != nil {
		if data, err := s.cache.Get(ctx, cacheKey(userID)).Bytes(); err == nil {
			var cached MembershipStatus
			if json.Unmarshal(data, &cached) == nil {
				return &cached, nil
			}
		}
	}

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

	status := &MembershipStatus{
		Plan:           sub.Plan,
		MessagesToday:  sub.MessagesToday,
		MessagesLimit:  limit,
		CanSendMessage: canSend,
		ExpiredAt:      expiredStr,
	}

	// Populate the cache for subsequent reads. GetOrCreate never returns nil
	// (it upserts), so status is always complete here.
	if s.cache != nil {
		if data, err := json.Marshal(status); err == nil {
			_ = s.cache.Set(ctx, cacheKey(userID), data, statusCacheTTL).Err()
		}
	}

	return status, nil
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
		if _, err := fmt.Sscanf(userIDStr, "%d", &userID); err != nil {
			log.Printf("stripe webhook malformed user_id=%q: %v", userIDStr, err)
			return nil
		}
		if userID == 0 {
			log.Printf("stripe webhook user_id=%q parsed as zero — skipping", userIDStr)
			return nil
		}

		sub, err := s.repo.GetOrCreate(userID)
		if err != nil {
			return err
		}

		expiredAt := time.Now().AddDate(0, 1, 0)
		sub.Plan = PlanPro
		sub.ExpiredAt = &expiredAt
		if err := s.repo.Update(sub); err != nil {
			return err
		}
		// Plan changed — drop the cached status so the user sees Pro
		// immediately (instead of up to 5 minutes later).
		s.invalidate(context.Background(), userID)
		return nil
	}

	return nil
}

func (s *Service) RecordMessage(userID int64) error {
	if err := s.repo.IncrementMessages(userID); err != nil {
		return err
	}
	// The daily count changed, so the cached status is stale.
	s.invalidate(context.Background(), userID)
	return nil
}

// IncrementCumulative bumps an all-time counter maintained on the subscription
// row (total_messages_all / total_convs_all / total_vocab_all /
// total_cards_reviewed / total_grammar_points / total_decks_completed) by one.
func (s *Service) IncrementCumulative(userID int64, field string) error {
	return s.repo.IncrementCumulative(userID, field)
}

// SetAlphabetCompleted marks the user as having completed the Vietnamese (vi)
// or Japanese (ja) alphabet/phonetics. Idempotent.
func (s *Service) SetAlphabetCompleted(userID int64, lang string) error {
	return s.repo.SetAlphabetCompleted(userID, lang)
}

// LearnGrammarPoint records that the user studied a grammar point (dedup by
// grammar_id) and bumps the distinct total_grammar_points counter when new.
func (s *Service) LearnGrammarPoint(userID int64, grammarID string) error {
	return s.repo.LearnGrammarPoint(userID, grammarID)
}

// CompleteDeck records that the user reviewed every card in a deck at least
// once and bumps the total_decks_completed counter when new.
func (s *Service) CompleteDeck(userID, deckID int64) error {
	return s.repo.CompleteDeck(userID, deckID)
}

// GetAllCumulativeStats returns every all-time counter for the user in a
// single subscription-row read.
func (s *Service) GetAllCumulativeStats(userID int64) (CumulativeStats, error) {
	return s.repo.GetAllCumulativeStats(userID)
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