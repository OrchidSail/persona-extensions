---
name: google-tasks
description: 查看和管理用户的 Google Tasks 清单与待办任务（查询、创建、修改、完成、删除）。
---

# Google Tasks

使用 `gtasks_*` 工具管理 Google Tasks（共 5 个工具：`gtasks_list` 只读查询，`gtasks_create`、`gtasks_update`、`gtasks_complete` 日常可逆写操作，`gtasks_delete` 永久不可逆删除）。
- `due` 仅精确到日期（`YYYY-MM-DD`，无具体时分）。
- 日常可逆写操作（`gtasks_create` 新建、`gtasks_update` 修改、`gtasks_complete` 标记完成/重开）经 `tools.list` / `tools.call` 直接执行，在用户对话指令下可直接操作，无需弹手机确认卡。
- 仅永久不可逆删除（`gtasks_delete`）保留在 `actions.list` / `actions.do` 与 `confirm_always`，执行前必须经过手机端原生确认，且 `tools.call` 显式拒绝 `gtasks_delete`。
- 收到后台主动提醒事件时仍只温和提醒并征询用户意愿，绝不私自自动修改任务。
- 扩展已接入原生 `routine_facts`（早报/晚间回顾自动注入今日到期与逾期任务摘要）及零 token 后台主动提醒（可在扩展设置调整 `proactive_reminders`、`poll_interval_minutes` 与 `quiet_hours`）。
- 如尚未连接账号，引导用户在扩展详情原生登录卡或「Google 任务」页面按 Google Auth Platform Personal 模式粘贴 `client_secret_*.json` 并完成授权（支持桌面端本机回环 OAuth 自动完成授权，远程/旧客户端自动降级为回调粘贴；新建项目默认不会自动启用 Google Tasks API，按引导启用直链开启即可，已获令牌不会丢失）。
