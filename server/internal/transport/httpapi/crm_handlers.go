package httpapi

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/xrlnewman/crmflow-admin/server/internal/app/crm"
)

func pageQuery(c *gin.Context) (int, int) {
	page, pageSize := 1, 20
	if value, err := strconv.Atoi(c.Query("page")); err == nil && value > 0 {
		page = value
	}
	if value, err := strconv.Atoi(c.Query("pageSize")); err == nil && value > 0 && value <= 100 {
		pageSize = value
	}
	return page, pageSize
}
func (s *Server) dashboard(c *gin.Context) {
	ctx, cancel := timeLimit(c)
	defer cancel()
	value, err := s.crm.Dashboard(ctx)
	if err != nil {
		s.envelope(c, http.StatusInternalServerError, "读取销售概览失败", nil)
		return
	}
	s.envelope(c, http.StatusOK, "ok", value)
}
func (s *Server) courses(c *gin.Context) {
	page, pageSize := pageQuery(c)
	ctx, cancel := timeLimit(c)
	defer cancel()
	value, err := s.crm.Courses(ctx, page, pageSize)
	if err != nil {
		s.envelope(c, http.StatusInternalServerError, "读取商机失败", nil)
		return
	}
	s.envelope(c, http.StatusOK, "ok", value)
}
func (s *Server) schedules(c *gin.Context) {
	page, pageSize := pageQuery(c)
	ctx, cancel := timeLimit(c)
	defer cancel()
	value, err := s.crm.Schedules(ctx, page, pageSize)
	if err != nil {
		s.envelope(c, http.StatusInternalServerError, "读取活动失败", nil)
		return
	}
	s.envelope(c, http.StatusOK, "ok", value)
}
func (s *Server) students(c *gin.Context) {
	page, pageSize := pageQuery(c)
	ctx, cancel := timeLimit(c)
	defer cancel()
	value, err := s.crm.Students(ctx, page, pageSize)
	if err != nil {
		s.envelope(c, http.StatusInternalServerError, "读取联系人失败", nil)
		return
	}
	s.envelope(c, http.StatusOK, "ok", value)
}
func (s *Server) attendance(c *gin.Context) {
	page, pageSize := pageQuery(c)
	ctx, cancel := timeLimit(c)
	defer cancel()
	value, err := s.crm.Attendance(ctx, page, pageSize)
	if err != nil {
		s.envelope(c, http.StatusInternalServerError, "读取触达记录失败", nil)
		return
	}
	s.envelope(c, http.StatusOK, "ok", value)
}
func (s *Server) activityEvents(c *gin.Context) {
	ctx, cancel := timeLimit(c)
	defer cancel()
	value, err := s.crm.Events(ctx, c.Param("id"))
	if err != nil {
		s.envelope(c, http.StatusInternalServerError, "读取活动事件失败", nil)
		return
	}
	s.envelope(c, http.StatusOK, "ok", gin.H{"list": value, "total": len(value)})
}
func (s *Server) tasks(c *gin.Context) {
	page, pageSize := pageQuery(c)
	ctx, cancel := timeLimit(c)
	defer cancel()
	value, err := s.crm.Tasks(ctx, page, pageSize)
	if err != nil {
		s.envelope(c, http.StatusInternalServerError, "读取任务失败", nil)
		return
	}
	s.envelope(c, http.StatusOK, "ok", value)
}
func (s *Server) enroll(c *gin.Context) {
	if strings.TrimSpace(c.GetHeader("Idempotency-Key")) == "" {
		s.envelope(c, http.StatusBadRequest, "确认成交必须携带 Idempotency-Key", nil)
		return
	}
	var in struct {
		CourseID string `json:"courseId"`
	}
	if c.ShouldBindJSON(&in) != nil || in.CourseID == "" {
		s.envelope(c, http.StatusBadRequest, "商机不能为空", nil)
		return
	}
	ctx, cancel := timeLimit(c)
	defer cancel()
	value, created, err := s.crm.Enroll(ctx, in.CourseID, c.GetHeader("Idempotency-Key"))
	if errors.Is(err, crm.ErrCourseNotFound) {
		s.envelope(c, http.StatusNotFound, "商机不存在", nil)
		return
	}
	if err != nil {
		s.envelope(c, http.StatusInternalServerError, "报名失败", nil)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	s.envelope(c, status, "ok", value)
}
func (s *Server) markAttendance(c *gin.Context) {
	if strings.TrimSpace(c.GetHeader("Idempotency-Key")) == "" {
		s.envelope(c, http.StatusBadRequest, "完成活动必须携带 Idempotency-Key", nil)
		return
	}
	var in struct {
		Status string `json:"status"`
	}
	if c.ShouldBindJSON(&in) != nil || in.Status == "" {
		s.envelope(c, http.StatusBadRequest, "活动状态不能为空", nil)
		return
	}
	ctx, cancel := timeLimit(c)
	defer cancel()
	value, created, err := s.crm.MarkAttendance(ctx, c.Param("id"), in.Status, c.GetHeader("Idempotency-Key"))
	if errors.Is(err, crm.ErrScheduleNotFound) {
		s.envelope(c, http.StatusNotFound, "活动不存在", nil)
		return
	}
	if errors.Is(err, crm.ErrInvalidStatus) {
		s.envelope(c, http.StatusBadRequest, "活动状态不合法", nil)
		return
	}
	if err != nil {
		s.envelope(c, http.StatusInternalServerError, "活动更新失败", nil)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	s.envelope(c, status, "ok", value)
}
