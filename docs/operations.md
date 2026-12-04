# AI-AM 运维手册

## 构建与安装

要求 Go 1.27+、Node.js 22+。构建产物为 `bin/aiam`，前端已嵌入，运行时不需要 Node.js。

```bash
make build
sudo install -d -o aiam -g aiam /var/lib/aiam /opt/aiam/bin
sudo install -o aiam -g aiam bin/aiam /opt/aiam/bin/aiam
sudo cp .env.example /etc/aiam.env
sudoedit /etc/aiam.env
```

生产环境必须使用 HTTPS，并保持 `AIAM_SECURE_COOKIE=true`。本地 HTTP 调试才设为 `false`。

## systemd

参考 [deploy/aiam.service](../deploy/aiam.service)：

```bash
sudo cp deploy/aiam.service /etc/systemd/system/aiam.service
sudo systemctl daemon-reload
sudo systemctl enable --now aiam
sudo journalctl -u aiam -f
```

## 反向代理

建议 Nginx 监听 443，转发到 `127.0.0.1:8080`：

```nginx
location / {
    proxy_pass http://127.0.0.1:8080;
    proxy_set_header Host $host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
    client_max_body_size 10m;
}
```

## 备份

```bash
sudo -u aiam /opt/aiam/bin/aiam backup \
  --out /var/backups/aiam/aiam-$(date +%Y%m%d-%H%M%S).db
sudo -u aiam /opt/aiam/bin/aiam verify-audit
```

SQLite 备份包含本地登录密码哈希，必须限制权限并加密存储。建议每日备份并保留 30 天。

## 恢复

先停止服务。恢复命令会先校验备份文件和审计哈希链，再替换数据库；使用 `--force` 时旧数据库会保留为 `*.before-restore-*`。

```bash
sudo systemctl stop aiam
sudo -u aiam /opt/aiam/bin/aiam restore \
  --file /var/backups/aiam/aiam-YYYYMMDD-HHMMSS.db --force
sudo systemctl start aiam
sudo -u aiam /opt/aiam/bin/aiam verify-audit
```

## 投影重建与审计校验

投影是可丢弃的读模型。怀疑投影异常时，可在服务停止后执行：

```bash
sudo systemctl stop aiam
sudo -u aiam /opt/aiam/bin/aiam rebuild-projections
sudo -u aiam /opt/aiam/bin/aiam verify-audit
sudo systemctl start aiam
```

`verify-audit` 会检查事件序号、前序哈希和事件哈希；哈希链断裂或事件被改写会返回非零退出码。

## 定时巡检

服务启动后每 15 分钟执行一次：

- 续费日前 30/14/7/3 天提醒，逾期每天提醒。
- 无有效使用人或 60 天未确认使用的账号标记闲置。
- 同员工/同套餐重叠账号标记重复购买候选。
- 离职员工仍有分配、登录或未完成改密任务时标记离职风险。

也可在管理后台手动触发，或调用 `POST /api/v1/admin/rules/run`。

## 安全 checklist

- 使用 HTTPS，Cookie 保持 Secure。
- 限制 `/var/lib/aiam`、备份文件和 `/etc/aiam.env` 的权限。
- 不在日志、CSV、JSON 或事件中填写 AI 账号密码、验证码、API Key。
- 定期检查管理员账号，禁用离职员本地登录账号。
- 定期执行 `verify-audit` 和恢复演练。
- 升级前先备份；升级后执行 `migrate`、`verify-audit`。

## 常见问题

- **本地登录后立刻跳回登录页**：本地 HTTP 调试需设置 `AIAM_SECURE_COOKIE=false`；生产必须使用 HTTPS。
- **SQLite busy/locked**：确认没有多个进程同时写同一数据库；本版本设计为单进程。
- **投影与事件不一致**：停止服务后执行 `rebuild-projections`，再执行 `verify-audit`。
- **CSV 导入部分失败**：查看返回的失败行号；修正后使用新的 `Idempotency-Key` 重新导入。
- **前端构建包体较大**：当前 Ant Design 全量导入导致单 bundle 约 1.5 MB，不影响功能；后续可按路由懒加载优化。
