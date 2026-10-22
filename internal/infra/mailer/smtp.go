package mailer

import (
	"context"
	"fmt"
	"net"
	"net/smtp"
	"strings"
	"sync"
)

// Config is Gmail (or any STARTTLS SMTP server). The password is an app
// password and must come from the environment, never from a committed file.
type Config struct {
	Host     string
	Port     string
	Username string
	Password string
	From     string
}

func (c Config) Ready() bool {
	return c.Host != "" && c.Port != "" && c.Username != "" && c.Password != "" && c.From != ""
}

type Message struct {
	To      string
	Subject string
	Body    string
}

type SMTP struct {
	cfg Config
}

func NewSMTP(cfg Config) *SMTP {
	return &SMTP{cfg: cfg}
}

func (s *SMTP) Send(ctx context.Context, msg Message) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	addr := net.JoinHostPort(s.cfg.Host, s.cfg.Port)
	auth := smtp.PlainAuth("", s.cfg.Username, s.cfg.Password, s.cfg.Host)
	return smtp.SendMail(addr, auth, s.cfg.From, []string{msg.To}, []byte(formatMessage(s.cfg.From, msg)))
}

func formatMessage(from string, msg Message) string {
	subject := strings.ReplaceAll(strings.TrimSpace(msg.Subject), "\r", "")
	subject = strings.ReplaceAll(subject, "\n", "")
	body := strings.ReplaceAll(msg.Body, "\r\n", "\n")
	body = strings.ReplaceAll(body, "\n", "\r\n")
	return fmt.Sprintf(
		"From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s",
		from,
		msg.To,
		subject,
		body,
	)
}

var (
	globalMu sync.RWMutex
	global   *SMTP
)

func SetGlobal(s *SMTP) {
	globalMu.Lock()
	defer globalMu.Unlock()
	global = s
}

func Global() *SMTP {
	globalMu.RLock()
	defer globalMu.RUnlock()
	return global
}
