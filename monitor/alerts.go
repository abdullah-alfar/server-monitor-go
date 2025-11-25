package monitor

import (
	"fmt"
	"time"
)

type Alert struct {
	Type      string    `json:"type"`  // cpu, memory, disk, service
	Level     string    `json:"level"` // warning, critical
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
}

func (m *Monitor) checkAlerts(stats SystemStats) {
	// التحقق من استخدام CPU
	if stats.CPU > 80.0 {
		m.alertChan <- Alert{
			Type:      "cpu",
			Level:     "warning",
			Message:   fmt.Sprintf("استخدام CPU مرتفع: %.1f%%", stats.CPU),
			Timestamp: time.Now(),
		}
	}

	if stats.CPU > 95.0 {
		m.alertChan <- Alert{
			Type:      "cpu",
			Level:     "critical",
			Message:   fmt.Sprintf("استخدام CPU خطير: %.1f%%", stats.CPU),
			Timestamp: time.Now(),
		}
	}

	// التحقق من استخدام الذاكرة
	if stats.Memory.UsedPercent > 5.0 {
		m.alertChan <- Alert{
			Type:      "memory",
			Level:     "warning",
			Message:   fmt.Sprintf("استخدام الذاكرة مرتفع: %.1f%%", stats.Memory.UsedPercent),
			Timestamp: time.Now(),
		}
	}

	// التحقق من استخدام القرص
	if stats.Disk.UsedPercent > 90.0 {
		m.alertChan <- Alert{
			Type:      "disk",
			Level:     "critical",
			Message:   fmt.Sprintf("مساحة القرص منخفضة: %.1f%%", stats.Disk.UsedPercent),
			Timestamp: time.Now(),
		}
	}
}

func (m *Monitor) CheckService(serviceName, host string, port int) {
	// هنا رح نضيف كود التحقق من الخدمات
	// يمكن استخدام net.DialTimeout للتحقق من البورتات

}
