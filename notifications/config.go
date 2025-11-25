package notifications

type Config struct {
	WebPort       string
	CheckInterval int
	// 👇 نضيف قسم الإيميلات
	Email struct {
		Enabled  bool
		SMTPHost string
		SMTPPort int
		Username string
		Password string
		From     string
		To       []string
	}
}

func NewConfig() *Config {
	return &Config{
		WebPort:       "8080",
		CheckInterval: 10,
		Email: struct {
			Enabled  bool
			SMTPHost string
			SMTPPort int
			Username string
			Password string
			From     string
			To       []string
		}{
			Enabled:  true,
			SMTPHost: "sandbox.smtp.mailtrap.io",
			SMTPPort: 587,
			Username: "5617405f55ceae8f8",
			Password: "5541e8d96c0659",
			From:     "monitor@example.com",
			To:       []string{"you@example.com", "other@example.com"},
		},
	}
}
