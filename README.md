# CRMFlow 客户关系管理后台

CRMFlow 是免费、开源、可自部署的客户关系管理系统，面向销售团队覆盖线索、商机、联系人、活动、跟进和成交闭环。

## 关联仓库

- [CRMFlow 移动端](https://github.com/xrlnewman/crmflow-miniapp)
- [许汝林个人博客项目页](https://field-notes-2fi.pages.dev/projects/crmflow-platform/)

## 完整闭环

1. 创建/导入线索，进入商机管道；
2. 绑定联系人并安排电话、演示、现场拜访等活动；
3. 活动完成会写入审计事件，跟进任务可幂等重试；
4. 报价、合同审批后确认成交，仪表盘实时统计转化率；
5. MySQL 持久化业务数据，Redis 8 保存幂等结果和分布式锁；未配置基础设施时自动回退内存演示模式。

所有写接口要求 `Idempotency-Key`，响应统一为 `{ code, message, data, traceId }`。

## 技术栈

- Go 1.25 + Gin + JWT
- MySQL 8.4
- Redis 8
- Vue 3 + Vite

## 本地运行

```bash
cd server
go vet ./...
go test ./...
go run ./cmd/api
```

```bash
cd web
npm install
npm test
npm run dev
```

启动完整基础设施：

```bash
docker compose -f deploy/docker-compose.yml up --build
```

默认演示账号：`13900000000` / `demo123456`。仅供本地预览，生产环境请替换密钥与账号。

## 界面截图

- `assets/screen-1.png` 登录与离线演示入口
- `assets/screen-2.png` 商机管道
- `assets/screen-3.png` 跟进日历
- `assets/screen-4.png` 客户档案

## 许可

MIT © xrlnewman
