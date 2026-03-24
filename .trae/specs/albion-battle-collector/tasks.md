# Tasks
- [x] Task 1: 项目基础结构初始化
  - [x] SubTask 1.1: 执行 `go mod init albion_battle_collector` 初始化项目。
  - [x] SubTask 1.2: 引入 `go.mongodb.org/mongo-driver` 和并发控制相关依赖。

- [x] Task 2: 定义数据模型与核心接口
  - [x] SubTask 2.1: 在 `internal/domain` 包中定义 API 与存储数据模型 `BattleInfo`, `BattleEvent`。
  - [x] SubTask 2.2: 在 `internal/domain` 包中定义 `APIClient` 接口（`GetBattleInfo`, `GetBattleEvents`）。
  - [x] SubTask 2.3: 在 `internal/domain` 包中定义 `Repository` 接口（读写简报与详情）。
  - [x] SubTask 2.4: 在 `internal/domain` 包中定义 `CollectorService` 接口。

- [x] Task 3: 实现数据存储模块 (Repository)
  - [x] SubTask 3.1: 在 `internal/repository/mongodb` 包中实现 MongoDB 的连接与集合初始化。
  - [x] SubTask 3.2: 实现战斗简报与战斗详情的 CRUD 操作。

- [x] Task 4: 封装 API 接口 (API Client)
  - [x] SubTask 4.1: 在 `internal/client` 包中实现 `APIClient` 接口，调用 Albion 官方 API。
  - [x] SubTask 4.2: 处理 API 请求的分页逻辑（针对战斗详情）。

- [x] Task 5: 实现数据查询模块 (Service)
  - [x] SubTask 5.1: 在 `internal/service` 包中实现 `CollectorService`，集成缓存优先逻辑。
  - [x] SubTask 5.2: 引入并发控制逻辑（如利用 worker pool 模式或 `golang.org/x/sync/errgroup`），支持配置并发度。
  - [x] SubTask 5.3: 实现战斗简报与战斗详情的并发获取机制。

# Task Dependencies
- [Task 3] depends on [Task 2]
- [Task 4] depends on [Task 2]
- [Task 5] depends on [Task 3, Task 4]
