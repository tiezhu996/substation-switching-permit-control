请生成 `substation-switching-permit-control`「变电站倒闸许可编排」Go 全栈项目，面向电力调度班组管理开关操作计划、许可步骤、执行回执和风险校验。项目重点是安全状态机与审批链，不做财务、订单、仓库或通用 OA。

## 项目主要需求

复杂度下限：核心实体不少于 3 个、核心页面不少于 4 个、横切关注点不少于 2 个、共享前端组件不少于 3 个、自定义 hooks/utils 不少于 2 个、后端中间件不少于 2 个。

### 核心实体

`Substation`（站点和间隔）、`SwitchingPlan`（操作计划与版本）、`PermitStep`（许可步骤与前置条件）、`ExecutionAck`（执行回执和异常）全链路贯穿数据库、Go 分层和前端。

### 核心页面

`/substations` 站点拓扑；`/plans` 计划编排；`/permits` 许可审核；`/execution` 执行回执；`/audit` 审计。`PlanStatusBadge` 在计划和许可页共用，`StepTimeline` 在许可和执行页共用。

### 横切关注点

RBAC 与双人复核：角色、Go middleware、路由守卫、前端操作显隐共同实现；不可逆状态迁移审计：每次步骤确认记录前后状态、操作者和 request ID；加入全局错误处理和限流中间件。

### 共享枚举/组件

定义并同步 `PlanStatus`（draft/review/approved/executing/completed/aborted）与 `StepStatus`（blocked/ready/acknowledged/failed）。共享 `StatusBadge`、`StepTimeline`、`ConfirmDialog`，hooks 至少 `useAuth`、`usePagination`。

### 技术与规模要求

前端 React 18 + TypeScript + Vite + Material UI；后端 Go 1.22 + Gin + GORM；MySQL + Redis。目标 3000–4200 行、30–42 个 `.go` 文件，实体/服务/处理器/路由必须分文件。

### 文件结构强制清单

前端目录固定包含 `api/stores/types/components/common/hooks/pages/router/utils`；后端固定包含 `model/dto/repository/service/handler/router/middleware/constants/util`。README 必须列出枚举定义和状态机出现位置。

### 结构红线

严禁合并职责到单一文件；状态机、权限和审计改动必须能触达多个层次。

### 部署与交付

根目录必须提供 `docker-compose.yml`（顶层 `name: substation-switching-permit-control`，且不写 `version:`）、`.env` 和 `.env.example`（均含 `COMPOSE_PROJECT_NAME=substation-switching-permit-control`）、`README.md`、`frontend/Dockerfile`、`backend/Dockerfile` 和 `frontend/nginx.conf`。前端端口 `18503`、后端端口 `19503`；Nginx 配置将 `/api` 代理到 `backend:8080`，数据库健康检查、命名卷和 `condition: service_healthy` 依赖齐全。必须提供真实 `/healthz`、Git 初始化，并能在中文目录使用 `docker compose up -d`。
