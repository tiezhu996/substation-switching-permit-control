# 变电站倒闸许可编排

面向电力调度班组的安全控制平台，覆盖站点与间隔、倒闸计划、许可步骤、双人复核、执行回执和不可篡改审计链。

## Docker Compose 快速启动

```bash
cp .env.example .env
docker compose config --quiet
docker compose up -d --build
docker compose ps
```

访问地址：

- 前端：http://localhost:18503
- 后端 API：http://localhost:19503/api/v1
- 健康检查：http://localhost:19503/healthz
- MySQL：`localhost:35003`
- Redis：`localhost:36003`

演示账号：

- `13800000001 / Admin@123`：管理员（默认未配置操作资质，用于验证资质红线）。
- `13800000002 / User@123`：安全负责人，可执行异人复核和查看审计。
- `13800000003 / User@123`：监理，具备倒闸操作资质。
- `13800000004 / User@123`：操作员，具备高压电工作业资质。

停止并删除本项目容器和数据卷：

```bash
docker compose down -v --remove-orphans
```

## 主要功能

- 站点拓扑：维护变电站、间隔、电压等级和运行状态。
- 计划编排：按版本组织倒闸计划、风险等级和许可步骤。
- 许可审核：JWT + RBAC 控制审核动作，计划只能由创建人提交，批准人必须与创建/提交人不同。
- 身份边界：公开注册固定创建 `worker`，不能通过请求字段注入管理员或安全负责人角色。
- 执行回执：仅已批准计划可启动；许可步骤按前置条件依次从 `blocked` 解锁为 `ready`，每步只能确认一次。
- 不可逆记录：`ExecutionAck` 和 `StepTransition` 保存步骤前后状态、操作者、异常说明、时间和 request ID。
- 审计追踪：所有写请求自动记录操作者、实体、动作、IP 和 request ID。
- 横切能力：全局错误处理、请求追踪、接口限流、角色守卫和统一状态组件。

前端核心页面为 `/substations`、`/plans`、`/permits`、`/execution`、`/audit`。

## 本地开发

先启动 MySQL 和 Redis，或只启动依赖服务：

```bash
docker compose up -d db redis
```

后端：

```bash
cd backend
go mod download
go test ./...
go run ./cmd/server
```

前端：

```bash
cd frontend
npm ci
npm run dev
```

## 技术栈

| 层级 | 技术 |
| --- | --- |
| 前端 | React 18、TypeScript、Vite、Material UI、Ant Design、Zustand |
| 后端 | Go 1.22、Gin、GORM |
| 数据 | MySQL 8、Redis 7 |
| 安全 | JWT、RBAC、请求限流、操作审计 |
| 部署 | Docker Compose、Nginx、多阶段构建 |

## 目录结构

```text
.
├── backend/
│   ├── cmd/server/
│   └── internal/
│       ├── model/        # 四个核心实体及审计、用户
│       ├── dto/          # 请求/响应结构
│       ├── repository/   # GORM 数据访问
│       ├── service/      # 状态机与事务逻辑
│       ├── handler/      # HTTP 处理器
│       ├── router/       # 按实体注册路由
│       ├── middleware/   # auth/rbac/audit/error/rate-limit/request-id
│       ├── constants/    # 角色、计划与步骤枚举
│       └── util/
├── frontend/src/
│   ├── api/              # 按实体拆分请求
│   ├── stores/           # Zustand 状态
│   ├── types/
│   ├── components/common/
│   ├── hooks/
│   ├── pages/
│   ├── router/
│   └── utils/
├── database/init.sql
├── docker-compose.yml
└── .env.example
```

## 共享枚举和状态机位置

`PlanStatus`：`draft / review / approved / executing / completed / aborted`。允许的主链为 `draft → review → approved → executing → completed`；复核驳回或执行异常进入终态 `aborted`。

- 后端定义：`backend/internal/constants/execution.go`
- 后端使用：`backend/internal/model/switching_plan.go`、`backend/internal/service/switching_plan_service.go`、`backend/internal/util/http.go`
- 前端定义：`frontend/src/constants/plan.ts`
- 前端使用：`frontend/src/components/common/PlanStatusBadge.tsx`、`frontend/src/pages/PlanManage.tsx`、`frontend/src/pages/PermitReview.tsx`、`frontend/src/pages/ExecutionManage.tsx`

`StepStatus`：`blocked / ready / acknowledged / failed`。

- 后端定义：`backend/internal/constants/execution.go`
- 后端使用：`backend/internal/model/permit_step.go`、`backend/internal/service/switching_plan_service.go`、`backend/internal/service/execution_ack_service.go`
- 前端定义：`frontend/src/constants/plan.ts`
- 前端使用：`frontend/src/components/common/StepTimeline.tsx`、`frontend/src/pages/PlanManage.tsx`、`frontend/src/pages/PermitReview.tsx`、`frontend/src/pages/ExecutionManage.tsx`

## 核心状态接口

| 接口 | 权限与约束 |
| --- | --- |
| `POST /api/v1/plans` | 创建草稿和有序许可步骤 |
| `POST /api/v1/plans/:id/submit` | 仅创建人且具备有效资质可提交复核 |
| `POST /api/v1/plans/:id/review` | 仅管理员/安全负责人；必须异人复核 |
| `POST /api/v1/plans/:id/start` | 仅已批准计划且操作人资质有效 |
| `POST /api/v1/execution` | 仅当前 `ready` 步骤；成功解锁下一步，异常终止计划 |
| `GET /api/v1/audit-logs` | 管理员/安全负责人读取写请求审计和 request ID |

## 环境变量

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `COMPOSE_PROJECT_NAME` | `substation-switching-permit-control` | 固定英文 Compose 名，支持中文父目录 |
| `FRONTEND_PORT` | `18503` | 前端映射端口 |
| `BACKEND_PORT` | `19503` | 后端映射端口 |
| `DB_PORT` | `35003` | MySQL 映射端口 |
| `REDIS_PORT` | `36003` | Redis 映射端口 |
| `DB_NAME/DB_USER/DB_PASSWORD` | 见 `.env.example` | 数据库连接 |
| `JWT_SECRET` | 示例值 | 生产环境必须替换 |

## API 冒烟示例

```bash
curl http://localhost:19503/healthz
curl -X POST http://localhost:19503/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"phone":"13800000001","password":"Admin@123"}'
```

## License

MIT
