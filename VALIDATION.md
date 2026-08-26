# gb-503 复验记录

复验日期：2026-08-22（Asia/Shanghai）

## 结论

项目已按空数据卷完成构建、启动、API、RBAC、业务状态机和内置 Browser 验收。核心流程可用，未发现阻断性错误；验收结束后已删除本项目容器、命名卷和网络。

## 静态检查

以下命令均以退出码 0 完成：

```text
backend: go test ./...
backend: go test -race ./...
backend: go vet ./...
backend: go build ./...
frontend: npx tsc --noEmit
frontend: npm run build
root: docker compose config --quiet
root: git diff --check
```

- 后端规模：40 个非测试 `.go` 文件，3511 行非测试 Go 代码，符合提示词的 30–42 文件、3000–4200 行范围。
- 前端生产构建成功。Vite 报告单包体积优化建议，但不影响构建、启动或本次交互验收。

## 空卷 Compose

执行顺序：

```text
docker compose down -v --remove-orphans
docker compose up -d --build
docker compose ps
```

从空卷启动后，MySQL、Redis、backend、frontend 均为运行状态，MySQL、Redis、backend 健康检查均为 `healthy`。`GET http://localhost:19503/healthz` 返回 `200` 和 `{"status":"ok"}`，响应携带 `X-Request-Id`。后端日志未出现 500 或 ERROR。

## API 与红线

| 验证项 | 实际结果 |
| --- | --- |
| 未登录读取计划 | `401` |
| worker 读取审计、创建站点 | 均为 `403` |
| safety_manager 读取审计 | `200` |
| 公开注册请求注入 `role=admin` | 注册 `200` 但实际角色固定为 `worker`，读取审计仍为 `403` |
| worker 创建带两个有序步骤的计划 | `200`，保存创建 request ID |
| 创建人提交复核 | `200`，`draft → review` |
| 未批准即启动 | `409` |
| worker 调用复核接口 | `403` |
| safety_manager 复核自己创建的计划 | `422`，同人复核被拒绝 |
| safety_manager 复核 worker 计划 | `200`，记录 `reviewed_by=2` |
| 无有效操作资质的 admin 启动计划 | `422` |
| 已批准计划由合格操作员启动 | `200`，`approved → executing` |
| 越过前置条件确认第二步 | `409` |
| 确认第一步 | `200`，第一步 `acknowledged`，第二步 `blocked → ready` |
| 重复确认第一步 | `409` |
| 确认第二步 | `200`，计划进入终态 `completed` |
| 再次启动已完成计划 | `409` |
| 异常回执缺少说明 | `422` |
| 合法异常回执 | `200`，步骤 `ready → failed`，计划进入终态 `aborted` |

成功回执、自动解锁和异常回执的 `StepTransition` 均保存前后状态、actor 和 request ID；`ExecutionAck` 查询保留两条成功回执及各自 request ID；审计列表可查到批准与步骤确认的 request ID。

## 内置 Browser

仅使用 Codex 内置 Browser，未使用外部 Chrome 或独立 Playwright。

- `/substations`：显示真实站点编码、变电站、电压等级、间隔和运行状态。
- `/plans`：显示版本、风险、状态、创建人；详情展示共享 `PlanStatusBadge` 和 `StepTimeline`。
- `/permits`：安全负责人实际批准由另一操作员提交的计划，确认对话框与成功反馈正常。
- `/execution`：实际启动已批准计划并确认第一步；页面显示第一步已确认、第二步由阻断变为可执行，回执表展示 actor 和 request ID。
- `/audit`：展示写请求、实体、IP、request ID 和时间。
- 控制台 `error` / `warning`：空数组。
- 390×844：五个核心页面的 `innerWidth`、`body.scrollWidth`、`documentElement.scrollWidth` 均为 390；移动导航按钮存在，无页面级横向溢出。

## 清理与 Git

执行 `docker compose down -v --remove-orphans` 后，`docker compose ps -a` 为空；按项目名过滤容器、卷和网络也均为空。

- 分支：`main`
- 保留既有提交：`3612162 feat: implement substation switching permit control`
- 本地身份：`gaobo <gaobo@benzhi.io>`
- 未创建新提交，未推送远端。
