# 运行日志

## 原则

- 运行日志只写 stdout，不写 MySQL
- 审计/操作日志才写 `t_db_audit_log`
- 运行日志由 Loki / ELK / 腾讯云 CLS 采集

## 结构化字段

`instance-service` 使用 `log/slog` JSON handler，访问日志示例：

```json
{
  "time": "2026-12-13T11:00:00+08:00",
  "level": "INFO",
  "msg": "http_request",
  "service": "instance-service",
  "method": "POST",
  "path": "/tenant/api/v1/instance/list",
  "status": 200,
  "duration_ms": 12,
  "request_id": "...",
  "trace_id": "...",
  "actor": "admin",
  "project_id": 2,
  "ip": "127.0.0.1"
}
```

- 不记录请求体、query、密码、AK/SK
- `X-Request-Id` 透传，没有则生成 UUID
- `LOG_LEVEL=debug|info|warn|error` 控制级别

## 启动位置

`cmd/instance-service/main.go` 调用 `pkg/logging.Init("instance-service")`。
