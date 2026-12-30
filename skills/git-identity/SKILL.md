---
name: git-identity
description: 提交代码必须使用 Rick 本人的 Git 身份（user.name=Rick, email=linuxsuren@users.noreply.github.com）与本地 Git/gh 凭证；禁止使用 agent/占位身份，禁止使用 ChatGPT GitHub 连接器之类的外部集成账号执行 commit/push/PR/comment。
whenToUse: 任何需要 git commit / git push / gh pr / PR comment 等 GitHub 操作的场合——一律先确认提交身份与凭证来源为本地。
---

# Git 提交身份规范

所有 `git commit` 必须使用我本人的身份，不得使用任何 agent/占位身份（如 `agent@dsh`、`integrator@dsh`、`Copilot` 等）：

- `user.name` = `Rick`
- `user.email` = `linuxsuren@users.noreply.github.com`

## 执行要求

1. **提交前检查**：`git config user.name && git config user.email`，若不是上述身份则先修正（优先改仓库局部配置，不污染全局）：
   ```bash
   git config user.name "Rick"
   git config user.email "linuxsuren@users.noreply.github.com"
   ```
2. **内联身份提交**（双保险，即使局部配置被改掉也生效）：
   ```bash
   git -c user.name="Rick" -c user.email="linuxsuren@users.noreply.github.com" commit -m "..."
   ```
3. **禁止**在 commit 命令里出现任何 `user.email=agent/...`、`user.name=integrator` 之类的占位身份。
4. 提交信息语言与格式遵循项目惯例（本仓库：中文 + Conventional Commits）。
5. 若发现历史提交混入了占位身份，提醒我是否需要 `git rebase` 重写作者并强推（此操作有风险，必须先征得我同意）。

## 本地 Git 凭证（禁用外部连接器账号）

GitHub 操作一律**使用本机已登录的本地凭证**，不要使用外部连接器/平台集成的账号：

- **本地凭证来源**：`git` 走 `~/.gitconfig` 的 credential helper（本机为 `gh auth git-credential`）；`gh` 走本机 `gh auth` 登录态。执行前用 `gh auth status` 核验 active account 是 `LinuxSuRen`。
- **禁止使用外部连接器账号**：不得通过 ChatGPT GitHub 连接器、平台内置的 GitHub 集成、MCP GitHub server 等外部工具/账号执行 `git commit/push`、`gh pr create`、PR/issue comment、review、merge 等写操作——即使宿主环境同时暴露了连接器工具，也一律选用本机的 `git` / `gh`。
- **不覆盖本地凭证**：不要临时 `export GH_TOKEN` / `GITHUB_TOKEN` 指向其他账号；不要 `gh auth switch` 到非 `LinuxSuRen` 账号。发现活跃账号或环境变量不是本地 `LinuxSuRen` 时，停下来告知研发，不擅自切换。
- 提交完成后的作者身份仍需符合上文要求（`Rick <linuxsuren@users.noreply.github.com>`），凭证账号与提交身份两者都要核验。
