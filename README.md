# 华隆保护站执法案件与合规管理平台 (hualong-pecms)

保护区执法案件与合规管理后端，供执法队员、站长法制审核员、林草局执法专员与案件当事人四类角色协同使用。

## 用途

围绕违法线索、现场勘验笔录、证据材料、处罚决定书与责令整改通知书五类实体运转，实现从线索发现到案件结案的完整生命周期管理：

- 执法队员巡护发现盗猎、盗伐、违规进入核心区、越界放牧等线索后立案登记并开展现场勘验取证
- 法制审核员对证据链与适用条款复核后出具处罚决定或责令整改（处罚决定须两名法制审核员双签）
- 当事人签收文书、按期整改或缴纳罚款后由执法队员回访核验结案
- 涉刑案件由站长移送公安机关并同步上报林草局

核心业务规则：

1. 违法线索须在 24 小时内完成立案
2. 处罚决定须经两名法制审核员双签复核
3. 证据影像须与现场笔录一一对应并由当事人当场签字
4. 整改须在文书载明期限内完成并经回访核验
5. 涉刑案件须在三日内移送并留存案卷台账

并发去重：两名执法队员同时登记同一违法线索时，系统按位置与时间聚类去重，先提交者锁定案卷编号、后提交者转为协办并留痕。

离线恢复：现场无网络时取证材料在终端本地暂存，恢复后按原始时间戳自动补传并重试。

## 项目结构

```
cmd/server/main.go            — HTTP 服务入口
internal/domain/              — 领域模型、状态机、业务规则 (6 文件)
internal/store/               — 并发安全内存持久化
internal/app/                 — 应用编排、案件生命周期
internal/worker/              — 后台任务：离线同步、截止检查
internal/transport/           — HTTP 接入层
```

5 个生产包，11 个生产 Go 文件，7 个测试文件，29 个测试函数。

## 启动方式

```bash
go run ./cmd/server
```

默认监听端口 `49480`，可通过 `PORT` 环境变量修改。后台任务间隔可通过 `WORKER_INTERVAL` 调整。

## 主要接口

| 方法 | 路径 | 说明 |
|------|------|------|
| GET  | /api/health | 健康检查 |
| POST | /api/clues | 登记违法线索（自动去重立案） |
| GET  | /api/cases | 列出案卷 |
| GET  | /api/cases/{id} | 获取案卷详情（含线索/笔录/证据/文书） |
| POST | /api/cases/{id}/investigate | 开始现场勘验 |
| POST | /api/cases/{id}/inspections | 创建勘验笔录 |
| POST | /api/cases/{id}/evidence | 上传证据材料（支持离线暂存） |
| POST | /api/cases/{id}/review | 提交法制审核 |
| POST | /api/cases/{id}/documents | 创建处罚决定/责令整改文书 |
| POST | /api/documents/{id}/sign | 法制审核员签字（双签） |
| POST | /api/documents/{id}/issue | 下发文书 |
| POST | /api/documents/{id}/serve | 送达当事人 |
| POST | /api/documents/{id}/party-sign | 当事人签收 |
| POST | /api/cases/{id}/comply | 记录整改/缴纳 |
| POST | /api/cases/{id}/verify | 回访核验结案 |
| POST | /api/cases/{id}/flag-criminal | 标记涉刑 |
| POST | /api/cases/{id}/transfer | 移送公安机关并上报林草局 |

## 测试方法

```bash
go test -timeout=120s -count=1 ./...
```

## Docker

```bash
docker build -t hualong-pecms .
docker run -p 49480:49480 hualong-pecms
```

多架构构建（amd64 / arm64）：

```bash
docker buildx build --platform linux/amd64,linux/arm64 -t hualong-pecms .
```

## 技术栈

- Go 1.26，仅使用标准库
- HTTP 路由使用 Go 1.22+ `http.ServeMux` 方法模式匹配
- 内存持久化，`sync.RWMutex` 保护并发访问
- 后台 worker 基于 `context.Context` 上下文取消
