package notifications

import (
	"bytes"
	"fmt"
	"text/template"
	"time"
)

// struct بسيط نمرّره للـ template
type AlertTemplateData struct {
	ServerName    string
	Time          time.Time
	CPUUsage      float64
	MemoryUsage   float64
	DiskUsage     float64
	ThresholdType string // CPU / Memory / Disk ...
}

// نص الإيميل (تقدر تعدله زي ما بدك)
const alertEmailSubject = `⚠ Server alert: {{ .ThresholdType }} high on {{ .ServerName }}`

const alertEmailBody = `
Alert type: {{ .ThresholdType }}
Server:     {{ .ServerName }}
Time:       {{ .Time.Format "2006-01-02 15:04:05" }}

CPU usage:    {{ printf "%.2f" .CPUUsage }}%
Memory usage: {{ printf "%.2f" .MemoryUsage }}%
Disk usage:   {{ printf "%.2f" .DiskUsage }}%

Please check the server status.
`

var (
	subjectTmpl = template.Must(template.New("subject").Parse(alertEmailSubject))
	bodyTmpl    = template.Must(template.New("body").Parse(alertEmailBody))
)

// دالة تبني subject + body من الـ template
func BuildAlertEmail(data AlertTemplateData) (string, string, error) {
	var subjBuf bytes.Buffer
	var bodyBuf bytes.Buffer

	if err := subjectTmpl.Execute(&subjBuf, data); err != nil {
		return "", "", fmt.Errorf("execute subject template: %w", err)
	}

	if err := bodyTmpl.Execute(&bodyBuf, data); err != nil {
		return "", "", fmt.Errorf("execute body template: %w", err)
	}

	return subjBuf.String(), bodyBuf.String(), nil
}
