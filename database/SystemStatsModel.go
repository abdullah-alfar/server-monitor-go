package database

import (
	"errors"
	"time"
)

type SystemStats struct {
	ID          uint      `gorm:"primaryKey;column:id"`
	Timestamp   time.Time `gorm:"column:timestamp"`
	CPUUsage    float64   `gorm:"column:cpu_usage"`
	MemoryTotal int64     `gorm:"column:memory_total"`
	MemoryUsed  int64     `gorm:"column:memory_used"`
	MemoryUsage float64   `gorm:"column:memory_usage"`
	DiskTotal   int64     `gorm:"column:disk_total"`
	DiskUsed    int64     `gorm:"column:disk_used"`
	DiskUsage   float64   `gorm:"column:disk_usage"`
	BytesSent   int64     `gorm:"column:bytes_sent"`
	BytesRecv   int64     `gorm:"column:bytes_recv"`
}

// عشان اسم الجدول في MySQL هو system_stats
func (SystemStats) TableName() string {
	return "system_stats"
}

func SaveSystemStats(stats *SystemStats) error {
	if DB == nil {
		return errors.New("database not initialized (DB is nil), did you call database.Connect()? ")
	}
	// لو ما بعتش timestamp، نحط الآن
	if stats.Timestamp.IsZero() {
		stats.Timestamp = time.Now()
	}

	return DB.Create(stats).Error
}

func NewSystemStats(cpu float64, memTotal, memUsed, diskTotal, diskUsed, bytesSent, bytesRecv int64) *SystemStats {
	return &SystemStats{
		CPUUsage:    cpu,
		MemoryTotal: memTotal,
		MemoryUsed:  memUsed,
		MemoryUsage: float64(memUsed) / float64(memTotal) * 100,
		DiskTotal:   diskTotal,
		DiskUsed:    diskUsed,
		DiskUsage:   float64(diskUsed) / float64(diskTotal) * 100,
		BytesSent:   bytesSent,
		BytesRecv:   bytesRecv,
	}
}
