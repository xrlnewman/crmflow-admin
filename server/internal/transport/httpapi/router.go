package httpapi

import (
	"context"
	"database/sql"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/xrlnewman/crmflow-admin/server/internal/app/crm"
	"github.com/xrlnewman/crmflow-admin/server/internal/config"
	platformauth "github.com/xrlnewman/crmflow-admin/server/internal/platform/auth"
	"github.com/xrlnewman/crmflow-admin/server/internal/platform/cache"
)

type Dependencies struct {
	DB    *sql.DB
	Redis *cache.RedisLocker
}
type Server struct {
	cfg  config.Config
	crm  *crm.Service
	deps Dependencies
}

func NewRouter(cfg config.Config) *gin.Engine { return NewRouterWithDeps(cfg, Dependencies{}) }
func NewRouterWithDeps(cfg config.Config, deps Dependencies) *gin.Engine {
	crmService := crm.NewService()
	if deps.DB != nil {
		crmService = crm.NewServiceWithDB(deps.DB)
	}
	s := &Server{cfg: cfg, crm: crmService, deps: deps}
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery(), traceMiddleware(), corsMiddleware(cfg.CORSOrigins))
	r.GET("/healthz", s.health)
	api := r.Group("/api/v1")
	api.POST("/auth/login", s.login)
	protected := api.Group("")
	protected.Use(s.requireAuth())
	protected.GET("/auth/me", s.me)
	protected.POST("/auth/logout", s.logout)
	protected.GET("/dashboard", s.dashboard)
	protected.GET("/courses", s.courses)
	protected.GET("/schedules", s.schedules)
	protected.GET("/students", s.students)
	protected.GET("/attendance", s.attendance)
	protected.GET("/tasks", s.tasks)
	protected.POST("/enrollments", s.enroll)
	protected.POST("/attendance/:id/mark", s.markAttendance)
	// CRMFlow 领域别名：保持前端语义清晰，同时复用相同的分页、幂等与鉴权链路。
	protected.GET("/leads", s.courses)
	protected.GET("/activities", s.schedules)
	protected.GET("/activities/:id/events", s.activityEvents)
	protected.GET("/contacts", s.students)
	protected.GET("/touchpoints", s.attendance)
	protected.GET("/followups", s.tasks)
	protected.POST("/deals", s.enroll)
	protected.POST("/activities/:id/complete", s.markAttendance)
	return r
}

func corsMiddleware(rawOrigins string) gin.HandlerFunc {
	allowed := map[string]struct{}{}
	for _, origin := range strings.Split(rawOrigins, ",") {
		if value := strings.TrimSpace(origin); value != "" {
			allowed[value] = struct{}{}
		}
	}
	return func(c *gin.Context) {
		origin := strings.TrimSpace(c.GetHeader("Origin"))
		if origin != "" {
			if _, ok := allowed["*"]; ok {
				c.Header("Access-Control-Allow-Origin", "*")
			} else if _, ok := allowed[origin]; ok {
				c.Header("Access-Control-Allow-Origin", origin)
				c.Header("Vary", "Origin")
			}
		}
		c.Header("Access-Control-Allow-Methods", "GET,POST,OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Authorization,Content-Type,Idempotency-Key,X-Trace-Id")
		c.Header("Access-Control-Expose-Headers", "X-Trace-Id")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func traceMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader("X-Trace-Id")
		if id == "" {
			id = "trace-" + uuid.NewString()
		}
		c.Set("traceId", id)
		c.Header("X-Trace-Id", id)
		c.Next()
	}
}
func (s *Server) envelope(c *gin.Context, status int, message string, data any) {
	trace, _ := c.Get("traceId")
	c.JSON(status, gin.H{"code": codeValue(status), "message": message, "data": data, "traceId": trace})
}
func codeValue(status int) any {
	if status < 400 {
		return 0
	}
	switch status {
	case http.StatusUnauthorized:
		return "AUTH_REQUIRED"
	case http.StatusNotFound:
		return "NOT_FOUND"
	case http.StatusBadRequest:
		return "VALIDATION_FAILED"
	case http.StatusConflict:
		return "IDEMPOTENCY_CONFLICT"
	default:
		return "INTERNAL_ERROR"
	}
}
func timeLimit(c *gin.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(c.Request.Context(), 2*time.Second)
}

func (s *Server) health(c *gin.Context) {
	data := gin.H{"status": "ok", "mysql": "not_configured", "redis": "not_configured"}
	ctx, cancel := timeLimit(c)
	defer cancel()
	status := http.StatusOK
	if s.deps.DB != nil {
		if err := s.deps.DB.PingContext(ctx); err != nil {
			data["mysql"] = "unavailable"
			status = http.StatusServiceUnavailable
		} else {
			data["mysql"] = "ok"
		}
	}
	if s.deps.Redis != nil {
		if err := s.deps.Redis.Ping(ctx); err != nil {
			data["redis"] = "unavailable"
			status = http.StatusServiceUnavailable
		} else {
			data["redis"] = "ok"
		}
	}
	s.envelope(c, status, "ok", data)
}
func (s *Server) login(c *gin.Context) {
	var in struct {
		Phone    string `json:"phone"`
		Password string `json:"password"`
	}
	if c.ShouldBindJSON(&in) != nil || in.Phone == "" || in.Password == "" {
		s.envelope(c, http.StatusBadRequest, "账号和密码不能为空", nil)
		return
	}
	if (in.Phone != "13900000000" && in.Phone != "13800000000") || in.Password != "demo123456" {
		s.envelope(c, http.StatusUnauthorized, "账号或密码错误", nil)
		return
	}
	role, name := "admin", "教务管理员"
	if in.Phone == "13800000000" {
		role, name = "student", "许小满"
	}
	token, err := platformauth.Issue(s.cfg.JWTSecret, "user-demo", role, 2*time.Hour)
	if err != nil {
		s.envelope(c, http.StatusInternalServerError, "登录失败", nil)
		return
	}
	s.envelope(c, http.StatusOK, "ok", gin.H{"accessToken": token, "tokenType": "Bearer", "expiresIn": 7200, "user": gin.H{"id": "user-demo", "name": name, "role": role}})
}
func (s *Server) requireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		raw := strings.TrimSpace(strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer "))
		if raw == "" {
			s.envelope(c, http.StatusUnauthorized, "请先登录", nil)
			c.Abort()
			return
		}
		claims, err := platformauth.Parse(s.cfg.JWTSecret, raw)
		if err != nil {
			s.envelope(c, http.StatusUnauthorized, "登录已失效", nil)
			c.Abort()
			return
		}
		c.Set("claims", claims)
		c.Next()
	}
}
func claimsOf(c *gin.Context) platformauth.Claims {
	claims, _ := c.Get("claims")
	return claims.(platformauth.Claims)
}
func (s *Server) me(c *gin.Context) {
	cl := claimsOf(c)
	s.envelope(c, http.StatusOK, "ok", gin.H{"id": cl.UserID, "name": "教务管理员", "role": cl.Role})
}
func (s *Server) logout(c *gin.Context) { s.envelope(c, http.StatusOK, "ok", gin.H{}) }
