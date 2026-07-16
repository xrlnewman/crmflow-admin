package crm

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"time"
)

var ErrCourseNotFound = errors.New("course not found")
var ErrScheduleNotFound = errors.New("schedule not found")
var ErrInvalidStatus = errors.New("invalid attendance status")

func nowUTC() string { return time.Now().UTC().Format(time.RFC3339) }

type Dashboard struct {
	TodayClasses     int `json:"todayClasses"`
	LearningProgress int `json:"learningProgress"`
	PendingTasks     int `json:"pendingTasks"`
	CurrentStreak    int `json:"currentStreak"`
	CompletedCourses int `json:"completedCourses"`
}
type Course struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Teacher  string `json:"teacher"`
	Lessons  int    `json:"lessons"`
	Enrolled int    `json:"enrolled"`
	Capacity int    `json:"capacity"`
	Color    string `json:"color"`
	Level    string `json:"level"`
}
type Schedule struct {
	ID         string `json:"id"`
	CourseID   string `json:"courseId"`
	CourseName string `json:"courseName"`
	Date       string `json:"date"`
	Time       string `json:"time"`
	Room       string `json:"room"`
	Teacher    string `json:"teacher"`
	Status     string `json:"status"`
}
type Student struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Grade    string `json:"grade"`
	Phone    string `json:"phone"`
	Progress int    `json:"progress"`
	Courses  int    `json:"courses"`
	Status   string `json:"status"`
}
type Task struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Course   string `json:"course"`
	Due      string `json:"due"`
	Status   string `json:"status"`
	Progress int    `json:"progress"`
}
type Attendance struct {
	ID         string `json:"id"`
	ScheduleID string `json:"scheduleId"`
	CourseName string `json:"courseName"`
	Date       string `json:"date"`
	Time       string `json:"time"`
	Student    string `json:"student"`
	Status     string `json:"status"`
}
type Enrollment struct {
	ID        string `json:"id"`
	CourseID  string `json:"courseId"`
	StudentID string `json:"studentId"`
	Status    string `json:"status"`
}

type Event struct {
	ID        string `json:"id"`
	Aggregate string `json:"aggregate"`
	From      string `json:"from"`
	To        string `json:"to"`
	Actor     string `json:"actor"`
	CreatedAt string `json:"createdAt"`
}

type Page[T any] struct {
	List     []T `json:"list"`
	Total    int `json:"total"`
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
}

type Service struct {
	mu          sync.Mutex
	db          *sql.DB
	dashboard   Dashboard
	courses     []Course
	schedules   []Schedule
	students    []Student
	tasks       []Task
	attendance  []Attendance
	enrollments map[string]Enrollment
	writes      map[string]string
	events      map[string][]Event
}

// NewServiceWithDB enables MySQL persistence while retaining the deterministic memory fallback.
func NewServiceWithDB(db *sql.DB) *Service { s := NewService(); s.db = db; return s }

func NewService() *Service {
	return &Service{
		dashboard:   Dashboard{TodayClasses: 18, LearningProgress: 64, PendingTasks: 7, CurrentStreak: 12, CompletedCourses: 42},
		courses:     []Course{{ID: "lead-001", Name: "星河餐饮集团数字化升级", Category: "连锁餐饮", Teacher: "林琳 · 华东销售", Lessons: 680, Enrolled: 4, Capacity: 5, Color: "#0E8A78", Level: "方案沟通"}, {ID: "lead-002", Name: "远山制造 MES 项目", Category: "智能制造", Teacher: "周启 · 企业销售", Lessons: 420, Enrolled: 3, Capacity: 4, Color: "#3D6BFF", Level: "需求确认"}, {ID: "lead-003", Name: "澄海医药 CRM 采购", Category: "医疗健康", Teacher: "顾言 · 大客户", Lessons: 260, Enrolled: 2, Capacity: 3, Color: "#E7764B", Level: "商务报价"}, {ID: "lead-004", Name: "北辰教育续约项目", Category: "教育服务", Teacher: "陈默 · 客户成功", Lessons: 150, Enrolled: 8, Capacity: 10, Color: "#D09A2E", Level: "合同审批"}},
		schedules:   []Schedule{{ID: "activity-1", CourseID: "lead-001", CourseName: "方案演示 · 星河餐饮", Date: "今天", Time: "09:30 - 10:30", Room: "视频会议", Teacher: "林琳", Status: "待完成"}, {ID: "activity-2", CourseID: "lead-002", CourseName: "采购需求确认", Date: "今天", Time: "15:00 - 16:00", Room: "客户现场", Teacher: "周启", Status: "待完成"}, {ID: "activity-3", CourseID: "lead-003", CourseName: "报价复盘", Date: "明天", Time: "14:00 - 15:00", Room: "销售会议室", Teacher: "顾言", Status: "已完成"}},
		students:    []Student{{ID: "contact-001", Name: "赵思远", Grade: "采购负责人", Phone: "138****2201", Progress: 86, Courses: 3, Status: "在跟进"}, {ID: "contact-002", Name: "程晓雯", Grade: "运营总监", Phone: "138****4438", Progress: 72, Courses: 2, Status: "在跟进"}, {ID: "contact-003", Name: "韩子墨", Grade: "信息中心", Phone: "139****1028", Progress: 64, Courses: 4, Status: "待续约"}, {ID: "contact-004", Name: "林语安", Grade: "创始人", Phone: "137****8840", Progress: 100, Courses: 1, Status: "已成交"}},
		tasks:       []Task{{ID: "followup-1", Title: "发送餐饮 SaaS 方案与报价", Course: "星河餐饮集团", Due: "今天 20:00", Status: "进行中", Progress: 60}, {ID: "followup-2", Title: "确认 MES 项目采购窗口", Course: "远山制造", Due: "明天 18:00", Status: "待完成", Progress: 0}, {ID: "followup-3", Title: "完成医药客户合同评审", Course: "澄海医药", Due: "已完成", Status: "已完成", Progress: 100}},
		attendance:  []Attendance{{ID: "touchpoint-1", ScheduleID: "activity-3", CourseName: "报价复盘", Date: "明天", Time: "14:00 - 15:00", Student: "顾言", Status: "已完成"}},
		enrollments: make(map[string]Enrollment), writes: make(map[string]string), events: make(map[string][]Event),
	}
}

func (s *Service) Dashboard(ctx context.Context) (Dashboard, error) {
	if err := ctx.Err(); err != nil {
		return Dashboard{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db != nil {
		var d Dashboard
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(stage='已成交'),0) FROM leads`).Scan(&d.TodayClasses, &d.CompletedCourses); err != nil {
			return Dashboard{}, err
		}
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM followups WHERE status <> '已完成'`).Scan(&d.PendingTasks); err != nil {
			return Dashboard{}, err
		}
		d.LearningProgress, d.CurrentStreak = 64, 12
		return d, nil
	}
	return s.dashboard, nil
}
func (s *Service) Courses(ctx context.Context, page, pageSize int) (Page[Course], error) {
	if err := ctx.Err(); err != nil {
		return Page[Course]{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db != nil {
		return s.listCoursesSQL(ctx, page, pageSize)
	}
	return paginate(s.courses, page, pageSize), nil
}
func (s *Service) Schedules(ctx context.Context, page, pageSize int) (Page[Schedule], error) {
	if err := ctx.Err(); err != nil {
		return Page[Schedule]{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db != nil {
		return s.listSchedulesSQL(ctx, page, pageSize)
	}
	return paginate(s.schedules, page, pageSize), nil
}
func (s *Service) Students(ctx context.Context, page, pageSize int) (Page[Student], error) {
	if err := ctx.Err(); err != nil {
		return Page[Student]{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db != nil {
		return s.listStudentsSQL(ctx, page, pageSize)
	}
	return paginate(s.students, page, pageSize), nil
}
func (s *Service) Tasks(ctx context.Context, page, pageSize int) (Page[Task], error) {
	if err := ctx.Err(); err != nil {
		return Page[Task]{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db != nil {
		return s.listTasksSQL(ctx, page, pageSize)
	}
	return paginate(s.tasks, page, pageSize), nil
}
func (s *Service) Attendance(ctx context.Context, page, pageSize int) (Page[Attendance], error) {
	if err := ctx.Err(); err != nil {
		return Page[Attendance]{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db != nil {
		return s.listAttendanceSQL(ctx, page, pageSize)
	}
	return paginate(s.attendance, page, pageSize), nil
}

func (s *Service) Enroll(ctx context.Context, courseID, key string) (Enrollment, bool, error) {
	if err := ctx.Err(); err != nil {
		return Enrollment{}, false, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db != nil {
		return s.enrollSQL(ctx, courseID, key)
	}
	for _, course := range s.courses {
		if course.ID == courseID {
			if key != "" {
				if id, ok := s.writes[key]; ok {
					return s.enrollments[id], false, nil
				}
			}
			value := Enrollment{ID: fmt.Sprintf("enroll-%s", courseID), CourseID: courseID, StudentID: "student-001", Status: "已报名"}
			s.enrollments[value.ID] = value
			if key != "" {
				s.writes[key] = value.ID
			}
			s.events[courseID] = append(s.events[courseID], Event{ID: fmt.Sprintf("event-%s", value.ID), Aggregate: courseID, From: "方案沟通", To: "已成交", Actor: "许汝林", CreatedAt: nowUTC()})
			return value, true, nil
		}
	}
	return Enrollment{}, false, ErrCourseNotFound
}

func (s *Service) MarkAttendance(ctx context.Context, scheduleID, status, key string) (Schedule, bool, error) {
	if err := ctx.Err(); err != nil {
		return Schedule{}, false, err
	}
	if status == "已签到" {
		status = "已完成"
	}
	if status != "已完成" && status != "缺席" {
		return Schedule{}, false, ErrInvalidStatus
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db != nil {
		return s.markAttendanceSQL(ctx, scheduleID, status, key)
	}
	if key != "" {
		if id, ok := s.writes[key]; ok {
			for _, item := range s.schedules {
				if item.ID == id {
					return item, false, nil
				}
			}
		}
	}
	for index, item := range s.schedules {
		if item.ID == scheduleID {
			item.Status = status
			s.schedules[index] = item
			if key != "" {
				s.writes[key] = item.ID
			}
			s.events[item.ID] = append(s.events[item.ID], Event{ID: fmt.Sprintf("event-%s", item.ID), Aggregate: item.ID, From: "待完成", To: item.Status, Actor: "许汝林", CreatedAt: nowUTC()})
			return item, true, nil
		}
	}
	return Schedule{}, false, ErrScheduleNotFound
}

func (s *Service) listCoursesSQL(ctx context.Context, page, size int) (Page[Course], error) {
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM leads`).Scan(&total); err != nil {
		return Page[Course]{}, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id,name,category,owner,amount,stage FROM leads ORDER BY created_at DESC LIMIT ? OFFSET ?`, size, (page-1)*size)
	if err != nil {
		return Page[Course]{}, err
	}
	defer rows.Close()
	out := []Course{}
	for rows.Next() {
		var id, name, cat, owner, stage string
		var amount float64
		if err := rows.Scan(&id, &name, &cat, &owner, &amount, &stage); err != nil {
			return Page[Course]{}, err
		}
		out = append(out, Course{ID: id, Name: name, Category: cat, Teacher: owner, Lessons: int(amount), Enrolled: 0, Capacity: 0, Color: "#0E8A78", Level: stage})
	}
	return Page[Course]{List: out, Total: total, Page: page, PageSize: size}, rows.Err()
}
func (s *Service) listStudentsSQL(ctx context.Context, page, size int) (Page[Student], error) {
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM contacts`).Scan(&total); err != nil {
		return Page[Student]{}, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id,name,title,phone,health_score,status FROM contacts ORDER BY created_at DESC LIMIT ? OFFSET ?`, size, (page-1)*size)
	if err != nil {
		return Page[Student]{}, err
	}
	defer rows.Close()
	out := []Student{}
	for rows.Next() {
		var v Student
		if err := rows.Scan(&v.ID, &v.Name, &v.Grade, &v.Phone, &v.Progress, &v.Status); err != nil {
			return Page[Student]{}, err
		}
		v.Courses = 1
		out = append(out, v)
	}
	return Page[Student]{List: out, Total: total, Page: page, PageSize: size}, rows.Err()
}
func (s *Service) listSchedulesSQL(ctx context.Context, page, size int) (Page[Schedule], error) {
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM activities`).Scan(&total); err != nil {
		return Page[Schedule]{}, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id,lead_id,subject,DATE_FORMAT(activity_date,'%Y-%m-%d'),start_time,end_time,channel,status FROM activities ORDER BY activity_date,start_time LIMIT ? OFFSET ?`, size, (page-1)*size)
	if err != nil {
		return Page[Schedule]{}, err
	}
	defer rows.Close()
	out := []Schedule{}
	for rows.Next() {
		var v Schedule
		var start, end string
		if err := rows.Scan(&v.ID, &v.CourseID, &v.CourseName, &v.Date, &start, &end, &v.Room, &v.Status); err != nil {
			return Page[Schedule]{}, err
		}
		v.Time = start + " - " + end
		v.Teacher = "销售负责人"
		out = append(out, v)
	}
	return Page[Schedule]{List: out, Total: total, Page: page, PageSize: size}, rows.Err()
}
func (s *Service) listTasksSQL(ctx context.Context, page, size int) (Page[Task], error) {
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM followups`).Scan(&total); err != nil {
		return Page[Task]{}, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id,title,contact_id,DATE_FORMAT(due_at,'%Y-%m-%d %H:%i'),status,progress FROM followups ORDER BY due_at LIMIT ? OFFSET ?`, size, (page-1)*size)
	if err != nil {
		return Page[Task]{}, err
	}
	defer rows.Close()
	out := []Task{}
	for rows.Next() {
		var v Task
		if err := rows.Scan(&v.ID, &v.Title, &v.Course, &v.Due, &v.Status, &v.Progress); err != nil {
			return Page[Task]{}, err
		}
		out = append(out, v)
	}
	return Page[Task]{List: out, Total: total, Page: page, PageSize: size}, rows.Err()
}
func (s *Service) listAttendanceSQL(ctx context.Context, page, size int) (Page[Attendance], error) {
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM touchpoints`).Scan(&total); err != nil {
		return Page[Attendance]{}, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id,activity_id,'活动触达',DATE_FORMAT(completed_at,'%Y-%m-%d'),'','',actor_id,status FROM touchpoints ORDER BY completed_at DESC LIMIT ? OFFSET ?`, size, (page-1)*size)
	if err != nil {
		return Page[Attendance]{}, err
	}
	defer rows.Close()
	out := []Attendance{}
	for rows.Next() {
		var v Attendance
		if err := rows.Scan(&v.ID, &v.ScheduleID, &v.CourseName, &v.Date, &v.Time, &v.Student, &v.Status); err != nil {
			return Page[Attendance]{}, err
		}
		out = append(out, v)
	}
	return Page[Attendance]{List: out, Total: total, Page: page, PageSize: size}, rows.Err()
}
func (s *Service) enrollSQL(ctx context.Context, leadID, key string) (Enrollment, bool, error) {
	if key != "" {
		var id, course, status string
		if err := s.db.QueryRowContext(ctx, `SELECT id,lead_id,status FROM deals WHERE idempotency_key=?`, key).Scan(&id, &course, &status); err == nil {
			return Enrollment{ID: id, CourseID: course, StudentID: "user-demo", Status: status}, false, nil
		}
	}
	var exists string
	if err := s.db.QueryRowContext(ctx, `SELECT id FROM leads WHERE id=?`, leadID).Scan(&exists); err == sql.ErrNoRows {
		return Enrollment{}, false, ErrCourseNotFound
	} else if err != nil {
		return Enrollment{}, false, err
	}
	id := fmt.Sprintf("deal-%d", time.Now().UnixNano())
	_, err := s.db.ExecContext(ctx, `INSERT INTO deals (id,lead_id,owner_id,status,idempotency_key) VALUES (?,?,?,?,?)`, id, leadID, "user-demo", "已成交", key)
	if err != nil {
		return Enrollment{}, false, err
	}
	_, _ = s.db.ExecContext(ctx, `INSERT INTO crm_events (aggregate_type,aggregate_id,from_status,to_status,actor) VALUES ('lead',?,?,?,?)`, leadID, "方案沟通", "已成交", "许汝林")
	return Enrollment{ID: id, CourseID: leadID, StudentID: "user-demo", Status: "已成交"}, true, nil
}
func (s *Service) markAttendanceSQL(ctx context.Context, id, status, key string) (Schedule, bool, error) {
	if status == "已签到" {
		status = "已完成"
	}
	var v Schedule
	var start, end string
	if err := s.db.QueryRowContext(ctx, `SELECT id,lead_id,subject,DATE_FORMAT(activity_date,'%Y-%m-%d'),start_time,end_time,channel,status FROM activities WHERE id=?`, id).Scan(&v.ID, &v.CourseID, &v.CourseName, &v.Date, &start, &end, &v.Room, &v.Status); err == sql.ErrNoRows {
		return Schedule{}, false, ErrScheduleNotFound
	} else if err != nil {
		return Schedule{}, false, err
	}
	v.Time = start + " - " + end
	v.Teacher = "销售负责人"
	_, err := s.db.ExecContext(ctx, `UPDATE activities SET status=? WHERE id=?`, status, id)
	if err != nil {
		return Schedule{}, false, err
	}
	touchID := fmt.Sprintf("touch-%d", time.Now().UnixNano())
	_, err = s.db.ExecContext(ctx, `INSERT INTO touchpoints (id,activity_id,actor_id,status,idempotency_key) VALUES (?,?,?,?,?)`, touchID, id, "user-demo", status, key)
	if err != nil {
		return Schedule{}, false, err
	}
	_, _ = s.db.ExecContext(ctx, `INSERT INTO crm_events (aggregate_type,aggregate_id,from_status,to_status,actor) VALUES ('activity',?,?,?,?)`, id, v.Status, status, "许汝林")
	v.Status = status
	return v, true, nil
}

func (s *Service) Events(ctx context.Context, aggregateID string) ([]Event, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Event(nil), s.events[aggregateID]...), nil
}

func paginate[T any](items []T, page, pageSize int) Page[T] {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	total := len(items)
	start := (page - 1) * pageSize
	if start > total {
		start = total
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	list := append([]T(nil), items[start:end]...)
	return Page[T]{List: list, Total: total, Page: page, PageSize: pageSize}
}
