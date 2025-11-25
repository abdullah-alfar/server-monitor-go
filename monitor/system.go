package monitor

import (
	// "fmt"
	// "server-monitor/database"
	// "server-monitor/notifications"

	"fmt"
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
	"server-monitor/websocket"
	"time"
)

type SystemStats struct {
	Timestamp time.Time    `json:"timestamp"`
	CPU       float64      `json:"cpu"`
	Memory    MemoryStats  `json:"memory"`
	Disk      DiskStats    `json:"disk"`
	Network   NetworkStats `json:"network"`
}

type MemoryStats struct {
	Total       uint64  `json:"total"`
	Used        uint64  `json:"used"`
	UsedPercent float64 `json:"used_percent"`
}

type DiskStats struct {
	Total       uint64  `json:"total"`
	Used        uint64  `json:"used"`
	UsedPercent float64 `json:"used_percent"`
}

type NetworkStats struct {
	BytesSent uint64 `json:"bytes_sent"`
	BytesRecv uint64 `json:"bytes_recv"`
}

type Monitor struct {
	statsChan chan SystemStats
	alertChan chan Alert
	wsHub     *websocket.Hub
	quit      chan struct{}
}

func NewMonitor() *Monitor {
	return &Monitor{
		statsChan: make(chan SystemStats, 100),
		alertChan: make(chan Alert, 100),
		quit:      make(chan struct{}),
	}
}

func (m *Monitor) SetWebSocketHub(hub *websocket.Hub) {
	m.wsHub = hub
}

func (m *Monitor) StartMonitoring(interval time.Duration) {
	ticker := time.NewTicker(interval)

	go func() {
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				stats := m.collectStats()
				m.statsChan <- stats
				m.checkAlerts(stats)
				m.BroadcastToWebSocket(stats)

			case <-m.quit:
				fmt.Println("🛑 Monitor stopped gracefully")
				return
			}
		}
	}()
}

// func (m *Monitor) StartMonitoring(interval time.Duration) {
// 	ticker := time.NewTicker(interval)
// 	go func() {
// 		for range ticker.C {
// 			stats := m.collectStats()
// 			m.statsChan <- stats
// 			m.checkAlerts(stats)
// 			//ws
// 			m.BroadcastToWebSocket(stats)

// 			// dbStats := database.NewSystemStats(
// 			// 	float64(stats.CPU),
// 			// 	int64(stats.Memory.Total),
// 			// 	int64(stats.Memory.Used),
// 			// 	int64(stats.Disk.Total),
// 			// 	int64(stats.Disk.Used),
// 			// 	int64(stats.Network.BytesSent),
// 			// 	int64(stats.Network.BytesRecv),
// 			// )
// 			// //save to DB can be added here
// 			// database.SaveSystemStats(dbStats)

// 			// //send Email alerts can be added here
// 			// cfg := notifications.NewConfig() // أو config.Load() حسب شغلك

// 			// data := notifications.AlertTemplateData{
// 			// 	ServerName:    "Server-1",
// 			// 	Time:          time.Now(),
// 			// 	CPUUsage:      92.5,
// 			// 	MemoryUsage:   70.1,
// 			// 	DiskUsage:     80.3,
// 			// 	ThresholdType: "CPU",
// 			// }
// 			// subject, body, err := notifications.BuildAlertEmail(data)
// 			// if err != nil {
// 			// 	fmt.Println("❌ error building email templates:", err)
// 			// 	return
// 			// }

// 			// if err := notifications.SendEmail(cfg, subject, body); err != nil {
// 			// 	fmt.Println("❌ failed to send alert email:", err)
// 			// } else {
// 			// 	fmt.Println("✅ alert email sent successfully")
// 			// }

// 		}
// 	}()
// }

func (m *Monitor) collectStats() SystemStats {
	// جمع إحصائيات CPU
	cpuPercent, _ := cpu.Percent(time.Second, false)

	// جمع إحصائيات الذاكرة
	memInfo, _ := mem.VirtualMemory()

	// جمع إحصائيات القرص
	diskInfo, _ := disk.Usage("/")

	// جمع إحصائيات الشبكة
	netInfo, _ := net.IOCounters(false)

	var networkStats NetworkStats
	if len(netInfo) > 0 {
		networkStats = NetworkStats{
			BytesSent: netInfo[0].BytesSent,
			BytesRecv: netInfo[0].BytesRecv,
		}
	}

	return SystemStats{
		Timestamp: time.Now(),
		CPU:       cpuPercent[0],
		Memory: MemoryStats{
			Total:       memInfo.Total,
			Used:        memInfo.Used,
			UsedPercent: memInfo.UsedPercent,
		},
		Disk: DiskStats{
			Total:       diskInfo.Total,
			Used:        diskInfo.Used,
			UsedPercent: diskInfo.UsedPercent,
		},
		Network: networkStats,
	}
}

func (m *Monitor) GetStatsChannel() <-chan SystemStats {
	return m.statsChan
}

func (m *Monitor) GetAlertChannel() <-chan Alert {
	return m.alertChan
}

// 🎯 أضف هذه الدالة الجديدة
func (m *Monitor) BroadcastToWebSocket(stats SystemStats) {
	if m.wsHub != nil {
		// 🎯 استخدم BroadcastJSON مباشرة
		err := m.wsHub.BroadcastJSON(stats)
		if err != nil {
			fmt.Println("❌ فشل في إرسال البيانات:", err)
		} else {
			fmt.Printf("📤 أرسلت إحصائيات - CPU: %.1f%%\n", stats.CPU)
		}
	}
}

func (m *Monitor) Stop() {
	// حاول ما تعمل panic لو انغلقت قبل
	select {
	case <-m.quit:
		// already closed
	default:
		close(m.quit)
	}
}
