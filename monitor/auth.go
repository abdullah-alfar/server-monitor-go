package monitor

import (
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// 🔐 بيانات الدخول (ممكن تنقلها لملف config لاحقاً)
var adminUser = "admin"

// غيّر القيمة هاي لهاش حقيقي لكلمة السر
// مثلاً لكلمة السر "admin123" بعد ما تولّدها بـ bcrypt
var adminPassHash = "$2a$10$XEBODlpveaFxtKnHJe9zOOvIlF0KeWYYszOwQnn1X061OGOaBHZdu"

// =================== جلسات بسيطه بالذاكرة ===================

var sessions = struct {
	sync.RWMutex
	data map[string]string // sessionID -> username
}{
	data: make(map[string]string),
}

const sessionCookieName = "sm_session"

func newSessionID() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func setSession(w http.ResponseWriter, username string) {
	sid := newSessionID()

	sessions.Lock()
	sessions.data[sid] = username
	sessions.Unlock()

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    sid,
		Path:     "/",
		HttpOnly: true,
		// Secure:   true, // فعلها لو عندك HTTPS
		// SameSite: http.SameSiteStrictMode,
	})
}

func getUsernameFromRequest(r *http.Request) (string, bool) {
	c, err := r.Cookie(sessionCookieName)
	if err != nil {
		return "", false
	}

	sessions.RLock()
	defer sessions.RUnlock()

	u, ok := sessions.data[c.Value]
	return u, ok
}

func clearSession(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie(sessionCookieName)
	if err == nil {
		sessions.Lock()
		delete(sessions.data, c.Value)
		sessions.Unlock()
	}

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
	})
}

// =================== Handlers ===================

// LoginHandler: GET = فورم، POST = تحقق
func ShowLoginPage(c *gin.Context) {
	// نعيد استخدام الفنكشن القديم اللي يعتمد على http.ResponseWriter
	renderLoginPage(c, "")
}

func HandleLogin(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password")

	// تحقق من اليوزر
	if username != adminUser {
		renderLoginPage(c, "Invalid credentials")
		return
	}

	// تحقق من الباسورد عن طريق bcrypt
	if err := bcrypt.CompareHashAndPassword([]byte(adminPassHash), []byte(password)); err != nil {
		renderLoginPage(c, "Invalid credentials")
		return
	}

	setSession(c.Writer, username)
	c.Redirect(http.StatusSeeOther, "/")
}

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	clearSession(w, r)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// Middleware لحماية أي Route
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		_, ok := getUsernameFromRequest(c.Request)
		if !ok {
			c.Redirect(http.StatusSeeOther, "/login")
			c.Abort() // مهم علشان يوقف معالجة الراوت
			return
		}

		c.Next() // كمّل للهاندلر اللي بعده (w.dashboard)
	}
}
