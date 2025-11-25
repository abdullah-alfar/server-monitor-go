package notifications

import (
	"fmt"
	"net/smtp"
	"strings"
)

// ترسل إيميل عادي باستخدام إعدادات SMTP من Config
func SendEmail(cfg *Config, subject, body string) error {
	if cfg == nil {
		return fmt.Errorf("config is nil")
	}

	// لو الإيميل مش مفعّل في الإعدادات نطلع بهدوء
	if !cfg.Email.Enabled {
		return nil
	}

	// إعداد الـ SMTP Auth
	auth := smtp.PlainAuth(
		"",
		cfg.Email.Username,
		cfg.Email.Password,
		cfg.Email.SMTPHost,
	)

	// بناء الهيدر تبع الإيميل
	headers := map[string]string{
		"From":         cfg.Email.From,
		"To":           strings.Join(cfg.Email.To, ", "),
		"Subject":      subject,
		"MIME-Version": "1.0",
		"Content-Type": `text/plain; charset="utf-8"`,
	}

	var builder strings.Builder

	for k, v := range headers {
		builder.WriteString(k)
		builder.WriteString(": ")
		builder.WriteString(v)
		builder.WriteString("\r\n")
	}

	// سطر فاصل بين الهيدر والبودي
	builder.WriteString("\r\n")
	builder.WriteString(body)

	msg := []byte(builder.String())

	addr := fmt.Sprintf("%s:%d", cfg.Email.SMTPHost, cfg.Email.SMTPPort)

	// الإرسال
	return smtp.SendMail(
		addr,
		auth,
		cfg.Email.From,
		cfg.Email.To,
		msg,
	)
}
