package education

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

var ErrCourseNotFound = errors.New("course not found")
var ErrScheduleNotFound = errors.New("schedule not found")
var ErrInvalidStatus = errors.New("invalid attendance status")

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

type Page[T any] struct {
	List     []T `json:"list"`
	Total    int `json:"total"`
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
}

type Service struct {
	mu          sync.Mutex
	dashboard   Dashboard
	courses     []Course
	schedules   []Schedule
	students    []Student
	tasks       []Task
	attendance  []Attendance
	enrollments map[string]Enrollment
	writes      map[string]string
}

func NewService() *Service {
	return &Service{
		dashboard:   Dashboard{TodayClasses: 2, LearningProgress: 72, PendingTasks: 3, CurrentStreak: 12, CompletedCourses: 4},
		courses:     []Course{{ID: "course-english", Name: "自然拼读进阶", Category: "英语启蒙", Teacher: "林老师", Lessons: 24, Enrolled: 18, Capacity: 20, Color: "#6D4AFF", Level: "进阶"}, {ID: "course-code", Name: "少儿编程启蒙", Category: "编程启蒙", Teacher: "周老师", Lessons: 16, Enrolled: 12, Capacity: 16, Color: "#18A889", Level: "基础"}, {ID: "course-art", Name: "创意美术小课堂", Category: "艺术素养", Teacher: "顾老师", Lessons: 12, Enrolled: 9, Capacity: 12, Color: "#FF7A59", Level: "兴趣"}, {ID: "course-math", Name: "思维数学挑战营", Category: "数学思维", Teacher: "陈老师", Lessons: 20, Enrolled: 15, Capacity: 18, Color: "#E7A72B", Level: "进阶"}},
		schedules:   []Schedule{{ID: "schedule-1", CourseID: "course-english", CourseName: "自然拼读进阶", Date: "今天", Time: "09:30 - 10:30", Room: "A-203", Teacher: "林老师", Status: "待签到"}, {ID: "schedule-2", CourseID: "course-code", CourseName: "少儿编程启蒙", Date: "今天", Time: "15:00 - 16:00", Room: "创客教室", Teacher: "周老师", Status: "待签到"}, {ID: "schedule-3", CourseID: "course-art", CourseName: "创意美术小课堂", Date: "明天", Time: "14:00 - 15:00", Room: "艺术教室", Teacher: "顾老师", Status: "已完成"}},
		students:    []Student{{ID: "student-001", Name: "许小满", Grade: "三年级", Phone: "138****2201", Progress: 86, Courses: 3, Status: "在读"}, {ID: "student-002", Name: "周知行", Grade: "二年级", Phone: "138****4438", Progress: 72, Courses: 2, Status: "在读"}, {ID: "student-003", Name: "顾星河", Grade: "四年级", Phone: "139****1028", Progress: 64, Courses: 4, Status: "待续费"}, {ID: "student-004", Name: "林语安", Grade: "一年级", Phone: "137****8840", Progress: 100, Courses: 1, Status: "已结课"}},
		tasks:       []Task{{ID: "task-1", Title: "完成自然拼读第 6 课", Course: "自然拼读进阶", Due: "今天 20:00", Status: "进行中", Progress: 60}, {ID: "task-2", Title: "提交 Scratch 小作品", Course: "少儿编程启蒙", Due: "明天 18:00", Status: "待完成", Progress: 0}, {ID: "task-3", Title: "复习单元词卡", Course: "自然拼读进阶", Due: "已完成", Status: "已完成", Progress: 100}},
		attendance:  []Attendance{{ID: "attendance-1", ScheduleID: "schedule-3", CourseName: "创意美术小课堂", Date: "明天", Time: "14:00 - 15:00", Student: "许小满", Status: "已签到"}},
		enrollments: make(map[string]Enrollment), writes: make(map[string]string),
	}
}

func (s *Service) Dashboard(ctx context.Context) (Dashboard, error) {
	if err := ctx.Err(); err != nil {
		return Dashboard{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.dashboard, nil
}
func (s *Service) Courses(ctx context.Context, page, pageSize int) (Page[Course], error) {
	if err := ctx.Err(); err != nil {
		return Page[Course]{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return paginate(s.courses, page, pageSize), nil
}
func (s *Service) Schedules(ctx context.Context, page, pageSize int) (Page[Schedule], error) {
	if err := ctx.Err(); err != nil {
		return Page[Schedule]{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return paginate(s.schedules, page, pageSize), nil
}
func (s *Service) Students(ctx context.Context, page, pageSize int) (Page[Student], error) {
	if err := ctx.Err(); err != nil {
		return Page[Student]{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return paginate(s.students, page, pageSize), nil
}
func (s *Service) Tasks(ctx context.Context, page, pageSize int) (Page[Task], error) {
	if err := ctx.Err(); err != nil {
		return Page[Task]{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return paginate(s.tasks, page, pageSize), nil
}
func (s *Service) Attendance(ctx context.Context, page, pageSize int) (Page[Attendance], error) {
	if err := ctx.Err(); err != nil {
		return Page[Attendance]{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return paginate(s.attendance, page, pageSize), nil
}

func (s *Service) Enroll(ctx context.Context, courseID, key string) (Enrollment, bool, error) {
	if err := ctx.Err(); err != nil {
		return Enrollment{}, false, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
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
			return value, true, nil
		}
	}
	return Enrollment{}, false, ErrCourseNotFound
}

func (s *Service) MarkAttendance(ctx context.Context, scheduleID, status, key string) (Schedule, bool, error) {
	if err := ctx.Err(); err != nil {
		return Schedule{}, false, err
	}
	if status != "已签到" && status != "缺席" {
		return Schedule{}, false, ErrInvalidStatus
	}
	s.mu.Lock()
	defer s.mu.Unlock()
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
			return item, true, nil
		}
	}
	return Schedule{}, false, ErrScheduleNotFound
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
