# EduFlow API 契约

所有响应使用 `{ "code": 0, "message": "ok", "data": ... }`，同时附带 `traceId`。列表接口的 `data` 统一为 `{ list, total, page, pageSize }`，默认 `page=1&pageSize=20`，最大页大小为 100。

| Method | URL | 用途 |
| --- | --- | --- |
| GET | `/healthz` | 检查 API、MySQL 8.4、Redis 8 连通性 |
| POST | `/api/v1/auth/login` | 演示管理员/学员登录 |
| GET | `/api/v1/dashboard` | 学习进度、今日课程和任务概览 |
| GET | `/api/v1/courses` | 课程分页 |
| GET | `/api/v1/schedules` | 排课分页 |
| GET | `/api/v1/students` | 学员分页 |
| GET | `/api/v1/attendance` | 考勤分页 |
| GET | `/api/v1/tasks` | 学习任务分页 |
| POST | `/api/v1/enrollments` | 报名课程，需要 `Idempotency-Key` |
| POST | `/api/v1/attendance/:id/mark` | 标记签到，需要 `Idempotency-Key` |

默认不配置数据库时，API 使用内存中的虚构演示数据；写请求的幂等记录也保存在内存，重启后清空。接入生产数据库时应为课程、学员、报名和考勤表补充唯一索引与审计表。
