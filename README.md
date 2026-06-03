# 连锁超市生鲜称重条码异常运营看板

## 业务背景

连锁超市生鲜部门每天围绕称重条码、生鲜SKU、电子秤模板、价格档期、异常小票处理复核称重条码、比对价格档期、追踪损耗原因、生成门店整改，经常遇到条码价签不一致、秤模板过期、小票重量异常等问题。本项目将分散的记录、证据、规则、异常和结果沉淀到一个可操作的业务工具中，而非普通后台管理系统。

**目标用户**：生鲜主管、门店店长、价格维护员

## 安装命令

### 前置条件

- Go 1.21+
- Node.js 18+

### 1. 启动 PostgreSQL

```bash
```

默认连接: `postgres://postgres:postgres@localhost:5432/fresh_weightrack`

### 2. 后端安装

```bash
cd backend
go mod tidy
```

### 3. 前端安装

```bash
cd frontend
npm install
```

## 初始化 Seed

启动后端后，调用 seed 初始化接口：

```bash
curl -X POST http://localhost:3000/api/v1/seed/init
```

该接口将创建 50+ 条贴近业务的 seed 数据，覆盖正常、异常、历史、待处理、已关闭、导入失败、证据缺失等状态。

## 启动方式

### 后端

```bash
cd backend
go run main.go
```

后端默认监听 `http://localhost:3000`

### 前端

```bash
cd frontend
npm run dev
```

前端默认监听 `http://localhost:5173`，自动代理 API 请求到后端。

## 测试方式

### 后端测试

```bash
cd backend
go test ./tests/...
```

### 前端测试

```bash
cd frontend
npm run test
```

## 主要页面

| 页面 | 路由 | 功能说明 |
|------|------|----------|
| 称重条码总览 | overview | 总览指标卡片、高级筛选、批量操作、详情抽屉 |
| 复核工作区 | review | 待复核队列、复核操作、DiffViewer、审计日志 |
| SKU与秤模板 | sku-template | 生鲜SKU列表、电子秤模板列表、过期标识 |
| 价格档期复核 | price-period | 严重度/类型图表、价格档期列表 |
| 异常分诊队列 | anomaly-triage | 看板式分诊、状态分组、批量选择 |
| 异常指标分析 | anomaly-metrics | 容量热力格、指标卡片、图表钻取 |
| 损耗原因追踪 | loss-tracking | 损耗偏差分析、证据时间线 |
| 复秤归档 | rescale-archive | 复秤结果、规则配置、导入导出 |
| 整改规则计算 | rule-calculation | 风险分计算(可解释)、导入预检、规则配置 |

## 主要 API

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/v1/barcodes/list | 称重条码列表 |
| GET | /api/v1/barcodes/:id | 称重条码详情(含SKU/价格档期/复秤) |
| POST | /api/v1/barcodes/:id/transition | 状态流转 |
| POST | /api/v1/barcodes/batch-review | 批量复核 |
| GET | /api/v1/skus/list | 生鲜SKU列表 |
| GET | /api/v1/scale-templates/list | 电子秤模板列表 |
| GET | /api/v1/price-periods/list | 价格档期列表 |
| GET | /api/v1/exceptions | 异常记录列表 |
| GET | /api/v1/evidence | 异常小票证据列表 |
| GET | /api/v1/rules | 规则配置列表 |
| GET | /api/v1/loss-records/list | 损耗记录列表 |
| GET | /api/v1/rescale-results/list | 复秤结果列表 |
| POST | /api/v1/imports/preview | 批量导入预检 |
| POST | /api/v1/imports/commit | 批量导入提交 |
| GET | /api/v1/metrics/summary | 指标汇总 |
| GET | /api/v1/audit-logs | 审计日志查询 |
| POST | /api/v1/calculate/risk-score | 风险分计算 |
| POST | /api/v1/seed/init | Seed数据初始化 |

## 领域规则说明

### 规则1：条码价签不一致证据完整性
当条码价签不一致出现时，必须同时检查称重条码、生鲜SKU和电子秤模板，缺少任一证据时只能进入待复核状态，不能直接关闭。

### 规则2：异常小票率加权计算
异常小票率由复秤差异、损耗金额、异常严重度和最近30天历史记录加权计算，权重需要可配置并保留版本快照。

### 规则3：状态机限制
比对价格档期完成后才能触发追踪损耗原因，状态机必须限制非法跳转，并记录操作日志和前后状态。

### 规则4：风险组合并
如果同一称重条码在一个统计窗口内重复命中秤模板过期，系统要合并为一个风险组，并按影响范围提升优先级。

### 规则5：批量导入校验
批量导入数据需要校验称重条码、电子秤模板和复秤差异的一致性，失败行进入导入预检表，不允许静默丢弃。

### 领域计算
根据异常小票率、复秤差异、损耗金额、异常严重度、历史频次、处理时限和证据完整度计算优先级/风险分/结算建议，并在页面或API响应中解释每一项得分来源。

默认权重配置：
- 异常小票率: 20%
- 复秤差异: 15%
- 损耗金额: 20%
- 异常严重度: 15%
- 历史频次: 10%
- 处理时限: 10%
- 证据完整度: 10%
