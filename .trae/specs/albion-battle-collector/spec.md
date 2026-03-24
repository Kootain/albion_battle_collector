# Albion Battle Collector Spec (Phase 1)

## Why
我们需要一个基于 Golang 的数据采集工具，用于获取 Albion Online 玩家的战斗简报（Battle Info）和战斗详情（Battle Events）。本期（第一期）主要聚焦于核心 API 的封装、数据模型的定义、MongoDB 持久化存储，以及支持高并发的数据查询服务。

## What Changes
- 使用 Golang 构建第一期战斗数据采集基础架构。
- 封装 Albion Online 的官方 API。
- 定义 API 数据模型和存储数据模型。
- 实现基于 MongoDB 的数据读写模块。
- 实现数据查询模块（Service），封装对 API 和存储的调用逻辑。
- 引入并发获取机制，支持配置并发度，同时拉取战斗简报与战斗详情。

## Impact
- Affected specs: 无，全新项目（第一期）。
- Affected code: 建立标准的 Go 工程结构。

## ADDED Requirements
### Requirement: 数据模型定义
- 定义用于 API 交互和 MongoDB 存储的领域模型 `BattleInfo` 和 `BattleEvent`。
- 定义配置结构，支持并发度设置。

### Requirement: API 接口封装 (API Client)
- 封装战斗简报 API (`/api/gameinfo/battles/{battleID}`)。
- 封装战斗详情 API (`/api/gameinfo/events/battle/{battleID}`)，包含分页逻辑 (`offset=0&limit=51`)。

### Requirement: 数据存储模块 (Repository)
- 基于 MongoDB 实现存储读写模块。
- 提供 `BattleInfo` 和 `BattleEvent` 的存储和检索接口。

### Requirement: 数据查询模块 (Service)
- 封装 API 和存储模块的调用：查询时先查存储，未命中再请求 API 并写入存储。
- **并发机制**：获取某个战斗的完整数据时，允许战斗简报和战斗详情的获取并发进行。
- **并发度配置**：支持配置最大并发数，以控制 API 请求频率与资源占用。
