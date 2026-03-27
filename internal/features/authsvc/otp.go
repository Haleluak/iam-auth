package authsvc

import (
	"context"
	"crypto/rand"
	"fmt"
	"log"
	"math/big"
	"sync"
	"time"

	"iam-auth/internal/core/authflow"
	"iam-auth/internal/errors"
)

const otpTTL = 5 * time.Minute

type otpEntry struct {
	code      string
	realm     string
	expiresAt time.Time
}

// Notifier sends the OTP to the user.
// Production: swap LogNotifier → EmailNotifier / SMSNotifier; zero change in OTPStrategy.
type Notifier interface {
	SendOTP(ctx context.Context, email, code string) error
}

// LogNotifier — development only, prints OTP to stdout.
type LogNotifier struct{}

func (l *LogNotifier) SendOTP(_ context.Context, email, code string) error {
	log.Printf("[OTP-DEV] Code for <%s>: %s (valid %v)", email, code, otpTTL)
	return nil
}

// OTPStrategy implements email-based one-time password authentication.
//
// Flow:
//  1. POST /auth/otp/request  → generates + delivers 6-digit code
//  2. POST /auth/token?method=otp  → verifies code, returns token
//
// Codes are: cryptographically random, single-use, TTL-enforced (5 min).
type OTPStrategy struct {
	store    sync.Map // key: email → otpEntry
	notifier Notifier
}

func NewOTPStrategy(notifier Notifier) *OTPStrategy {
	s := &OTPStrategy{notifier: notifier}
	go s.runCleanup()
	return s
}

func (s *OTPStrategy) Name() string { return "otp" }

// RequestOTP generates and delivers a code. Called before Authenticate.
func (s *OTPStrategy) RequestOTP(ctx context.Context, email, realm string) error {
	if email == "" || realm == "" {
		return errors.NewBadRequest("email and realm are required")
	}
	code, err := generateOTP(6)
	if err != nil {
		return errors.NewInternal("could not generate OTP code", err)
	}
	s.store.Store(email, otpEntry{code: code, realm: realm, expiresAt: time.Now().Add(otpTTL)})
	if err := s.notifier.SendOTP(ctx, email, code); err != nil {
		s.store.Delete(email)
		return errors.NewInternal("could not send OTP", err)
	}
	return nil
}

func (s *OTPStrategy) Authenticate(ctx context.Context, req *authflow.AuthRequest) (*authflow.AuthToken, error) {
	if req.Email == "" || req.OTPCode == "" {
		return nil, errors.NewBadRequest("email and otpCode are required")
	}
	raw, ok := s.store.Load(req.Email)
	if !ok {
		return nil, errors.NewBadRequest("no pending OTP — request one first or it has already been used")
	}
	entry := raw.(otpEntry)
	if time.Now().After(entry.expiresAt) {
		s.store.Delete(req.Email)
		return nil, errors.NewBadRequest(fmt.Sprintf("OTP expired (%v TTL) — request a new code", otpTTL))
	}
	if entry.code != req.OTPCode {
		return nil, errors.NewBadRequest("invalid OTP code")
	}
	s.store.Delete(req.Email) // single-use

	// TODO(production): exchange for real Keycloak token via Token Exchange API
	// or Admin impersonation. For now returns a verified-challenge marker.
	return &authflow.AuthToken{
		AccessToken: fmt.Sprintf("otp:verified:%s:%s", req.Email, entry.realm),
		TokenType:   "Bearer",
		ExpiresIn:   int(otpTTL.Seconds()),
	}, nil
}

func (s *OTPStrategy) runCleanup() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		s.store.Range(func(k, v any) bool {
			if e, ok := v.(otpEntry); ok && time.Now().After(e.expiresAt) {
				s.store.Delete(k)
			}
			return true
		})
	}
}

func generateOTP(digits int) (string, error) {
	max := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(digits)), nil)
	n, err := rand.Int(rand.Reader, max)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%0*d", digits, n.Int64()), nil
}
