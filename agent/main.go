package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/mem"

	"server-monitor/types" // 👈🎯 مهم!
)

type AgentConfig struct {
	ServerName string `json:"server_name"`
	CentralURL string `json:"central_url"`
	Interval   int    `json:"interval"`
}

func main() {
	config := AgentConfig{
		ServerName: "web-server-01",
		CentralURL: "http://localhost:8080",
		Interval:   30,
	}

	fmt.Printf("🚀 بدء Agent: %s → %s\n", config.ServerName, config.CentralURL)

	ticker := time.NewTicker(time.Duration(config.Interval) * time.Second)
	for range ticker.C {
		stats := collectStats()
		sendToCentral(config, stats)
	}
}

func collectStats() types.SystemStats {
	cpuPercent, _ := cpu.Percent(time.Second, false)
	memInfo, _ := mem.VirtualMemory()
	diskInfo, _ := disk.Usage("/")

	return types.SystemStats{
		Timestamp: time.Now(),
		CPU:       cpuPercent[0],
		Memory: types.MemoryStats{
			Total:       memInfo.Total,
			Used:        memInfo.Used,
			UsedPercent: memInfo.UsedPercent,
		},
		Disk: types.DiskStats{
			Total:       diskInfo.Total,
			Used:        diskInfo.Used,
			UsedPercent: diskInfo.UsedPercent,
		},
	}
}

func sendToCentral(config AgentConfig, stats types.SystemStats) {
	data := map[string]any{
		"server_name": config.ServerName,
		"server_ip":   getLocalIP(),
		"stats":       stats,
	}

	jsonData, _ := json.Marshal(data)

	resp, err := http.Post(config.CentralURL+"/api/servers/stats", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Printf("❌ فشل إرسال البيانات: %v\n", err)
		return
	}
	defer resp.Body.Close()

	fmt.Printf("✅ تم إرسال بيانات %s لـ Central\n", config.ServerName)
}

func getLocalIP() string {
	return "localhost" // للاختبار
}
