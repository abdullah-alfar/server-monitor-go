package config

type Config struct {
	WebPort       string    `json:"web_port"`
	CheckInterval int       `json:"check_interval"` // بالثواني
	AlertEmail    string    `json:"alert_email"`
	Services      []Service `json:"services"`
}

type Service struct {
	Name string `json:"name"`
	URL  string `json:"url"`
	Port string `json:"port"`
}

func Load() *Config {
	return &Config{
		WebPort:       "8080",
		CheckInterval: 30,
		AlertEmail:    "admin@localhost",
		Services: []Service{
			{Name: "Web Server", URL: "http://localhost:8080", Port: "8080"},
			{Name: "Database", URL: "", Port: "5432"},
			{Name: "Redis", URL: "", Port: "6379"},
		},
	}
}
