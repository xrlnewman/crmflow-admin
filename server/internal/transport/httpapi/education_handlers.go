package httpapi

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/xrlnewman/eduflow-admin/server/internal/app/education"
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
	value, err := s.education.Dashboard(ctx)
	if err != nil {
		s.envelope(c, http.StatusInternalServerError, "读取学习概览失败", nil)
		return
	}
	s.envelope(c, http.StatusOK, "ok", value)
}
func (s *Server) courses(c *gin.Context) {
	page, pageSize := pageQuery(c)
	ctx, cancel := timeLimit(c)
	defer cancel()
	value, err := s.education.Courses(ctx, page, pageSize)
	if err != nil {
		s.envelope(c, http.StatusInternalServerError, "读取课程失败", nil)
		return
	}
	s.envelope(c, http.StatusOK, "ok", value)
}
func (s *Server) schedules(c *gin.Context) {
	page, pageSize := pageQuery(c)
	ctx, cancel := timeLimit(c)
	defer cancel()
	value, err := s.education.Schedules(ctx, page, pageSize)
	if err != nil {
		s.envelope(c, http.StatusInternalServerError, "读取排课失败", nil)
		return
	}
	s.envelope(c, http.StatusOK, "ok", value)
}
func (s *Server) students(c *gin.Context) {
	page, pageSize := pageQuery(c)
	ctx, cancel := timeLimit(c)
	defer cancel()
	value, err := s.education.Students(ctx, page, pageSize)
	if err != nil {
		s.envelope(c, http.StatusInternalServerError, "读取学员失败", nil)
		return
	}
	s.envelope(c, http.StatusOK, "ok", value)
}
func (s *Server) attendance(c *gin.Context) {
	page, pageSize := pageQuery(c)
	ctx, cancel := timeLimit(c)
	defer cancel()
	value, err := s.education.Attendance(ctx, page, pageSize)
	if err != nil {
		s.envelope(c, http.StatusInternalServerError, "读取考勤失败", nil)
		return
	}
	s.envelope(c, http.StatusOK, "ok", value)
}
func (s *Server) tasks(c *gin.Context) {
	page, pageSize := pageQuery(c)
	ctx, cancel := timeLimit(c)
	defer cancel()
	value, err := s.education.Tasks(ctx, page, pageSize)
	if err != nil {
		s.envelope(c, http.StatusInternalServerError, "读取任务失败", nil)
		return
	}
	s.envelope(c, http.StatusOK, "ok", value)
}
func (s *Server) enroll(c *gin.Context) {
	var in struct {
		CourseID string `json:"courseId"`
	}
	if c.ShouldBindJSON(&in) != nil || in.CourseID == "" {
		s.envelope(c, http.StatusBadRequest, "课程不能为空", nil)
		return
	}
	ctx, cancel := timeLimit(c)
	defer cancel()
	value, created, err := s.education.Enroll(ctx, in.CourseID, c.GetHeader("Idempotency-Key"))
	if errors.Is(err, education.ErrCourseNotFound) {
		s.envelope(c, http.StatusNotFound, "课程不存在", nil)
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
	var in struct {
		Status string `json:"status"`
	}
	if c.ShouldBindJSON(&in) != nil || in.Status == "" {
		s.envelope(c, http.StatusBadRequest, "考勤状态不能为空", nil)
		return
	}
	ctx, cancel := timeLimit(c)
	defer cancel()
	value, created, err := s.education.MarkAttendance(ctx, c.Param("id"), in.Status, c.GetHeader("Idempotency-Key"))
	if errors.Is(err, education.ErrScheduleNotFound) {
		s.envelope(c, http.StatusNotFound, "排课不存在", nil)
		return
	}
	if errors.Is(err, education.ErrInvalidStatus) {
		s.envelope(c, http.StatusBadRequest, "考勤状态不合法", nil)
		return
	}
	if err != nil {
		s.envelope(c, http.StatusInternalServerError, "考勤更新失败", nil)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	s.envelope(c, status, "ok", value)
}
