---
name: desktop-wake-and-input
description: Linux 桌面副作用实战：GNOME/mutter 接管熄屏导致 xset DPMS 静默无效、用 XTest 注入真实输入唤醒显示器、Wayland/Xwayland 探测与 *_COMMAND 逃生口、失败审计（wake_failed）与“立即测试”入口、副作用外生验证纪律。适用于锁屏/熄屏后自动点亮、模拟用户活动等桌面自动化。
whenToUse: 实现或排查“自动点亮屏幕 / 锁屏后恢复显示 / 模拟用户活动”类功能，或遇到“命令返回成功但屏幕、设备、外部系统毫无变化”的副作用问题时。
---

# 桌面唤醒与输入注入

提炼自 face-recognition-server 屏幕守护「授信人出现时自动点亮屏幕」实战：首版用 `xset dpms force on`，审计记录“已点亮屏幕”，实际屏幕始终没亮。根因不是代码没执行，而是**命令成功了但副作用没发生**。

## 1. 完成宣称必须有外生验证（本次最大教训）

- 命令退出码为 0 只代表“请求被接受”，不代表“效果发生”。对桌面、硬件、外部系统这类副作用，宣称完成前必须构造可观测证据：
  - 直接状态：`xset q` 里的 `Monitor is On/Off`、`loginctl show-session $ID -p LockedHint -p IdleHint`、`gdbus call … org.gnome.ScreenSaver.GetActive`；
  - 行为验证：注入一次输入后观察空闲状态变化，或让真人确认屏幕是否亮起；
  - 分离验证：单测/e2e 用 marker 命令只能证明“调用链执行”，必须另用真实会话证明“效果发生”——两者不能互相替代。
- 无法观测时，在审计/日志里标注“不可验证”；**不要记录成已生效**，否则排障会被假成功误导。

## 2. 先弄清谁拥有副作用（GNOME/X11）

- GNOME/mutter 接管了熄屏：`xset dpms force off` 返回 0，但 `xset q` 的 `Monitor` 状态不变（本机实测始终 `Monitor is On`），所以 `xset dpms force on` 也点不亮。**DPMS 不由 X 客户端控制时，xset 一路静默成功。**
- 可靠做法是模拟真实用户输入（X11）：
  - 纯 Go 依赖 `github.com/BurntSushi/xgb` + `xtest`：`xtest.Init(conn)` 后 `FakeInputChecked(KeyPress/KeyRelease, 键码)`，再 `conn.Sync()`；
  - **按键选择按锁定状态区分**：确认已锁屏 → 注入 `Return`（键码 36），锁屏直接弹出密码/解锁输入框；状态未知或未锁定 → 注入 `Shift_L`（键码 50），它不会输入字符、不会激活/提交前台应用里的任何东西；
  - 探针结果有缓存/可能在唤醒瞬间失效，所以发 `Return` 前必须**重新确认一次锁定状态**（缓存探测 → 秒级过期 → 用户可能已解锁，回车落到前台应用会误触）；
  - 不要为“直达密码框”而连按两次回车：若第一下只唤醒、第二下才露出输入框，第二次回车会以空密码提交，可能触发 PAM 失败计数；单次回车 + 用户再按一次更安全；
  - 没有 `xdotool` 也能做，不要因此卡住：xgb 是纯 Go，`CGO_ENABLED=0` 也能编译。
- `xset dpms force on` / `xset s reset` 只作纯 DPMS 环境的兜底，不能单独依赖。
- `xdg-screensaver reset` 不可靠：GNOME 4x 上它调用 `org.gnome.ScreenSaver.SimulateUserActivity`，该方法已不存在（`gdbus` 报 `UnknownMethod`），脚本却可能仍返回 0。

## 3. 不要用解锁 API 冒充唤醒

- `org.gnome.ScreenSaver.SetActive(false)`、`loginctl unlock-session` 可能绕过认证或改变锁定状态，不能作为“点亮”的实现。
- 唤醒的契约是：**产生用户活动 + 保持锁定**。UI 文案必须写清“只点亮，不解除锁定，仍需密码/系统生物识别”。

## 4. Wayland / Xwayland 必须显式降级

- `XDG_SESSION_TYPE=wayland` 或 `WAYLAND_DISPLAY` 非空 → 无法注入 compositor 输入。
- **Xwayland 会话同样有 `DISPLAY`**，但 XTest 事件不会进入 compositor 的 idle 管线；只判断 `DISPLAY` 非空会把功能误报为可用。
- 做法：检测到 Wayland 直接禁用并提示，或用 `*_COMMAND` 环境变量逃生口（与锁屏命令同一模式；CI/e2e 用 marker 命令替代真实桌面）。

## 5. 失败要留痕，成功要限流

- 审计区分 `wake` / `wake_failed`（保留 reason），失败按冷却限流，避免修复前每次分析都写一条“成功/失败”刷屏。
- 页面加「立即测试点亮」按钮 + 对应 API（如 `POST /api/v1/guard/wake`），**不锁屏**即可验证机制，并把手动测试也写进审计（reason=`manual_test`）。
- 状态接口暴露机制名称（如 `waker: X11 输入模拟（XTest）`）与最近成功时间，排障时一眼能区分“机制没选对”和“指令没执行”。

## 6. 排查速查表

| 现象 | 先查什么 | 结论 / 动作 |
|---|---|---|
| 审计显示成功但屏幕没亮 | `xset q` 前后 `Monitor` 状态；会话是否 X11 | compositor 接管熄屏 → 改用 XTest 输入模拟 |
| `xset dpms force off/on` 都没效果 | 对比 `xset q` 状态是否变化 | 说明 DPMS 不由 X 控制，别再用 xset 作为主路径 |
| Wayland 下 `DISPLAY` 有值但注入无效 | `XDG_SESSION_TYPE`、`WAYLAND_DISPLAY` | 显式不支持 / 要求配置 `*_COMMAND` |
| `xdg-screensaver reset` 返回 0 但无效 | `gdbus introspect` 查接口方法是否存在 | GNOME 4x 已移除 SimulateUserActivity |
| 锁屏被意外解除 | 是否调用了 `SetActive(false)` / `unlock-session` | 立即移除，改用输入模拟 |
| 屏幕亮一下又黑 | 空闲计时是否被重置 | 注入真实输入，而不是只改 DPMS |

## 7. 实现清单（新功能落地顺序）

1. **探测**：会话类型（X11/Wayland）、XTEST 扩展是否可用、`DISPLAY` 是否可连接；失败即返回“当前平台不支持”，不要静默。
2. **接口化**：定义 `Describe()/Wake(ctx)` 的 Waker，与现有 Locker 并列；保留 `*_COMMAND` 环境变量覆盖（测试/特殊桌面）。
3. **决策**：只在“已锁屏/熄屏”状态触发；授信对象需持续出现达到延迟才动作；每个锁定周期最多一次；加冷却；唤醒前重新确认锁定状态，确认后才允许注入回车。
4. **失败审计**：`wake_failed` + 冷却重试；成功才写 `wake`。
5. **验证入口**：手动测试按钮 + API，不锁屏即可验证；状态暴露机制名。
6. **验证矩阵**：命令退出码、真实会话效果、Wayland 降级、CI（无显示环境跳过真实注入测试）。新增桌面依赖时同时跑 `GOOS=windows/darwin CGO_ENABLED=0 go build ./...` 确认交叉编译不破。

## 8. 与既有技能的衔接

- 完成宣称的通用纪律见 `ai-code-review-gate`；本技能补充“外部副作用”这一类的可观测验证方法。
- 新增平台/命令的行为差异按 `arch-dev-workflow` 的验证策略沉淀，不要只写“在本地是好的”。
