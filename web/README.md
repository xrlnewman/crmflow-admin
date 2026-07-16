# EduFlow 教务后台 Web

Vue 3 + Vite 的 EduFlow 教培运营工作台，连接同仓库中的 Go Gin API。页面覆盖学习总览、课程中心、排课管理、学员档案、考勤记录和学习任务。

```bash
npm install
npm test
npm run dev
```

未配置 `VITE_API_BASE_URL` 时自动进入离线演示，演示数据均为虚构内容。配置后端地址并登录即可请求 `/api/v1`。
