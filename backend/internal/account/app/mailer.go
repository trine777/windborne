// Password-reset and registration-verification mail delivery
// (SECURITY_DESIGN S11.2/S11.3): SMTP in prod, INFO-log fallback in dev,
// fail-closed stub when nothing is wired.
package app

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"mime"
	"net"
	"net/smtp"
	"strings"
	"time"
)

// Mailer delivers account email codes. Implementations must never log
// the token/code in prod.
type Mailer interface {
	SendPasswordReset(ctx context.Context, to, token string, expiresAt time.Time) error
	SendEmailVerification(ctx context.Context, to, code string, expiresAt time.Time) error
}

// SMTPMailer sends through an authenticated submission endpoint (S7 keys).
// Port 465 uses implicit TLS (SMTPS, e.g. Aliyun DirectMail); other ports
// use the plaintext-then-STARTTLS path.
type SMTPMailer struct {
	Host     string // SMTP_HOST
	Port     int    // SMTP_PORT
	Username string // SMTP_USER
	Password string // SMTP_PASS
	From     string // SMTP_FROM (defaults to SMTP_USER in config.Load)
	BaseURL  string // PUBLIC_BASE_URL, for the /reset pointer
}

func (m SMTPMailer) SendPasswordReset(_ context.Context, to, token string, expiresAt time.Time) error {
	subject := "windborne 密码重置码"
	body := fmt.Sprintf(
		"你请求了 windborne 的密码重置。\r\n\r\n重置码：%s\r\n\r\n请在 %s 前打开 %s/reset 填写重置码与新密码；重置码 30 分钟内单次有效。\r\n\r\n如果这不是你的操作，忽略本邮件即可，密码不会被改动。\r\n",
		token,
		expiresAt.UTC().Format(time.RFC3339),
		strings.TrimRight(m.BaseURL, "/"),
	)
	return m.send(to, subject, body)
}

func (m SMTPMailer) SendEmailVerification(_ context.Context, to, code string, expiresAt time.Time) error {
	subject := "windborne 邮箱验证码"
	body := fmt.Sprintf(
		"你正在注册 windborne 账号。\r\n\r\n邮箱验证码：%s\r\n\r\n请在 %s 前回到 %s/register 填写验证码；验证码 10 分钟内单次有效。\r\n\r\n如果这不是你的操作，忽略本邮件即可。\r\n",
		code,
		expiresAt.UTC().Format(time.RFC3339),
		strings.TrimRight(m.BaseURL, "/"),
	)
	return m.send(to, subject, body)
}

// send builds the RFC 5322 message and delivers it. Port 465 dials TLS
// directly (implicit TLS); any other port keeps net/smtp's plaintext +
// STARTTLS handshake.
func (m SMTPMailer) send(to, subject, body string) error {
	msg := strings.Join([]string{
		"From: " + m.From,
		"To: " + to,
		"Subject: " + mime.QEncoding.Encode("UTF-8", subject),
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"",
		body,
	}, "\r\n")
	addr := fmt.Sprintf("%s:%d", m.Host, m.Port)
	auth := smtp.PlainAuth("", m.Username, m.Password, m.Host)
	if m.Port != 465 {
		return smtp.SendMail(addr, auth, m.From, []string{to}, []byte(msg))
	}
	return m.sendImplicitTLS(addr, auth, to, []byte(msg))
}

func (m SMTPMailer) sendImplicitTLS(addr string, auth smtp.Auth, to string, msg []byte) error {
	conn, err := tls.DialWithDialer(&net.Dialer{Timeout: 15 * time.Second}, "tcp", addr, &tls.Config{ServerName: m.Host})
	if err != nil {
		return fmt.Errorf("smtp tls dial: %w", err)
	}
	defer conn.Close()
	c, err := smtp.NewClient(conn, m.Host)
	if err != nil {
		return fmt.Errorf("smtp new client: %w", err)
	}
	defer c.Close()
	if err := c.Auth(auth); err != nil {
		return fmt.Errorf("smtp auth: %w", err)
	}
	if err := c.Mail(m.From); err != nil {
		return fmt.Errorf("smtp mail: %w", err)
	}
	if err := c.Rcpt(to); err != nil {
		return fmt.Errorf("smtp rcpt: %w", err)
	}
	w, err := c.Data()
	if err != nil {
		return fmt.Errorf("smtp data: %w", err)
	}
	if _, err := w.Write(msg); err != nil {
		return fmt.Errorf("smtp write: %w", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("smtp data close: %w", err)
	}
	return c.Quit()
}

// LogMailer is the dev fallback when SMTP is not configured: the reset
// code lands in the INFO log so the operator can hand it over. Never
// wired in prod (config.Load fail-fasts on missing SMTP keys there).
type LogMailer struct {
	Logger *slog.Logger
}

func (m LogMailer) SendPasswordReset(_ context.Context, to, token string, expiresAt time.Time) error {
	m.Logger.Info("dev password-reset code (SMTP not configured)",
		slog.String("to", to),
		slog.String("one_time_token", token),
		slog.Time("expires_at", expiresAt))
	return nil
}

func (m LogMailer) SendEmailVerification(_ context.Context, to, code string, expiresAt time.Time) error {
	m.Logger.Info("dev email-verification code (SMTP not configured)",
		slog.String("to", to),
		slog.String("verification_code", code),
		slog.Time("expires_at", expiresAt))
	return nil
}

// disabledMailer is the fail-safe default: delivery errors out (counted
// + logged by the caller) while the endpoint stays anti-enumeration 200.
type disabledMailer struct{}

func (disabledMailer) SendPasswordReset(context.Context, string, string, time.Time) error {
	return errors.New("mailer not configured")
}

func (disabledMailer) SendEmailVerification(context.Context, string, string, time.Time) error {
	return errors.New("mailer not configured")
}
