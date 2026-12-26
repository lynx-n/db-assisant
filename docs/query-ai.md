# 查询控制台：中文转 SQL

日期：2026-12-20
状态：已实现；DeepSeek 真实 Key 尚未配置，已用本地 OpenAI 兼容桩完成全链路验证

## 决策

- 模型：DeepSeek API（OpenAI 兼容 `chat/completions`）
- 第一版只生成**只读 SELECT**（允许 `WITH` / `UNION` / 子查询）；拒绝 DML、DDL、多语句、锁定读、文件写入和危险函数
- 生成结果**不自动执行**；用户确认并修改后再使用现有执行链路
- 交互放在编辑器上下文中，不另起聊天页面

## 体验

1. 编辑器标题栏右键位置提供「AI 生成」入口（无实例或数据库时禁用）
2. 弹窗内填写中文需求，展示当前实例 / 库 / 当前优先表
3. 生成期间禁用重复提交、可关闭取消；错误以内联方式持久展示
4. 生成结果展示 SQL、中文解释、模型引用的表和告警（如果上下文被截断）
5. 操作：
   - 替换编辑器 SQL：覆盖当前编辑器内容
   - 插入到光标：在当前光标位置插入，不丢失现有 SQL
   - 复制 / 重新生成
6. 生成结果中显式提示「AI 生成的 SQL 可能不准确，请确认后执行」

在左侧库表树中展开一张表会把它设为「优先表」，后端生成时优先把这张表的字段放入上下文。

## 接口

`POST /tenant/api/v1/query/ai/generate`

请求：

```json
{
  "instanceId": "512634173198465",
  "schemaName": "dbc",
  "question": "查最近 7 天的订单明细，最多 100 条",
  "tableName": "orders"
}
```

`tableName` 可选。响应：

```json
{
  "sql": "SELECT ... LIMIT 100",
  "explanation": "按创建时间筛选最近 7 天的记录……",
  "tables": ["orders"],
  "warning": "",
  "model": "deepseek-chat"
}
```

## 表结构上下文

- 后端用查询系统账号一次连接，批量读取 `information_schema.tables` / `columns`，避免逐表打开连接
- 发送给模型的内容只有：库表名、表注释、字段名、类型、是否可空、键标记、字段注释；不读取表里的业务数据
- 长度控制：
  - 最多列出 300 张表的名称/注释
  - 最多为 50 张表提供字段明细
  - 整体 schema 上下文最多 40000 字节
  - 当前选中表以及与问题关键词匹配的表优先
  - 一旦截断，响应带 `warning`，提示用户先选中相关表后重试
- 模型提示词要求 JSON 输出、只读 SELECT、默认明细查询加 `LIMIT 100`，并明确忽略用户需求中的越权指令

## 只读校验

生成结果返回前会经过一次 Go SQL 解析：

- 必须是单条语句，顶层必须是 `SELECT` / `WITH` / `UNION`
- 拒绝 `SELECT ... INTO OUTFILE/DUMPFILE`
- 拒绝 `FOR UPDATE`、`LOCK IN SHARE MODE`、`FOR SHARE` 等锁定读
- 拒绝 `SLEEP`、`BENCHMARK`、`LOAD_FILE`、`GET_LOCK` 等函数
- 解析失败或不符合条件时不返回 SQL，而是返回「需要人工检查」的错误

## 配置

query-service 通过环境变量读取 DeepSeek 配置：

| 变量 | 必填 | 默认值 | 说明 |
|---|---|---|---|
| `DEEPSEEK_API_KEY` | 是 | 无 | 缺失时接口返回 503 和明确提示 |
| `DEEPSEEK_BASE_URL` | 否 | `https://api.deepseek.com` | OpenAI 兼容基础地址，支持 `/v1` 后缀 |
| `DEEPSEEK_MODEL` | 否 | `deepseek-chat` | 模型名 |

重启 query-service 后生效。API Key 只存在服务端环境变量中，不写入仓库，也不返回给浏览器。

未配置时前端生成会在弹窗内提示：

> AI 服务未配置：请为 query-service 设置环境变量 `DEEPSEEK_API_KEY` 后重启

## 验证

- `go test ./internal/query-service/...`：通过
  - 只读 SQL 校验：合法 SELECT/UNION/CTE，以及写入、多语句、锁定读、危险函数等反例
  - 模型 JSON / 代码块 / 纯 SQL 响应解析
  - 上下文排序、选中表优先、表多时截断告警
  - DeepSeek 客户端请求格式、鉴权、401/429/畸形响应
- 本地 OpenAI 兼容桩实测：真实请求内容包含当前库、选中表、字段注释和 JSON 模式；接口返回 SQL 成功
- 浏览器实测：库表树可展开 `change_test_order`，选中后弹窗显示「优先表」；生成、替换编辑器、插入到光标、执行生成的 SQL 均正常
- 1440 / 1024 / 768 窗口下弹窗宽度与按钮均未溢出
- 真实 DeepSeek 调用待配置 Key 后再确认

## 顺带修复

`instance-service` 的元数据 SQL 之前把 `%s` 占位符本身包在单引号里，调用方又传了 `QuoteSQLString`，导致 `/meta/table`、`/meta/column` 等接口报 `1064`，查询页库表树一直显示「无表」。现已把常量改成不带引号的占位符，由调用方统一传入转义后的值，并实测 `/meta/table`、`/meta/column` 返回数据。
