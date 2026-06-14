package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

// Discord webhook limits + our own headroom. Discord rejects message
// content over 2000 runes; we clip the user-authored body well below
// that so the framing labels always fit.
const (
	discordTimeout      = 8 * time.Second
	discordMaxContent   = 2000
	feedbackBodyClip    = 1500
	feedbackContactClip = 120
	discordMaxAttempts  = 2
)

// FeedbackNotifier relays a newly-created feedback to an out-of-band
// operator channel. It is a dormant side-effect: an unconfigured
// notifier is a no-op and must never affect the POST /v1/feedback
// result (the feedback is already persisted before this runs).
type FeedbackNotifier interface {
	Notify(ctx context.Context, fb Feedback) error
}

// DiscordNotifier posts a structured feedback summary to a Discord
// channel webhook (DISCORD_FEEDBACK_WEBHOOK_URL). It is intentionally
// separate from the alertmanager alert webhook: user feedback and
// system alerts are different channels.
type DiscordNotifier struct {
	webhookURL string
	opsURL     string // pointer back to the ops console, for triage
	client     *http.Client
	logger     *slog.Logger
}

// NewDiscordNotifier builds a notifier. An empty webhookURL yields a
// notifier whose Notify is a logged no-op (dormant state).
func NewDiscordNotifier(webhookURL, publicBaseURL string, logger *slog.Logger) *DiscordNotifier {
	if logger == nil {
		logger = slog.Default()
	}
	opsURL := strings.TrimRight(strings.TrimSpace(publicBaseURL), "/")
	if opsURL != "" {
		opsURL += "/ops"
	}
	return &DiscordNotifier{
		webhookURL: strings.TrimSpace(webhookURL),
		opsURL:     opsURL,
		client:     &http.Client{Timeout: discordTimeout},
		logger:     logger,
	}
}

type discordPayload struct {
	Content string `json:"content"`
	// Suppress any @everyone/@here/role/user mention the user-authored
	// content might smuggle in.
	AllowedMentions map[string]any `json:"allowed_mentions"`
}

// Notify posts the feedback to Discord. It returns nil (skips) when no
// webhook is configured, and an error only on a delivery failure -- the
// caller treats that error as non-fatal (logged, never propagated to
// the feedback submitter).
func (d *DiscordNotifier) Notify(ctx context.Context, fb Feedback) error {
	if d == nil || d.webhookURL == "" {
		if d != nil {
			d.logger.Debug("discord feedback webhook not configured; skipping push",
				slog.String("feedback_id", fb.ID))
		}
		return nil
	}

	raw, err := json.Marshal(discordPayload{
		Content:         d.formatContent(fb),
		AllowedMentions: map[string]any{"parse": []string{}},
	})
	if err != nil {
		return fmt.Errorf("marshal discord payload: %w", err)
	}

	var lastErr error
	for attempt := 1; attempt <= discordMaxAttempts; attempt++ {
		lastErr = d.post(ctx, raw)
		if lastErr == nil {
			d.logger.Info("feedback pushed to discord",
				slog.String("feedback_id", fb.ID),
				slog.String("category", fb.Category))
			return nil
		}
		if ctx.Err() != nil {
			break
		}
		if attempt < discordMaxAttempts {
			select {
			case <-ctx.Done():
				return lastErr
			case <-time.After(time.Duration(attempt) * 250 * time.Millisecond):
			}
		}
	}
	return lastErr
}

func (d *DiscordNotifier) post(ctx context.Context, raw []byte) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.webhookURL, bytes.NewReader(raw))
	if err != nil {
		return fmt.Errorf("build discord request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := d.client.Do(req)
	if err != nil {
		return fmt.Errorf("discord webhook post: %w", err)
	}
	defer func() {
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("discord webhook returned status %d", resp.StatusCode)
	}
	return nil
}

// formatContent renders the operator-facing summary. Account id and
// contact are masked (this channel is less trusted than the ops
// console); the body is clipped; the whole string is capped at the
// Discord 2000-rune ceiling as a final guard.
func (d *DiscordNotifier) formatContent(fb Feedback) string {
	var b strings.Builder
	fmt.Fprintf(&b, "🗳️ 新用户反馈 [%s]\n", fb.Category)
	fmt.Fprintf(&b, "内容: %s\n", clipRunes(sanitize(fb.Content), feedbackBodyClip))
	if c := strings.TrimSpace(fb.Contact); c != "" {
		fmt.Fprintf(&b, "联系方式: %s\n", maskContact(c))
	}
	fmt.Fprintf(&b, "用户: %s · %s\n", maskAccount(fb.AccountID), fb.CreatedAt.UTC().Format(time.RFC3339))
	fmt.Fprintf(&b, "反馈ID: %s\n", fb.ID)
	if d.opsURL != "" {
		fmt.Fprintf(&b, "请在 ops 后台处理: %s", d.opsURL)
	}
	return clipRunes(b.String(), discordMaxContent)
}

// sanitize strips characters that would break Discord formatting or
// inject control sequences, while keeping the text readable.
func sanitize(s string) string {
	s = strings.ReplaceAll(s, "```", "ʼʼʼ")
	s = strings.ReplaceAll(s, "\r", "")
	return strings.TrimSpace(s)
}

func clipRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	if max <= 1 {
		return string(r[:max])
	}
	return string(r[:max-1]) + "…"
}

// maskAccount keeps a short non-reversible prefix so the operator can
// correlate repeat reporters without exposing the full identifier.
func maskAccount(id string) string {
	id = strings.TrimSpace(id)
	r := []rune(id)
	if len(r) <= 8 {
		return id
	}
	return string(r[:8]) + "…"
}

// maskContact keeps just enough of the contact to be useful for the
// operator while not dumping a full address/handle into Discord. The
// authoritative, unmasked contact stays in the ops console.
func maskContact(c string) string {
	c = strings.TrimSpace(c)
	if at := strings.Index(c, "@"); at > 0 {
		local := []rune(c[:at])
		domain := c[at:]
		if len(local) <= 1 {
			return string(local) + "***" + domain
		}
		return string(local[:1]) + "***" + domain
	}
	r := []rune(c)
	if len(r) <= 4 {
		return "***"
	}
	return string(r[:2]) + "***" + string(r[len(r)-2:])
}
