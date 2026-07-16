# EduFlow 教培管理后台

EduFlow 是一个免费、开源、可自部署的课程与学员管理平台。本仓库把 Vue 3 教务后台和 Go Gin API 放在一起，覆盖课程、排课、学员、考勤与学习任务，适合小型教培机构做二次开发。

## 关联仓库

- [EduFlow 学员小程序](https://github.com/xrlnewman/eduflow-miniapp)
- [许汝林个人博客项目页](https://field-notes-2fi.pages.dev/projects/eduflow-platform/)

## 技术栈

- Go 1.25 + Gin
- MySQL 8.4
- Redis 8
- Vue 3 + Vite

## 本地运行

API：

```bash
cd server
go vet ./...
go test ./...
go run ./cmd/api
```

后台：

```bash
cd web
npm install
npm test
npm run dev
```

完整基础设施示例在 `deploy/docker-compose.yml`，默认内存演示模式不需要数据库；配置 `MYSQL_DSN`、`REDIS_ADDR` 和 `JWT_SECRET` 后可接入真实环境。密钥不能写入仓库。Compose 固定使用 MySQL 8.4 与 Redis 8，默认库名为 `eduflow`。

默认演示管理员：`13900000000` / `demo123456`。仅用于本地预览，生产环境必须替换。

## 产品边界

首版包含课程目录、排课、学员档案、考勤和学习任务；支付、直播、短信、未成年人画像和商业收费暂不包含。姓名、课程和进度均为虚构演示数据。

## 许可

MIT © xrlnewman
