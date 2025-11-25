package monitor

import (
	"context"
	"fmt"
	"html/template"
	"net/http"
	"path/filepath"
	"server-monitor/websocket"
	"time"

	"github.com/gin-gonic/gin"
)

type WebServer struct {
	monitor *Monitor
	router  *gin.Engine
	stats   []SystemStats
	alerts  []Alert
	hub     *websocket.Hub
	server  *http.Server
}

func NewWebServer(monitor *Monitor, hub *websocket.Hub) *WebServer {
	server := &WebServer{
		monitor: monitor,
		router:  gin.Default(),
		hub:     hub,
		stats:   make([]SystemStats, 0),
		alerts:  make([]Alert, 0),
	}

	server.setupRoutes()
	return server
}

func (w *WebServer) setupRoutes() {
	w.router.LoadHTMLGlob("templates/*")

	w.router.Use(func(c *gin.Context) {
		fmt.Printf("🌐 📨 Request: %s %s\n", c.Request.Method, c.Request.URL.Path)
		c.Next()
	})

	// الصفحة الرئيسية
	//w.router.GET("/", AuthMiddleware(), w.dashboard)
	w.router.GET("/", w.dashboard)

	w.router.GET("/login", ShowLoginPage)
	w.router.POST("/login", HandleLogin)

	// API للإحصائيات
	w.router.GET("/api/stats", w.getStats)
	w.router.GET("/api/alerts", w.getAlerts)
	w.router.GET("/api/current", w.getCurrentStats)

	// في web.go أضف:
	w.router.POST("/api/stats", func(c *gin.Context) {
		var request struct {
			ServerName string      `json:"server_name" binding:"required"`
			ServerIP   string      `json:"server_ip" binding:"required"`
			Stats      SystemStats `json:"stats" binding:"required"`
		}
		if err := c.BindJSON(&request); err != nil {
			c.JSON(400, gin.H{"error": "بيانات غير صالحة"})
			return
		}

		fmt.Printf("📡 بيانات من %s (%s): CPU %.1f%%\n",
			request.ServerName, request.ServerIP, request.Stats.CPU)

		// خزن البيانات
		//saveServerStats(request.ServerName, request.Stats)

		// ابعث للـ WebSocket

		w.broadcastToClients(request.ServerName, request.ServerIP, request.Stats)

		c.JSON(200, gin.H{"status": "success"})
	})

	w.router.GET("/ws", func(c *gin.Context) {
		fmt.Println("🎯 WebSocket endpoint called!")

		if w.hub == nil {
			fmt.Println("❌ 🚨 CRITICAL: Hub is nil!")
			c.JSON(500, gin.H{"error": "WebSocket not available"})
			return
		}

		// 👇 هذا كل شيء!
		websocket.ServeWs(w.hub, c.Writer, c.Request)
	})
}

func (w *WebServer) dashboard(c *gin.Context) {
	currentStats := w.getLatestStats()

	c.HTML(http.StatusOK, "dashboard.html", gin.H{
		"title":     "مراقب الخوادم",
		"cpu":       currentStats.CPU,
		"memory":    currentStats.Memory.UsedPercent,
		"disk":      currentStats.Disk.UsedPercent,
		"alerts":    w.alerts,
		"timestamp": time.Now().Format("2006-01-02 15:04:05"),
	})
}

func (w *WebServer) getStats(c *gin.Context) {
	c.JSON(http.StatusOK, w.stats)
}

func (w *WebServer) getAlerts(c *gin.Context) {
	c.JSON(http.StatusOK, w.alerts)
}

func (w *WebServer) getCurrentStats(c *gin.Context) {
	c.JSON(http.StatusOK, w.getLatestStats())
}

func (w *WebServer) getLatestStats() SystemStats {
	if len(w.stats) > 0 {
		return w.stats[len(w.stats)-1]
	}
	return SystemStats{}
}

func (w *WebServer) GetLatestStats() SystemStats {
	if len(w.stats) > 0 {
		return w.stats[len(w.stats)-1]
	}
	return SystemStats{}
}

func (w *WebServer) Start(port string) error {
	// تشغيل goroutine لتلقي الإحصائيات
	go w.collectStats()

	// تشغيل goroutine لتلقي التنبيهات
	go w.collectAlerts()

	w.server = &http.Server{
		Addr:    ":" + port,
		Handler: w.router,
	}

	fmt.Printf("🚀 بدء تشغيل خادم المراقبة على http://localhost:%s\n", port)
	// ListenAndServe رح ترجع لما نعمل Shutdown
	return w.server.ListenAndServe()
}

func (w *WebServer) Shutdown(ctx context.Context) error {
	if w.server == nil {
		return nil
	}

	fmt.Println("⏳ Shutting down HTTP server gracefully...")
	return w.server.Shutdown(ctx)
}

func (w *WebServer) collectStats() {
	for stats := range w.monitor.GetStatsChannel() {
		w.stats = append(w.stats, stats)

		// الاحتفاظ بآخر 100 قراءة فقط
		if len(w.stats) > 100 {
			w.stats = w.stats[1:]
		}
	}
}

func (w *WebServer) collectAlerts() {
	for alert := range w.monitor.GetAlertChannel() {
		w.alerts = append([]Alert{alert}, w.alerts...)
		fmt.Printf("⚠️  تنبيه: %s - %s\n", alert.Level, alert.Message)

		// الاحتفاظ بآخر 50 تنبيه فقط
		if len(w.alerts) > 50 {
			w.alerts = w.alerts[:50]
		}
	}
}

var (
	loginTpl     *template.Template
	dashboardTpl *template.Template
)

// استدعِ هاي من init أو من دالة Setup
func LoadTemplates() error {
	base := "templates"

	var err error

	loginTpl, err = template.ParseFiles(filepath.Join(base, "login.html"))
	if err != nil {
		return err
	}

	dashboardTpl, err = template.ParseFiles(filepath.Join(base, "dashboard.html"))
	if err != nil {
		return err
	}

	return nil
}

func renderLoginPage(c *gin.Context, err string) {
	if err != "" {
		http.Error(c.Writer, "Internal Server Error", http.StatusInternalServerError)
	}
	c.HTML(http.StatusOK, "login.html", gin.H{
		"Error": err,
	})
}

// مثال: لو عندك DashboardHandler موجود مسبقاً
func DashboardHandler(w http.ResponseWriter, r *http.Request) {
	if dashboardTpl == nil {
		http.Error(w, "templates not loaded", http.StatusInternalServerError)
		return
	}

	_ = dashboardTpl.Execute(w, nil)
}

func (w *WebServer) broadcastToClients(serverName, serverIP string, stats SystemStats) {
	fmt.Printf("📤 بث بيانات من %s (%s)\n", serverName, serverIP)

	data := map[string]interface{}{
		"type":        "server_update",
		"server_name": serverName,
		"server_ip":   serverIP,
		"stats":       stats,
		"timestamp":   time.Now(),
	}

	if w.hub != nil {
		w.hub.BroadcastJSON(data)
	}
}

// 🔄 غير من SystemStats لـ map[string]interface{}
