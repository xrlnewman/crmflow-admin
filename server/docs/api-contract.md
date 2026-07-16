# CRMFlow API 契约

所有响应使用 `{ "code": 0, "message": "ok", "data": ... }`，同时附带 `traceId`。列表接口的 `data` 统一为 `{ list, total, page, pageSize }`，默认 `page=1&pageSize=20`，最大页大小为 100。

| Method | URL | 用途 |
| --- | --- | --- |
| GET | `/healthz` | 检查 API、MySQL 8.4、Redis 8 连通性 |
| POST | `/api/v1/auth/login` | 演示管理员/销售登录 |
| GET | `/api/v1/dashboard` | 销售漏斗、今日活动和跟进概览 |
| GET | `/api/v1/leads` | 商机分页 |
| GET | `/api/v1/activities` | 活动分页 |
| GET | `/api/v1/contacts` | 联系人分页 |
| GET | `/api/v1/touchpoints` | 触达记录分页 |
| GET | `/api/v1/followups` | 跟进任务分页 |
| POST | `/api/v1/deals` | 确认成交，需要 `Idempotency-Key` |
| POST | `/api/v1/touchpoints/:id/mark` | 标记签到，需要 `Idempotency-Key` |

默认不配置数据库时，API 使用内存中的虚构演示数据；写请求的幂等记录也保存在内存，重启后清空。接入生产数据库时应为线索、联系人、成交和活动表补充唯一索引与审计表。



