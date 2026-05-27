# 承诺项履约风险评分 API

一个基于 Go + Echo + PostgreSQL 的承诺项履约风险评分服务，帮助客户成功团队根据路线图阶段、承诺窗口、负责人更新频率和客户等级计算每个承诺项的履约风险。

## 项目概述

### 业务场景

客户成功团队需要根据多个维度评估每个承诺项的履约风险：
- **路线图阶段**：阶段越早，不确定性越高
- **承诺窗口**：窗口越近且更新越少，风险越高
- **负责人更新频率**：更新越少，风险越高
- **客户等级**：等级越高，权重越大
- **顺延历史**：连续顺延会叠加惩罚

### 目标用户

- 客户成功经理
- 交付经理
- 产品运营

## 技术栈

- **语言**: Go 1.21+
- **Web框架**: Echo v4
- **数据库**: PostgreSQL 15
- **容器化**: Docker Compose（仅用于数据库）

## 项目结构

```
.
├── src/
│   ├── main.go              # 应用入口
│   ├── config/              # 配置管理
│   ├── models/              # 数据模型（8个核心实体）
│   ├── schemas/             # 请求响应结构
│   ├── repositories/        # 数据访问层
│   ├── services/            # 业务逻辑层
│   ├── handlers/            # 请求处理层
│   ├── routes/              # 路由配置
│   ├── db/                  # 数据库连接和迁移
│   ├── seed/                # 种子数据
│   └── utils/               # 工具函数
├── tests/
│   ├── unit/                # 单元测试
│   ├── integration/         # 集成测试
│   └── api/                 # API测试
├── scripts/                 # 辅助脚本
├── docker-compose.yml       # Docker配置
├── go.mod                   # Go模块定义
├── .env.example             # 环境变量示例
└── README.md                # 项目文档
```

## 核心实体

1. **Customer（客户）**: tier, contract_value
2. **RoadmapItem（路线图条目）**: stage, target_date
3. **Commitment（承诺项）**: customer_id, item_id, window_end
4. **OwnerUpdate（更新记录）**: commitment_id, content
5. **DelayEvent（顺延事件）**: reason, days
6. **RiskScore（风险评分）**: commitment_id, score
7. **CommunicationNote（沟通纪要）**: customer_id, summary
8. **ScoreRule（评分规则）**: name, weight

## 快速开始

### 1. 环境准备

确保已安装：
- Go 1.21+
- Docker 和 Docker Compose
- Make（可选）

### 2. 安装依赖

```bash
go mod download
```

### 3. 配置环境变量

```bash
cp .env.example .env
```

### 4. 启动数据库

```bash
chmod +x scripts/*.sh
./scripts/start-db.sh
```

或直接使用：

```bash
docker-compose up -d
```

### 5. 初始化数据库

```bash
./scripts/init-db.sh
```

或手动执行：

```bash
go run src/main.go --migrate --seed
```

### 6. 启动服务

```bash
go run src/main.go
```

服务将在 `http://localhost:8080` 启动。

## API 文档

### 基础路径

```
http://localhost:8080/api/v1
```

### 核心 API

#### 1. 健康检查

```
GET /health
```

#### 2. 客户管理

```
POST   /customers           # 创建客户
GET    /customers           # 获取客户列表
GET    /customers/:id       # 获取客户详情
PUT    /customers/:id       # 更新客户
DELETE /customers/:id       # 删除客户
```

#### 3. 路线图条目

```
POST   /roadmap-items       # 创建路线图条目
GET    /roadmap-items       # 获取路线图列表
GET    /roadmap-items/:id   # 获取路线图详情
PUT    /roadmap-items/:id   # 更新路线图
DELETE /roadmap-items/:id   # 删除路线图
```

#### 4. 承诺项管理

```
POST   /commitments                    # 创建承诺项
GET    /commitments                    # 获取承诺项列表
GET    /commitments/:id                # 获取承诺项详情
GET    /commitments/:id/detail         # 获取承诺项详细信息（含风险评分）
PUT    /commitments/:id                # 更新承诺项
DELETE /commitments/:id                # 删除承诺项
GET    /commitments/customer/:customer_id  # 获取客户的承诺项
```

#### 5. 更新记录

```
POST   /owner-updates                      # 创建更新记录
GET    /owner-updates/:id                  # 获取更新记录
DELETE /owner-updates/:id                  # 删除更新记录
GET    /owner-updates/commitment/:commitment_id  # 获取承诺项的更新记录
```

#### 6. 顺延事件

```
POST   /delay-events                      # 创建顺延事件
GET    /delay-events/:id                  # 获取顺延事件
DELETE /delay-events/:id                  # 删除顺延事件
GET    /delay-events/commitment/:commitment_id  # 获取承诺项的顺延事件
```

#### 7. 风险评分

```
POST   /risk-scores/calculate        # 计算单个承诺项风险
POST   /risk-scores/calculate-all    # 计算所有承诺项风险
GET    /risk-scores                  # 获取风险评分列表
GET    /risk-scores/leaderboard      # 获取风险排行榜
GET    /risk-scores/:id              # 获取风险评分详情
DELETE /risk-scores/:id              # 删除风险评分
GET    /risk-scores/commitment/:commitment_id  # 获取承诺项的风险评分
```

#### 8. 沟通纪要

```
POST   /communication-notes           # 创建沟通纪要
GET    /communication-notes           # 获取沟通纪要列表
GET    /communication-notes/:id       # 获取沟通纪要详情
DELETE /communication-notes/:id       # 删除沟通纪要
GET    /communication-notes/customer/:customer_id  # 获取客户的沟通纪要
```

#### 9. 规则配置

```
POST   /score-rules                # 创建评分规则
GET    /score-rules                # 获取规则列表
GET    /score-rules/active         # 获取激活的规则
GET    /score-rules/category/:category  # 按类别获取规则
GET    /score-rules/:id            # 获取规则详情
PUT    /score-rules/:id            # 更新规则
DELETE /score-rules/:id            # 删除规则
```

## 风险评分算法

风险评分基于以下因素计算（总分100分）：

### 1. 客户等级权重（最高20分）

- Enterprise: 权重 1.0，风险分数 0
- Premium: 权重 0.8，风险分数 4
- Standard: 权重 0.6，风险分数 8
- Basic: 权重 0.4，风险分数 12

### 2. 承诺窗口紧迫度（最高30分）

- 已过期: 30分
- 剩余 ≤7天: 25分
- 剩余 ≤14天: 15分
- 剩余 ≤30天: 8分
- 剩余 >30天: 0分

### 3. 更新频率（最高20分）

- 无更新: 20分
- 1次更新: 12分
- 2-3次更新: 6分
- 4次以上更新: 0分

### 4. 顺延历史（最高20分）

- 每次顺延: +5分
- 每顺延一天: +0.5分
- 总分上限: 20分

### 5. 路线图阶段不确定性（最高10分）

- Discovery: 不确定性 1.0，风险分数 10
- Planning: 不确定性 0.85，风险分数 8.5
- Development: 不确定性 0.65，风险分数 6.5
- Testing: 不确定性 0.45，风险分数 4.5
- Deployment: 不确定性 0.25，风险分数 2.5
- Completed: 不确定性 0.1，风险分数 1

### 风险等级

- **Critical**: 80-100分
- **High**: 60-79分
- **Medium**: 40-59分
- **Low**: 0-39分

## 测试

### 运行所有测试

```bash
./scripts/run-tests.sh
```

### 运行特定测试

```bash
# 单元测试
go test ./tests/unit/... -v

# 集成测试
go test ./tests/integration/... -v

# API测试
go test ./tests/api/... -v
```

## 数据重置

### 重置数据库

```bash
./scripts/reset-db.sh
```

这将删除所有表并重新创建，同时填充种子数据。

### 仅重新填充种子数据

```bash
go run src/main.go --seed
```

## 示例数据

种子数据包含：

- **12个客户**：涵盖不同等级（Enterprise、Premium、Standard、Basic）
- **8个路线图条目**：不同阶段（Discovery到Deployment）
- **10个承诺项**：不同状态和窗口时间
- **9条更新记录**：不同负责人和内容
- **4个顺延事件**：不同原因和天数
- **8条沟通纪要**：不同类型（会议、邮件、电话）
- **5条评分规则**：覆盖所有评分维度

总计超过40条种子数据。

## API 使用示例

查看 `scripts/api-examples.sh` 获取完整的 API 调用示例。

```bash
chmod +x scripts/api-examples.sh
./scripts/api-examples.sh
```

## 开发指南

### 添加新的 API

1. 在 `src/models/` 中定义数据模型
2. 在 `src/schemas/` 中定义请求响应结构
3. 在 `src/repositories/` 中实现数据访问
4. 在 `src/services/` 中实现业务逻辑
5. 在 `src/handlers/` 中实现请求处理
6. 在 `src/routes/` 中注册路由

### 修改风险评分算法

风险评分算法位于 `src/services/risk_score_service.go` 的 `CalculateRisk` 方法中。

## 环境变量

| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| DB_HOST | localhost | 数据库主机 |
| DB_PORT | 5432 | 数据库端口 |
| DB_USER | commitment_user | 数据库用户 |
| DB_PASSWORD | commitment_pass | 数据库密码 |
| DB_NAME | commitment_risk | 数据库名称 |
| SERVER_PORT | 8080 | 服务器端口 |
| SERVER_HOST | 0.0.0.0 | 服务器主机 |
| LOG_LEVEL | info | 日志级别 |

## 许可证

MIT License

## 联系方式

如有问题或建议，请提交 Issue。
