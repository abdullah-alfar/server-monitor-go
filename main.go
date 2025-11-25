package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"server-monitor/config"
	"server-monitor/database"
	"server-monitor/monitor"
	"server-monitor/websocket"
)

func main() {
	fmt.Println("🚀 بدء تشغيل أداة مراقبة الخوادم...")

	// تحميل الإعدادات
	cfg := config.Load()
	fmt.Printf("📊 الإعدادات: البورت %s, الفاصل %d ثانية\n",
		cfg.WebPort, cfg.CheckInterval)

	// DB
	database.Connect()

	// WebSocket Hub
	wsHub := websocket.NewHub()
	go wsHub.Run()

	// إنشاء نظام المراقبة
	systemMonitor := monitor.NewMonitor()
	systemMonitor.SetWebSocketHub(wsHub)

	// بدء جمع الإحصائيات
	interval := time.Duration(cfg.CheckInterval) * time.Second
	systemMonitor.StartMonitoring(interval)
	fmt.Printf("🔍 بدء المراقبة كل %v\n", interval)

	// إنشاء خادم الويب
	webServer := monitor.NewWebServer(systemMonitor, wsHub)
	webServer.GetLatestStats()

	// قناة نستقبل فيها error من السيرفر
	serverErr := make(chan error, 1)

	// تشغيل الخادم في goroutine
	go func() {
		serverErr <- webServer.Start(cfg.WebPort)
	}()

	// قناة لاستقبال إشارات النظام (Ctrl+C / kill)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	fmt.Println("✅ Server is running. Press Ctrl+C to stop...")

	// انتظر يا إشارة إيقاف، يا إما خطأ من السيرفر
	select {
	case sig := <-quit:
		fmt.Println("🛑 Received signal:", sig.String())
	case err := <-serverErr:
		if err != nil && err != http.ErrServerClosed {
			fmt.Printf("❌ HTTP server error: %v\n", err)
		}
	}

	// أوقف المونيتور (اختياري بس مرتب)
	systemMonitor.Stop()

	// Graceful shutdown للـ HTTP server مع timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := webServer.Shutdown(ctx); err != nil {
		fmt.Printf("❌ Error during server shutdown: %v\n", err)
	} else {
		fmt.Println("✅ Server shut down gracefully.")
	}
}
