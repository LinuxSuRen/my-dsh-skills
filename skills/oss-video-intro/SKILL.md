---
name: oss-video-intro
description: 开源软件/产品演示视频制作方法论：开工前先询问发布平台（微信视频号/抖音/B站/YouTube 等）及画幅、时长、文案规格，再以真实界面截图 + HTML/CSS 确定性时间轴动画 + 神经网络中文配音（Edge TTS 晓伊/晓晓）+ 烧录字幕，经无头 Chrome 逐帧渲染与 ffmpeg 合成 1080p MP4；覆盖脚本结构、UI 自动化采集与坐标高亮、配音时间轴与响度归一、各平台短标题/视频描述/话题标签/封面配套、验收排错，以及「配音太机械 → 换声重排时间轴」的迭代方法。提炼自 open-pdf 双面打印演示视频实战。
whenToUse: 需要给开源项目或软件产品制作功能演示/介绍视频（尤其包含真实 Web UI 操作、中文配音与字幕），或需要把脚本+截图升级为可发布的 1080p MP4 时使用；也适用于按发布平台（微信视频号/抖音/小红书/B站/YouTube 等）准备短标题、视频描述、话题标签、封面等发布配套，或用户反馈配音机械/画面不同步时的返工。
---

# 开源软件演示视频制作

目标：约 2–2.5 分钟的 1080p MP4，含中文配音、烧录字幕、真实界面操作演示与关键步骤标注。全流程仅用本机工具（Chrome 无头 + puppeteer-core + 神经 TTS + ffmpeg），不依赖剪映/付费工具。

## 产出与设计原则

- 视频交付：`docs/video/<name>.mp4`、`script.md`、`cover.jpg`（封面取标题帧）。帧序列、截图源、构建脚本放临时目录，**不要提交仓库**（帧可达数百 MB）。
- **发布配套也要交付**：按发布平台提供短标题、视频描述（正文）、话题标签、封面文案、置顶评论/链接位置等可直接粘贴的文案；视频号等平台正文链接不可点，要放在置顶评论或扩展链接。
- 用**真实运行的界面截图** + 动效标注，而不是纯 PPT；演示中的按钮点击、翻纸提示要与产品实际 UI 一致。
- 演示会触发副作用的操作（提交打印、发送、付费等）在采集阶段用请求拦截返回成功响应，不真的执行；交付说明要标注「演示动作已拦截」。
- 只讲已合并/已发布的能力；若演示了尚未合并 PR 的功能或界面，发布前必须提醒或删掉对应口播与画面。
- 视觉定调：浅色内容页 + 深色品牌标题/结尾；品牌蓝 `#3b6ef6`→紫 `#7c4dff`；字幕常驻底部深色胶囊；底边细进度条。

## 制作流程（0–6 步）

### 0. 开工前必问：发布平台与规格

**动工前先问作者：这个视频主要发到哪个/哪些平台？** 不同平台对画幅、时长、标题/描述、话题标签、封面、链接位置的要求不同；平台定错，横屏做完再返工竖屏，代价最高。

- 必问项：
  1. 发布平台（可多选）：微信视频号 / 抖音 / 快手 / 小红书 / B站 / YouTube（含 Shorts）/ GitHub Release·README / 内部演示等；
  2. 画幅：横屏 16:9（讲解/桌面演示）还是竖屏 9:16（信息流/短视频），是否需要多平台各出一版；
  3. 时长预期：30–60s 短视频，还是 2–3 分钟完整讲解；
  4. 是否需要平台配套交付：短标题、视频描述/正文、话题标签、封面与封面文案、置顶评论/链接。
- 常见平台差异（**仅为经验参考，发布前以平台现行规则为准**）：

  | 平台 | 画幅 / 时长倾向 | 发布配套 |
  | --- | --- | --- |
  | 微信视频号 | 竖屏 9:16 信息流体验更好，横屏 16:9 也可发布 | 短标题（尽量 ≤ 16 字）；描述（钩子 + 要点 + 话题标签）；封面；正文链接不可点 → 置顶评论或「扩展链接」 |
  | 抖音 / 快手 | 竖屏 9:16；30–60s 完播优先 | 标题/文案 + 话题标签 + 竖版封面 |
  | 小红书 | 竖屏 9:16；封面与标题钩子很关键 | 标题 + 正文 + 标签 |
  | B站 | 横屏 16:9；可接受 1–5 分钟 | 标题、简介、标签、16:9 封面 |
  | YouTube / Shorts | 16:9 长视频；Shorts ≤ 60s 且 9:16 | 标题、描述、标签、缩略图 |
  | GitHub Release / README | 16:9；可无配音也可带配音 | MP4、封面、脚本；README 嵌入或放 Release |

- 规格决定实现：**竖屏不是横屏裁切或加黑边**——竖屏要把舞台改成 1080×1920 并重排字号、卡片、截图取景；如果同时要横屏和竖屏两版，先按主发平台做一版，另一版单独重排（必要时重新采集竖屏素材、调整 UI 截图视口）。
- 未指定平台时的默认：先产出 16:9 的 1080p 主版（便于 B站/YouTube/GitHub/视频号横版），交付时再问平台并补齐对应短标题/描述/话题/封面文案；若主发平台明确是竖屏，就从一开始用 1080×1920 舞台。
- 文案单独立项：不同平台要分别给短标题与视频描述（参考真实模板见文末「平台文案示例」）。

### 1. 脚本与场景表

- 结构模板（11 场景约 2 分 15 秒）：**标题 → 痛点 → 解法 → 真实界面演示①–⑤ → 校准/细节 → 结尾**。
- 用 `scenes.json` 描述每个场景：`id`、`narration`（给 TTS 的文本）、`subtitle`（展示字幕）。
  - **TTS 文本与字幕可以不同**：缩写/产品名在 TTS 里写 `open PDF` 避免读成 "open dash pdf"，字幕仍写 `open-pdf`。
- 场景时长由配音决定：`dur = lead + audioDur + tail`（lead ≈ 0.85–1.3s，tail ≈ 0.75s；标题/结尾可略长）。不要先定死秒数再凑字。
- 字幕短句口语化，一句一行（≤ 约 45 个汉字，最多两行）；能用破折号/分号拆句就拆。
- 文案诚实：视频里承诺的功能必须在已发布版本里可用。

### 2. 真实 UI 采集（puppeteer-core + 本机 Chrome）

- 安装：`npm i puppeteer-core`；`executablePath` 指向本机 Chrome（macOS：`/Applications/Google Chrome.app/Contents/MacOS/Google Chrome`），不下载 Chromium。
- 截图规格：viewport `1600×900`，`deviceScaleFactor: 1.2` → 输出 1920×1080；舞台也用 1600×900 CSS 坐标，与截图 1:1 映射不缩放。
- 启动参数：`--no-sandbox --hide-scrollbars --font-render-hinting=none --disable-lcd-text --allow-file-access-from-files`（最后一项供 file:// 舞台加载本地图片/脚本）。
- 拦截副作用：`page.setRequestInterception(true)`，对 `POST .../submit` 等返回成功 JSON（如 `202 {"status":"queued"}`），其余 `continue()`。
- 每一步同时截屏并采集元素矩形：`getBoundingClientRect()` → `meta.json`；后续高亮框/点击落点直接复用，不手量坐标。
- 交互要点：
  - `page.waitForFunction` 等业务条件（下拉有选项、某区域出现、iframe 加载）；`networkidle0` 之外给异步预览留 2–3 秒。
  - 文件上传走隐藏 `input[type=file]` 的 `uploadFile()`。
  - **同 URL/hash 的 `goto` 可能不会重载 SPA 状态**：多次采集之间先 `goto('about:blank')` 再 `goto(appUrl)`。
- 需要「好看的文件」时，用 Chrome `--headless=new --no-pdf-header-footer --print-to-pdf` 把排版好的 HTML 打成 A4 PDF（每页大号页码、色块封面等），放进应用预览里截屏，比空白/测试页有说服力。

### 3. 配音与时间轴（关键：别用机械音）

- macOS `say -v Tingting` 偏机械。要求「更自然/甜美女生」时直接用 **Edge 神经语音**（免费、免 key）：
  ```bash
  python3 -m pip install -U edge-tts   # 旧版会 403 Invalid response status；升级到 7.4+，失败重试 3 次
  python3 -m edge_tts --voice zh-CN-XiaoyiNeural --rate=-4% --pitch=+2Hz \
    --text "……" --write-media scene.mp3
  ```
  - 音色：`zh-CN-XiaoyiNeural`（晓伊，甜/年轻/活泼，产品演示优先）；`zh-CN-XiaoxiaoNeural`（晓晓，温暖自然，偏正式讲解）；备选 `zh-CN-XiaomengNeural` 等。
  - 参数：`--rate=-4%`、`--pitch=+2Hz` 微调即可；不要过分变调。
- 每场 mp3 → wav：`ffmpeg -y -i scene.mp3 -ar 44100 -ac 1 -c:a pcm_s16le scene.wav`；`ffprobe` 取时长。
- 用 Python `wave` 按 `(scene.start + lead)` 精确偏移拼整条 `full.wav`（44.1k mono s16），同时输出 `timeline.json`（总时长、场景 start/dur/audioDur/subtitle）和 `timeline.js`（`window.__TIMELINE__ = ...` 供舞台直接读）。
- 响度归一放到最终编码：`-af loudnorm=I=-16:TP=-1.5:LRA=11`（原始 TTS 常 mean ≈ -23dB，编码后约 -17dB）。
- **换配音/调语速后必须重排**：重新生成全部 wav → 重算 `timeline.json` → 重新生成 `timeline.js` → **重渲染全部帧**（不要复用旧帧）；并按新 `audioDur` 调整舞台里的动画瞬间（可按各句字数比例估算语句边界；要更精确可读 edge-tts 的 word boundary）。

### 4. 舞台 HTML + 确定性动画（质量核心）

- 单文件 `stage.html`（内联 CSS/JS）+ `timeline.js` + `meta.js` + `shots/*.png`。固定 1600×900 舞台。
- **不要用 CSS keyframes / setTimeout / 实时录屏**。写纯函数 `window.__seek(t)`，按全局时间设置所有样式；渲染时逐帧调用同一函数 → 无掉帧、可复现、音画天然同步。
- `seek(t)` 骨架：
  - 场景可见性：当前场景 `op = clamp((t-start)/0.45)` 淡入；前一个场景保留在下层，直到新场景完全盖住（约 `nextStart + 0.6`）再隐藏——实现平滑叠化不闪白；最后一幕在 `/total` 前 0.6s 淡出。
  - 字幕：按「最近 `start <= t`」取当前场景；`textContent` 只在切换时更新；透明度 `min(fadeIn, fadeOut)`。
  - 进度条：`width = t / total`。
  - 逐场动画 `anim[id](local, scene, el)`：只依赖 `local = t - scene.start`；用 `easeOut/easeInOut` 辅助函数。
  - 启动时 `seek(0)`；渲染前等待 `document.fonts.ready` + 所有图片 `complete/onload`。
- 场景配方：
  1. **标题/结尾**：深色径向+渐变背景、点阵层、渐变 logo、`data-rot` 漂浮纸牌；结尾用终端窗口（`$ ./bin/open-pdf` + 监听地址）+ GitHub 地址。
  2. **痛点/解法**：浅色背景卡片，逐条淡入+位移；4 步流程卡片 + 箭头。
  3. **真实界面演示**：
     - `camera`：`<img>` 铺满 + `transform: translate(tx,ty) scale(S)`，`transform-origin: 0 0`。
     - **覆盖约束（易错）**：缩放后图片必须始终覆盖整个舞台，否则露底：`tx<=0, ty<=0, tx+1600*S>=1600, ty+900*S>=900`。稳妥做法：保持 `tx=0`，只用 `ty` 与 `S` 取景（左对齐）；横向移动需重新校验。
     - `spotlight`：绝对定位在 camera 内、按 `meta.json` 矩形定位：`border:3px solid rgba(222,233,255,.95); box-shadow:0 0 0 9999px rgba(8,14,28,.56), 0 0 0 6px rgba(59,110,246,.45); border-radius:14px;` —— 框内原亮度、框外压暗；高亮框必须放在 camera 内才能跟随缩放。
     - callout 白卡片放在舞台屏幕坐标（不随 camera），`border-left:6px solid 品牌色`；标题 26px、正文 21px；`.ci` 蓝点列表随口播逐条出现。
     - 整屏预览场景用 `ring`（描边框）圈出预览切换，配深色 `tip` 小胶囊。
     - 点击手势：全局 cursor（SVG 箭头）+ ripple（圆环扩散）；由 camera 换算按钮屏幕坐标 `sx = tx + (btn.x + btn.w/2) * S`，cursor 缓动过去、ripple 在点击时刻扩散。**必须按当前活跃场景/图层隐藏 cursor 与 ripple**，否则会串场（典型 bug：完成图层里残留光标）。
     - 同场景双图层（如「打印背面」→「完成」）：`.layer-a/.layer-b` 叠放，opacity 用 `easeInOut(local, T-0.15, T+0.35)` 交叉淡入；B 在 DOM 后面自然在上层。
  4. **概念示意**：手工 HTML 卡片画配对关系（如 1↔2、3↔4）；局部 UI 放大用 `background-image` + `background-position/size` 1:1 裁剪，注意裁剪边界不要带入深色预览边缘。
  5. **特性卡**：4 个单字图标方块 + 标题 + 说明，按口播节奏依次出现。
- 视觉基本盘：浅色底 `radial-gradient` 淡蓝 + 纵向渐变；卡片白底圆角 18–20px、柔和阴影；标题 54px、正文 20–24px；中文字体 `PingFang SC`/`Microsoft YaHei`；演示场景顶部 `demo-head` 胶囊（步骤号 + 标题）。
- 用 `stills.js`（同 load+seek，传若干时间点）先看关键帧的**实际渲染**：检查字幕溢出、高亮位置、空边、遮挡、光标。改完舞台先跑 stills 再全量。

### 5. 逐帧渲染与编码

- `render.js`：Chrome 同采集参数；`goto file://.../stage.html`；`await window.__ready`；循环 `i=0..ceil(total*fps)-1`：`page.evaluate(t => window.__seek(t), i/fps)` → `page.screenshot({path: frames/frame_%06d.jpg, type:'jpeg', quality:88})`。实测 1920×1080 约 80–130 ms/帧（2.5 分钟成片约 5 分钟），放后台跑；每 100 帧打印进度。
- 编码（含响度归一、快速起播）：
  ```bash
  ffmpeg -y -framerate 25 -i frames/frame_%06d.jpg -i full.wav \
    -af loudnorm=I=-16:TP=-1.5:LRA=11 \
    -c:v libx264 -preset slow -crf 19 -pix_fmt yuv420p \
    -c:a aac -b:a 160k -ar 44100 -shortest -movflags +faststart out.mp4
  ```
- 检查：`ffprobe` 看 duration/streams（1920×1080、25fps、h264 + aac）；`ffmpeg -i out.mp4 -af volumedetect -f null -` 看 mean ≈ -17dB、max ≈ -1.5dB；用 `-ss T -frames:v 1` 随机抽帧核对场景切换/光标/高亮。

## 验收清单

- [ ] 时长/场景切换与口播对齐；每屏字幕不截断、不溢出。
- [ ] 无露底边（camera 覆盖约束）；无光标/高亮/ripple 串场；场景过渡无闪白。
- [ ] 音频非静音、响度统一；音色自然（非机械 TTS）；发文字幕与口播一致。
- [ ] 真实界面的副作用操作已拦截或已明确说明；没有任何未发布能力被当作已有功能宣传。
- [ ] **发布平台已确认**（画幅/时长/文案规格）；按平台交付了短标题、视频描述、话题标签、封面与置顶评论/链接位置。
- [ ] `docs/video/` 下有 `.mp4`、`script.md`、`cover.jpg`；交付信息包含时长/分辨率/大小、内容时间线、mock 边界和未提交状态。

## 迭代经验（真实反馈）

- **「语音讲解太机械」**：换 Edge TTS 的 `zh-CN-XiaoyiNeural`（甜美）或 `zh-CN-XiaoxiaoNeural`（温暖）；重生成音频、时间轴，按新 `audioDur` 重调各场景动画时间常量，再重渲染全部帧。改完务必要看关键帧，不能只跑代码。
- 预览发现局部截图带入深色边缘 → 收紧 CSS crop 宽度；demo-head 挡住重点 → 调整 camera `ty` 让取景从内容区开始；镜头左侧露底 → 检查覆盖约束。
- 画面与口播对不齐时，优先按句子字数比例更新动画常量；需要字幕逐句高亮时可让 edge-tts 输出 word boundary 再驱动。
- 舞台视频本身不提交进技能仓库；需要时放进项目 `docs/video/` 或 GitHub Release，并在 README 引用。

## 参考案例（open-pdf 双面打印视频，2026-12）

- 11 场景，2 分 26 秒，1920×1080、25fps；3661 帧，渲染约 5 分钟，成片约 15MB。
- 配音 `zh-CN-XiaoyiNeural`（晓伊），`rate=-4%`、`pitch=+2Hz`，编码时 loudnorm -16。
- 内容：标题 → 痛点 → 解法 → 选打印机/添加 PDF/打印正面/翻纸/打印背面 5 步真实界面演示 → 4 页测试页校准 → 特性卡片 → 结尾。
- 交付位置：`docs/video/{open-pdf-duplex-demo.mp4, script.md, cover.jpg}`。

## 平台文案示例（微信视频号）

- **短标题**：单面打印机也能双面打印（备选：不支持双面？也能双面打印 / 手动双面打印不再翻错纸）
- **描述（推荐版）**：
  > 不支持自动双面的打印机，也能轻松实现双面打印！🖨️
  > open-pdf 先选打印机自动识别能力：支持自动双面的一次提交；只支持单面的自动拆成奇偶页，两遍单面打印，并给出每一步翻纸指引。附 4 页数字测试页校准：1 的背面是 2，3 的背面是 4，数字都正立。开源免费，单文件运行，浏览器打开就能用。
  > #双面打印 #PDF工具 #开源软件 #打印机 #办公效率
- **置顶评论**：项目地址：github.com/LinuxSuRen/open-pdf（视频号正文里链接不可点，放在评论或扩展链接）
- **封面文案**：「单面打印机，也能双面打印」/「别再手动翻纸了」
- 同一视频发多个平台时，按各平台再改写短标题与正文：抖音/小红书更短、更钩子；B站/YouTube 可保留教程段落与链接；不要一套文案硬套所有平台。
