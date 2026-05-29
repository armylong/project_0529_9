# 渠道归属争议处理工作台

一个全栈应用，用于处理渠道归属争议案件，支持报备记录管理、互动证据追踪、规则版本管理、评分解释和裁定记录等功能。

## 技术栈

### 前端
- React 18
- TypeScript
- Vite
- Mantine UI

### 后端
- Go 1.21+
- Gin Web Framework
- PostgreSQL 15
- GORM

## 项目结构

```
.
├── frontend/           # 前端项目
│   ├── src/           # 业务代码
│   ├── tests/         # 测试文件
│   └── ...
├── backend/           # 后端项目
│   ├── src/           # 业务代码
│   ├── tests/         # 测试文件
│   └── ...
├── docker-compose.yml # Docker 编排文件
├── README.md
├── LICENSE
└── NOTICE
```

## 快速开始

### 环境要求

- Node.js 18+
- Go 1.21+
- Docker & Docker Compose
- PostgreSQL 15+ (或使用 Docker)

### 数据库启动

使用 Docker Compose 启动 PostgreSQL：

```bash
docker-compose up -d
```

数据库配置：
- 主机：localhost
- 端口：5432
- 数据库：channel_dispute
- 用户：postgres
- 密码：postgres

### 后端安装与启动

```bash
# 进入后端目录
cd backend

# 安装依赖
go mod download

# 数据库初始化（运行迁移和种子数据）
go run src/cmd/seed/main.go

# 启动开发服务器
go run src/cmd/server/main.go

# 运行测试
go test ./tests/... -v
```

后端服务默认运行在 http://localhost:8080

### 前端安装与启动

```bash
# 进入前端目录
cd frontend

# 安装依赖
npm install

# 启动开发服务器
npm run dev

# 运行测试
npm run test

# 构建生产版本
npm run build
```

前端服务默认运行在 http://localhost:5173

## 业务对象

### 争议案件 (Dispute Case)
- caseNo: 案件编号
- leadAlias: 线索别名
- region: 区域
- productLine: 产品线
- openedBy: 开案人
- currentStage: 当前阶段

### 报备记录 (Registration)
- regNo: 报备编号
- partnerName: 合作伙伴名称
- registeredAt: 报备时间
- protectionExpiresAt: 保护期截止时间
- contactHashMatched: 联系人哈希匹配

### 互动记录 (Interaction)
- interactionNo: 互动编号
- actorName: 参与者名称
- actorOrgType: 参与者组织类型
- occurredAt: 发生时间
- channel: 渠道
- evidenceGrade: 证据等级

### 规则版本 (Rule Version)
- ruleVersionNo: 规则版本号
- region: 区域
- effectiveFrom: 生效日期
- partnerProtectionDays: 合作伙伴保护天数
- directOverrideDays: 直接覆盖天数

### 评分解释 (Score Explanation)
- scoreExplainNo: 评分解释编号
- caseNo: 案件编号
- registrationScore: 报备评分
- interactionScore: 互动评分
- territoryScore: 区域评分
- penaltyReason: 扣分原因

### 裁定记录 (Ruling)
- rulingNo: 裁定编号
- caseNo: 案件编号
- ownerType: 归属方类型
- ownerName: 归属方名称
- reasonNarrative: 原因叙述
- frozenScoreExplainNo: 冻结评分解释编号

## 核心功能

### 前端功能
1. **案件队列** - 查看和处理待处理案件列表
2. **报备/互动证据轴** - 时间线展示报备和互动记录
3. **规则版本选择** - 切换不同规则版本查看影响
4. **评分解释** - 展示评分计算过程和依据
5. **裁定草稿** - 创建和编辑裁定记录
6. **补证任务** - 管理需要补充证据的任务
7. **统计看板** - 数据可视化展示

### 后端 API
1. **CRUD 操作** - 所有业务对象的基础增删改查
2. **评分计算** - 根据规则版本计算评分
3. **规则版本影响预览** - 预览切换规则版本的影响
4. **裁定冻结** - 裁定确认时冻结证据和评分快照
5. **Seed 数据** - 初始化测试数据

## 联动机制

### 规则版本切换
- 影响评分解释的计算结果
- 影响补证任务的生成
- 影响统计看板的数据展示

### 裁定确认
- 冻结所有相关证据
- 冻结评分快照
- 生成不可变的裁定记录

## API 文档

启动后端服务后，访问 http://localhost:8080/swagger/index.html 查看完整的 API 文档。

## 测试覆盖

项目包含完整的测试覆盖，特别是：
- 规则切换测试
- 裁定冻结测试
- 评分计算测试
- API 集成测试

## 许可证

本项目采用 MIT 许可证，详见 [LICENSE](LICENSE) 文件。
