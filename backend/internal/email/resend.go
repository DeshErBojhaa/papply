// Package email provides transactional email sending via Resend.
package email

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const resendAPIURL = "https://api.resend.com/emails"

// Sender sends transactional emails via the Resend API.
type Sender struct {
	apiKey     string
	from       string
	httpClient *http.Client
}

// NewSender creates a Resend email sender.
// from is the "From" address, e.g. "Apply <noreply@yourdomain.com>".
func NewSender(apiKey, from string) *Sender {
	return &Sender{
		apiKey: apiKey,
		from:   from,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// WithHTTPClient replaces the default HTTP client (for testing).
func (s *Sender) WithHTTPClient(c *http.Client) *Sender {
	s.httpClient = c
	return s
}

// SendMagicLink sends a magic link email to the given address.
func (s *Sender) SendMagicLink(to, callbackURL string) error {
	body := map[string]any{
		"from":    s.from,
		"to":      []string{to},
		"subject": "Sign in to Apply",
		"html":    magicLinkHTML(callbackURL),
	}

	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("email: marshal payload: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, resendAPIURL, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("email: build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+s.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("email: send request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("email: resend API returned %d", resp.StatusCode)
	}

	return nil
}

func magicLinkHTML(callbackURL string) string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html>
<body style="font-family: sans-serif; max-width: 480px; margin: 40px auto; padding: 0 24px; color: #1a1a1a;">
  <h2 style="margin-bottom: 8px;">Sign in to Apply</h2>
  <p style="color: #555; margin-bottom: 32px;">Click the button below to sign in. This link expires in 10 minutes.</p>
  <a href="%s"
     style="display: inline-block; background: #0f172a; color: #fff; padding: 12px 24px;
            border-radius: 6px; text-decoration: none; font-weight: 600;">
    Sign in to Apply
  </a>
  <p style="margin-top: 24px; font-size: 13px; color: #888;">
    If you didn't request this, you can safely ignore this email.
  </p>
  <p style="font-size: 12px; color: #aaa;">
    Link expires in 10 minutes. Check your spam folder if you don't see it.
  </p>
</body>
</html>`, callbackURL)
}
