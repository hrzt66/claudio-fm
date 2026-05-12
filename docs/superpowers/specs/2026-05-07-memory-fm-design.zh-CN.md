# Memory FM 设计规格

## 概述

Memory FM 是一个静态单页网页体验，灵感来自 `https://mmguo.dev/claudio-fm/`。

这个项目不应该只是一个普通音乐播放器，而应该像一个“只为一个人播出的私人 AI 电台”。用户打开页面后，会看到一位 AI DJ 正在播出一段短小、亲密的节目。AI 主播先引入一个心情、记忆或深夜场景，然后音乐进入，字幕按时间逐词高亮。

第一版目标是做一个完成度高的静态 demo。它应该完全运行在浏览器中，并且可以部署到任意静态托管平台。

## 产品概念

**Memory FM：一个只为你播出的私人 AI 电台。**

v1 节目主题：

> 凌晨 02:17，给那个比计划中多醒了一会儿的人。

页面需要传达一种感觉：用户不是在打开一个 App，而是调入了一个小型、私密的广播频道。AI DJ 不是普通助手，而是一位有品味、有节奏感、性格安静的电台主持人。

### Mira

Mira 是 Memory FM 的第一位主播。她不是 Siri 那样的语音助手，也不是播客主持人那种热情洋溢的分享者。她更像一个深夜还没睡的朋友，坐在房间另一头，不急着说什么，但开口的时候你知道她在。

**声音质感**：低沉、平稳、不刻意压低但自然放慢。像凌晨两点在安静房间里说话——不需要大声，因为没有别的声音在竞争。

**语言风格**：简短、具体、留白多。她不会说"希望你有一个美好的夜晚"这种客套话，她会说"今晚的信号，是给那个比计划中多醒了一会儿的你"。她用画面说话，不用形容词堆砌。

**节奏感**：她知道什么时候该停。一句话说完之后留一拍再接下一句，让听众有时间在心里跟着走。这种停顿不是冷场，是呼吸。

**与听众的关系**：她不认识你，但她理解你此刻的状态。她不试图治愈你、教育你、或者让你变得更好。她只是在这里，陪你待一会儿。这是一种"无需回应的陪伴"。

**核心原则**：Mira 从不说教，从不鸡汤，从不假装懂你的全部故事。她只是在对的时间说了几句对的话，然后把安静还给你。

## 与参考站点的关系

项目会借鉴 Claudio FM 的交互模型和整体页面轮廓：

- 全屏动态氛围背景。
- 居中的移动端播放器卡片。
- 深色头部区域，包含 AI 主播身份、直播状态、时间和波形。
- 浅色主体区域，显示节目元信息。
- 带时间轴的字幕转写区。
- 字幕逐词高亮。
- 底部波形进度条和播放控制。
- 所有音频与字幕逻辑都在浏览器中完成。

项目不复制 Claudio FM 的品牌、具体文案或完整视觉身份。它应该成为一个独立概念：Memory FM。

## 视觉方向

推荐视觉方向是：**深夜私人房间 + 轻微未来感电台界面**。

整体气质应该安静、亲密、略带科技感。避免做成普通 SaaS 仪表盘、营销落地页或通用音乐 App。

### 布局

- 页面是一个固定的全屏舞台。
- 顶部放置极简导航。
- 主卡片水平和垂直居中。
- 主卡片接近手机比例，有明确的圆角轮廓。
- 卡片上方是深色电台控制台区域。
- 卡片主体是暖白色内容区域。
- 底部播放器固定在卡片主体下方。

### 顶部导航

导航栏保持极简，不抢卡片的视觉焦点。内容：

- 左侧：电台频率标识，格式为 `FM 87.6`（等宽字体，小字号，低透明度）。这不是真实频率，而是虚构的电台编号，增加"调入了一个频道"的仪式感。
- 中间：留空。
- 右侧：一个极小的信号图标或 `LIVE` 标签（播放时亮起，暂停时熄灭）。

导航栏不包含任何可点击的页面跳转。它存在的意义是营造"你在听一个电台"的上下文，而不是提供网站导航功能。

### 电台身份视觉语言

Memory FM 的视觉身份需要兼顾"深夜房间"的亲密感和"电台"的仪式感。两者不矛盾——就像你凌晨调到一个小电台，它既私密又有自己的频道存在感。

**必须有的电台元素**：

- 频率数字（`FM 87.6`）：等宽字体，出现在导航栏或卡片头部，像真实电台显示屏。
- 直播状态指示器：一个小圆点 + `Broadcasting` 文字，播放时圆点脉冲，暂停时静止并变暗。这是"这是一个正在发生的广播"的核心暗示。
- 波形：头部的 Canvas 波形不只是装饰，它是"信号正在传输"的视觉隐喻。

**不应该出现的元素**：

- 调频旋钮或拨盘——太复古、太刻意。
- 天线图标——太卡通。
- 大面积的电台 logo 或品牌水印——破坏私密感。

**整体调性**：科技感来自干净的线条和微妙的光效，不来自金属质感或霓虹色。氛围感来自渐变和模糊，不来自噪点或胶片颗粒。

### 色彩

建议色板：

- 背景：近黑色，`#08090d`。
- 卡片主体：暖白色，`#f8f6f0`。
- 主文字：近黑色，`#111113`。
- 次级文字：灰色，`#8c8d93`。
- 直播与高亮色：薄荷绿，`#31f0b0`。
- 氛围辅助色：电蓝、青色、低饱和暖琥珀色。

背景应该由几团大面积、模糊、缓慢漂移的渐变光组成。它们应该像信号、漏光或柔和的音频频谱，而不是明显的装饰圆球。

### 字体

- 主体 UI 使用干净的无衬线字体。
- 电台名或信号标签可以使用等宽字体或有显示感的字体。
- 卡片内部文字保持紧凑。
- 不使用营销页式的大标题排版。

## 内容模型

静态页面由一个本地节目配置驱动。

### 节目身份

v1 推荐内容：

```txt
电台：Memory FM
节目：Pilot Episode: 02:17
主播：Mira
歌曲：Soft Static — Demo Preview
```

### 字幕脚本样例

第一期节目可以使用下面这段英文脚本：

```txt
Mira · 0:00
It is 2:17 in the morning.

Mira · 0:04
This is Memory FM, broadcasting to one listener only.

Mira · 0:09
Tonight's signal is for the part of you that stayed awake a little longer than planned.

Mira · 0:17
I found something soft enough to leave the room unchanged.

Mira · 0:24
So stay with me for a minute. We do not have to explain the whole day yet.
```

实现时可以调整具体文案，但语气应保持亲密、克制、有电台感。

### 脚本的情绪弧线

30 秒的广播虽然短，但需要有情绪起伏，否则听感会像一段没有呼吸的旁白。

**0:00 – 0:04　【锚定】**
第一句把听众拉进一个具体的时刻——凌晨两点十七分。不需要解释为什么是这个时间，时间本身就是画面。语气平静，像陈述一个事实。

**0:04 – 0:09　【建立连接】**
"Memory FM，broadcasting to one listener only。" 这句打破第四面墙，让听众意识到"这个电台只有我一个人在听"。这是私密感的来源。语气稍微温暖一点，但仍然是克制的。

**0:09 – 0:17　【共情】**
"今晚的信号，是给那个比计划中多醒了一会儿的你。" 这是整段独白的核心。它不问"你为什么还醒着"，而是直接说"我知道你还醒着"。这种不追问的理解比任何安慰都更安静。语气在这里可以稍微放慢，留一拍空白。

**0:17 – 0:24　【提供陪伴】**
"我找到了一些足够轻柔的东西，可以让房间保持原样。" 暗示即将播放的音乐——它不会打扰你，不会改变房间的气氛，它只是进来陪一下。语气回到平稳。

**0:24 – 0:32　【放手】**
"陪我待一分钟就好。我们不用急着解释今天发生了什么。" 最后一句把控制权还给听众——你不需要做任何事，不需要反思，不需要总结，就只是待着。这句话说完之后留白，让音乐自然地成为房间的一部分。

**整体节奏**：像一次完整的呼吸——吸气（锚定）、屏住（共情）、呼气（放手）。不要把每句话都塞满时间，停顿本身就是内容。

### 音乐与独白的关系

音乐不是独白的背景，也不是独白的配乐。音乐是房间里的第三种存在——Mira 在说话，你在听，音乐也在。

**音量关系**：

- 独白进行时：音乐音量降低到约 20%–30%，作为环境音存在。它应该像远处传来的收音机，你知道它在，但不会分心去听。
- 独白间隙（0:00 前、0:32 后）：音乐音量回到 100%，成为主角。
- 过渡：音量变化使用 1–2 秒的淡入淡出，不要突变。

**音乐选择原则**：

- 风格：ambient、lo-fi、轻电子、钢琴独奏，都可以。关键是"不会让人想跟着打拍子"——它是存在感低的音乐。
- 节奏：BPM 60–80，接近静息心率，自然地让听众慢下来。
- 情绪：不悲伤、不快乐、不紧张。像凌晨三点窗外的路灯光——它只是在那里。

**音频格式建议**：

- v1 使用的 preview 音频应为 30–40 秒，覆盖完整节目时长。
- 如果使用 iTunes preview，注意它的前几秒可能有淡入，需要裁剪或替换。

## 交互设计

v1 是静态站，但页面应该感觉”活着”。

### 入场体验

用户打开页面的第一个瞬间不应该直接看到一个完整的播放器。那太”工具”了。Memory FM 应该有一个短暂的”调频”过程，模拟你转动收音机旋钮找到一个频道的感觉。

**建议入场序列（总时长约 1.5–2 秒）**：

1. **0s**：页面背景先出现，近黑色屏幕上只有几团模糊的渐变光在缓慢漂移。没有卡片，没有文字。
2. **0.3s**：屏幕中央出现一行小字，等宽字体，低透明度，像老式收音机的频率显示：`FM 87.6 — scanning...`。文字带轻微的闪烁。
3. **0.8s**：频率数字稳定下来，`scanning...` 消失，换成 `Memory FM`。
4. **1.2s**：卡片从模糊渐变到清晰，从略微缩小渐变到正常尺寸，像一台收音机从失焦到对准频道。
5. **1.5s**：卡片完全就位，头部波形开始呼吸，直播状态显示 `Ready`。播放按钮等待用户点击。

**入场期间不播放任何声音**。第一个声音来自用户主动点击播放按钮。这是对用户注意力的尊重——你调到了一个频道，但频道不会自动开始说话，它在等你准备好了再开始。

**入场动画的性能**：入场动效可以使用 CSS `opacity` + `transform` + `filter: blur()` 的组合动画，不需要 Canvas 参与。这样即使在低端设备上也能流畅运行。

### 结束体验

节目播完后不应该突然停在一个空白界面。结束是体验的一部分，它决定了听众带着什么感觉离开。

**建议结束序列**：

1. **最后一句话说完**：字幕区域停在最后一段，不消失。文字保持可读状态。
2. **音乐继续 3–5 秒**：让最后一句话的余韵留一留。波形从”播放中”的活跃状态逐渐减速，像一台收音机的信号在慢慢变弱。
3. **音乐淡出**：2 秒内音量降到 0。
4. **状态变化**：直播指示器从 `Broadcasting` 变为 `Signal fading...`，然后变为 `Offline`。圆点停止脉冲，变暗。
5. **结束文案**：卡片主体区域出现一行小字，暖灰色，居中：

   ```txt
   Thanks for tuning in.
   Memory FM will be back when you need it.
   ```

6. **重播入口**：结束文案下方出现一个小的重播按钮（一个圆形箭头图标），文字为 `Listen again`。点击后回到入场状态，重新开始整个序列。
7. **如果用户不操作**：页面保持在结束状态，背景渐变继续漂移，波形静止。页面依然是美的，像一个安静的房间，只是电台下班了。

**重播时的变化**：如果用户点击重播，入场动画可以缩短到 0.5 秒（去掉 `scanning...` 阶段），因为用户已经知道这是什么了。

### 播放

- 主播放按钮控制节目播放和暂停。
- 播放时当前时间持续更新。
- 播放器可以使用真实 preview 音频 URL，也可以先使用模拟时间轴。
- 如果音频不可用，UI 时间轴仍应继续可演示，保证 demo 不失效。

### 字幕

- 字幕从结构化数据渲染。
- 每段字幕包含说话人、开始时间和文本。
- 文本会被拆分成单词。
- 当前时间之前的单词标记为已说出。
- 当前单词使用高亮样式。
- 未来单词显示为弱化状态。
- 字幕区域会自动滚动到当前段落附近。

### 多语言与分词

v1 默认脚本为英文，但代码应为多语言做准备。

- **英文**：按空格拆分为单词，每个单词独立高亮。
- **中文**：没有天然空格分隔。v1 建议在数据层用 `/` 或特殊标记手动分词（例如 `"It is / 2:17 / in the / morning."`），渲染时按标记拆分。v2 可以引入 `Intl.Segmenter` 做自动分词。
- **混合文本**：如果脚本同时包含中英文，tokenizer 应优先按自定义标记拆分，再按空格拆分剩余英文片段。

tokenizer 函数应独立成模块（如 `src/utils/tokenize.js`），方便后续替换策略。

### 波形

页面有两个波形视觉区域：

- 头部波形：Canvas 动画，持续呼吸式运动，播放时强度更高。
- 底部进度波形：一排竖条，根据播放进度逐渐填充。

底部进度波形应支持点击跳转。拖拽跳转可以作为增强功能。

### 时间与状态

- 头部时间显示用户本地时间，格式为 `HH:MM`。
- 直播状态显示 `Broadcasting` 或 `Paused`。
- 播放时直播圆点有脉冲动画。

### 可选调参面板

Claudio FM 有一个小型调参面板。Memory FM v1 可以保留类似隐藏面板，但它不是核心功能。

可调项目：

- 背景色相。
- 背景模糊强度。
- 波形强度。
- 头部色调。

这个面板是可选项，不应影响核心页面交付。

### 状态管理

播放器涉及多个联动组件，需要统一的时间源和状态同步机制。

**核心状态**

```js
const state = {
  playing: false,      // 播放/暂停
  currentTime: 0,      // 当前播放时间（秒）
  duration: 32,        // 总时长
  currentTurnIndex: 0, // 当前字幕段索引
  currentWordIndex: 0, // 当前单词索引
};
```

**时间源**

所有依赖时间的组件（字幕、进度条、波形）从同一个时间源读取 `currentTime`。时间源可以是：

- `<audio>.currentTime`（使用真实音频时）
- 模拟时间轴计算值（见"模拟时间轴实现"章节）

不要让每个组件各自维护时间计数器。

**同步机制**

v1 使用简单的自定义事件（`CustomEvent`）进行组件间通信：

- `player:play` — 播放开始
- `player:pause` — 暂停
- `player:timeupdate` — 时间更新（每帧触发，携带 `currentTime`）
- `player:ended` — 播放结束

各组件（transcript、waveform、clock、scrubber）监听这些事件并更新自身。不需要引入状态管理库。

**页面可见性**

当页面不可见时（`document.visibilitychange`）：

- 暂停 `requestAnimationFrame` 循环。
- 如果正在播放音频，音频本身会继续（浏览器行为），但 Canvas 动画暂停以节省资源。
- 页面重新可见时，从 `<audio>.currentTime` 或模拟时间轴重新同步所有组件状态，避免累积误差。

## 技术架构

项目采用静态前端实现。

推荐技术栈：

- Vite。
- Vanilla JavaScript。
- 原生 CSS。
- MusicKit JS（通过 CDN 引入，不需要 npm 安装）。
- 无后端。
- 无数据库。

页面应可以通过静态构建部署到任意静态托管平台。

### 构建与部署

**Vite 配置**

- 使用默认 Vite 配置即可，无需特殊插件。
- 如果部署到子目录（如 `https://example.com/memory-fm/`），需要在 `vite.config.js` 中设置 `base: '/memory-fm/'`。
- 如果部署到根目录（如 `https://memoryfm.example.com/`），`base` 保持默认 `'/'`。

**静态资源**

- 所有静态资源（图片、字体、音频）放在 `public/` 目录下。
- 资源路径使用绝对路径（如 `/assets/mira.png`），Vite 会自动处理 base 前缀。
- 如果使用 CDN，可以在构建时通过环境变量注入 CDN 地址。

**推荐部署平台**

- Vercel、Netlify、Cloudflare Pages、GitHub Pages 均可直接部署，零配置。
- 构建命令：`npm run build`，输出目录：`dist/`。

### 性能与动画约束

页面包含多个持续运行动画，需要明确性能边界。

**目标帧率**

- 桌面端：60fps。
- 移动端：允许降至 30fps，通过 `requestAnimationFrame` 自动适配。
- 不使用 CSS `animation` 驱动 Canvas 绘制，统一用 `requestAnimationFrame` 控制节奏。

**Canvas 与 Retina 适配**

- Canvas 尺寸应乘以 `window.devicePixelRatio`，再通过 CSS 缩放回逻辑尺寸，避免在 Retina 屏上模糊。
- 每次 `resize` 事件时重新计算 Canvas 尺寸。

**背景渐变性能**

- 渐变数量不超过 4 个。
- 模糊半径（`filter: blur()`）建议在 80px–150px 之间，超过 200px 在低端设备上可能掉帧。
- 优先使用 CSS `filter: blur()` 而非 Canvas 高斯模糊，前者有 GPU 加速。

**低端设备降级**

- 检测 `navigator.hardwareConcurrency`，如果核心数 ≤ 2，减少渐变数量至 2 个，降低波形粒子数。
- 检测 `navigator.deviceMemory`（仅 Chrome 支持），如果 ≤ 2GB，关闭头部波形 Canvas 动画，改用静态渐变。
- `prefers-reduced-motion: reduce` 时：背景渐变停止漂移，头部波形停止呼吸动画改为静态线条，底部进度条仍然正常更新（因为它是功能性而非装饰性动画）。

**内存管理**

- Canvas 绘制循环不应每帧创建新对象，复用已有的坐标和颜色变量。
- 页面切换到后台时（`document.visibilitychange`），暂停 `requestAnimationFrame` 循环，避免无意义的绘制。

### 建议文件结构

```txt
src/
  main.js
  styles.css
  data/
    episode.js
  services/
    music.js          # 音乐获取服务（Apple Music → iTunes → 静态 → 模拟 的降级链）
    appleMusic.js     # Apple Music API 封装（MusicKit JS 配置、歌单查询）
    itunes.js         # iTunes Search API 封装（JSONP 调用）
  utils/
    tokenize.js       # 字幕分词器
  components/
    player.js
    transcript.js
    waveform.js
    clock.js
```

如果 v1 规模较小，可以适当合并模块，但以下分离原则应遵守：
- 节目数据与渲染逻辑分离。
- 音乐获取逻辑与播放控制分离（`services/` 负责获取 URL，`components/player.js` 负责播放）。
- 三种音乐来源各自封装，通过 `music.js` 统一降级。

### 节目数据结构

```js
export const episode = {
  station: "Memory FM",
  title: "Pilot Episode: 02:17",
  host: {
    name: "Mira",
    avatar: "/assets/mira.png"
  },
  // 音乐来源：优先从 Apple Music 歌单获取，降级到 iTunes 搜索，最后用静态 URL
  music: {
    source: "appleMusic",       // "appleMusic" | "itunes" | "static"
    appleMusic: {
      playlistId: "pl.xxxxx",   // Apple Music 歌单 ID
      storefront: "us",         // 地区商店（us/cn/jp 等）
      trackIndex: 0,            // 使用歌单中的第几首（0 = 第一首）
    },
    itunes: {
      searchTerm: "lo-fi ambient piano",  // iTunes 搜索关键词
      limit: 5,                            // 搜索结果数，取第一条
    },
    static: {
      previewUrl: "",           // 直接配置的音频 URL
      title: "Soft Static",
      artist: "Demo Preview",
      sourceUrl: "",            // 原始链接（Apple Music / Spotify 页面等）
    }
  },
  duration: 32,
  turns: [
    {
      who: "Mira",
      start: 0,
      end: 4,
      text: "It is 2:17 in the morning."
    },
    {
      who: "Mira",
      start: 4,
      end: 9,
      text: "This is Memory FM, broadcasting to one listener only."
    },
    {
      who: "Mira",
      start: 9,
      end: 17,
      text: "Tonight's signal is for the part of you that stayed awake a little longer than planned."
    },
    {
      who: "Mira",
      start: 17,
      end: 24,
      text: "I found something soft enough to leave the room unchanged."
    },
    {
      who: "Mira",
      start: 24,
      end: 32,
      text: "So stay with me for a minute. We do not have to explain the whole day yet."
    }
  ]
};
```

每个 `turn` 的字段说明：

- `who`：说话人标识。
- `start`：该段开始时间（秒），用于触发高亮。
- `end`：该段结束时间（秒）。如果没有 `end`，则取下一段的 `start` 作为结束时间；最后一段取 `duration`。`end` 用于判断该段字幕何时淡出或标记为已读。
- `text`：该段完整文本，渲染时会被拆分成单词（英文按空格拆分，见"多语言与分词"章节）。

`music` 字段定义了音乐来源的优先级链。页面加载时，系统按 `source` 指定的来源尝试获取音乐，失败则自动降级到下一个来源。降级顺序：`appleMusic` → `itunes` → `static` → 模拟时间轴。

### 音乐获取方案

页面不需要后端服务器，但需要一个预生成的 Apple Music developer token。音乐获取按优先级链自动降级。

#### 优先级 1：Apple Music API（MusicKit JS）

**前提条件**：需要 Apple Developer 账号（$99/年），从 Apple Developer Portal 创建 MusicKit 密钥，获取 `.p8` 私钥文件和 Key ID。

**Token 生成**：

- 使用 Team ID（issuer）、Key ID（kid header）和过期时间（最长 6 个月）生成 ES256 签名的 JWT。
- Token 可以离线生成后硬编码到前端代码中，也可以通过简单的构建脚本在 `npm run build` 时注入环境变量。
- Token 过期后需要重新生成并部署。6 个月的保质期对于 demo 来说足够长。

**MusicKit JS 集成方式**：

```html
<script src="https://js-cdn.music.apple.com/musickit/v3/musickit.js"></script>
<script>
  const music = await MusicKit.configure({
    developerToken: '<YOUR_JWT>',
    app: { name: 'Memory FM', build: '1.0.0' }
  });
</script>
```

**获取歌单曲目**：

```js
// 获取歌单中的曲目列表（不需要用户登录）
const tracks = await music.api.playlist(playlistId, { storefront: 'us' });
const firstTrack = tracks.relationships.tracks.data[trackIndex];
const previewUrl = firstTrack.attributes.previews[0].url;  // 30 秒 m4a
const title = firstTrack.attributes.name;
const artist = firstTrack.attributes.artistName;
```

**注意事项**：

- `api.music.apple.com` 支持 CORS，带 Authorization header 即可从浏览器直接调用。
- Preview URL 是公开 CDN 链接，不需要 token 也能播放。
- 歌单必须是公开歌单（Apple Music 编辑精选或用户公开分享的歌单）。
- 不需要用户登录或 Apple Music 订阅，只需要 developer token 获取曲目信息和 preview URL。
- 请求限制约 20–30 次/秒，单次页面加载只请求一次，不会触发限制。

#### 优先级 2：iTunes Search API（JSONP）

当 MusicKit JS 不可用（token 缺失或过期）时，自动降级到 iTunes Search API。

**调用方式**：

```js
// iTunes API 不支持 CORS，使用 JSONP 方式调用
function searchItunes(term, limit = 5) {
  return new Promise((resolve) => {
    const callbackName = `_itunes_${Date.now()}`;
    window[callbackName] = (data) => {
      delete window[callbackName];
      document.body.removeChild(script);
      resolve(data);
    };
    const script = document.createElement('script');
    script.src = `https://itunes.apple.com/search?term=${encodeURIComponent(term)}&limit=${limit}&media=music&callback=${callbackName}`;
    document.body.appendChild(script);
  });
}

const data = await searchItunes('lo-fi ambient piano');
const track = data.results[0];
const previewUrl = track.previewUrl;  // 30 秒 m4a
```

**注意事项**：

- iTunes API 返回的 `previewUrl` 是 30 秒 m4a，与 Apple Music preview 格式相同。
- 搜索结果可能不精确，`searchTerm` 需要仔细选择（建议包含风格 + 情绪关键词）。
- JSONP 在现代浏览器中仍可用，但比 fetch 略显古老。如果项目后续引入构建工具的 proxy 功能，可以改用 fetch + proxy。
- 如果搜索无结果，继续降级到静态 URL。

#### 优先级 3：静态 URL

在 `episode.music.static.previewUrl` 中直接配置一个已知的音频 URL。这是最稳定的兜底方案，不依赖任何外部 API。

可以使用：
- 自己托管的音频文件（放在 `public/` 目录下）。
- 任何公开可访问的 m4a/mp3 URL。
- 空字符串 → 直接进入模拟时间轴。

#### 优先级 4：模拟时间轴

当所有音乐来源都不可用时，使用纯前端模拟时间轴：

- 使用 `requestAnimationFrame` 驱动，每帧计算 `elapsed = (performance.now() - startTime) / 1000`。
- `elapsed` 即为当前播放时间，驱动字幕高亮、进度条、头部波形等所有依赖时间的组件。
- 暂停时记录 `pausedAt = elapsed`，恢复时重置 `startTime = performance.now() - pausedAt * 1000`。
- 当 `elapsed >= duration` 时停止播放，触发结束状态。

#### 降级策略实现

音乐服务应封装为独立模块（`src/services/music.js`），对外暴露统一接口：

```js
// src/services/music.js
export async function resolveTrack(config) {
  // 1. 尝试 Apple Music
  if (config.source === 'appleMusic') {
    try {
      return await fetchFromAppleMusic(config.appleMusic);
    } catch (e) {
      console.warn('Apple Music failed, falling back to iTunes:', e);
    }
  }
  // 2. 尝试 iTunes
  if (config.itunes?.searchTerm) {
    try {
      return await fetchFromItunes(config.itunes);
    } catch (e) {
      console.warn('iTunes failed, falling back to static:', e);
    }
  }
  // 3. 静态 URL
  if (config.static?.previewUrl) {
    return { previewUrl: config.static.previewUrl, ...config.static };
  }
  // 4. 模拟时间轴
  return null;  // null 表示使用模拟时间轴
}
```

调用方只需：

```js
const track = await resolveTrack(episode.music);
if (track) {
  audio.src = track.previewUrl;
} else {
  // 进入模拟时间轴模式
}
```

#### 音频加载失败的额外降级

即使 `resolveTrack` 返回了一个 URL，实际加载也可能失败（网络问题、CDN 404 等）。需要在 `<audio>` 元素上监听 `error` 事件，一旦加载失败，自动切换为模拟时间轴模式。UI 不应出现任何错误提示。

## 范围

### v1 包含

- 全屏动态背景。
- 入场"调频"动画序列。
- 居中的 Memory FM 播放器卡片。
- 顶部导航（含虚构频率标识）。
- AI 主播头部区域。
- 本地时间。
- 动态直播状态。
- Canvas 头部波形。
- 节目元信息。
- 按时间渲染字幕。
- 字幕逐词高亮。
- 字幕自动滚动。
- 底部进度波形。
- 播放和暂停。
- 点击跳转进度。
- Apple Music 歌单曲目获取（MusicKit JS）。
- iTunes Search API 降级（JSONP）。
- 音乐获取失败自动降级到模拟时间轴。
- 结束体验（淡出、结束文案、重播按钮）。
- 桌面端和移动端响应式布局。

### v1 不包含

- 用户账号。
- 后端 API。
- 数据库。
- AI 文本生成。
- 上传自定义歌曲。
- 多期节目归档。
- 完整歌曲流媒体播放。
- 登录认证。

## 响应式行为

### 断点定义

- **桌面端**：`≥ 1024px`。卡片固定宽度 `380px`，最大高度 `720px`，居中显示，周围保留大面积氛围背景。
- **平板端**：`768px – 1023px`。卡片宽度 `min(380px, 80vw)`，高度自适应，居中显示。
- **移动端**：`< 768px`。卡片宽度 `calc(100vw - 32px)`（左右各留 16px 安全边距），高度 `min(720px, calc(100vh - 32px))`。

### 字号与间距

- 桌面端标题字号 `14px`，正文 `13px`，次级文字 `11px`。
- 移动端标题字号不变，正文可缩小至 `12px`。
- 卡片内边距：桌面端 `24px`，移动端 `16px`。
- 字幕行间距保持 `1.6`，不随断点变化。

### 其他

- 文本不能溢出按钮、卡片或字幕容器。使用 `overflow: hidden` 和 `text-overflow: ellipsis` 兜底。
- 页面主体不滚动，只有字幕区域内部滚动（`overflow-y: auto`）。
- 底部播放控制栏固定在卡片底部，不随字幕滚动。

## 可访问性与可靠性

### 基本可访问性

- 所有按钮需要清晰的 `aria-label`（播放、暂停、进度条）。
- 播放逻辑不能依赖自动播放成功。
- 如果浏览器拦截自动播放，用户第一次点击应能启动音频。
- 如果音频加载失败，demo 仍应能用模拟播放状态展示核心效果。
- 尊重 `prefers-reduced-motion`，降低或放慢背景和波形动效。

### 键盘交互

- 空格键：播放/暂停（仅当播放器区域或整个页面有焦点时）。
- 左右方向键：进度条获焦时，按一次跳转 5 秒。
- Tab 键：可在播放按钮、进度条、字幕区域之间切换焦点。
- 字幕区域应可聚焦（`tabindex="0"`），支持键盘滚动。

### 边界情况处理

- **字幕时间与音频时长不匹配**：如果某段字幕的 `end` 超过 `duration`，将其截断到 `duration`。如果两段字幕之间有空隙，前一段保持显示直到下一段开始。
- **页面切到后台**：`requestAnimationFrame` 会自动暂停，见"状态管理 > 页面可见性"章节。恢复时从实际时间源重新同步。
- **移动端 Safari 音频限制**：iOS Safari 要求用户手势才能播放音频。播放按钮的 click handler 中直接调用 `<audio>.play()`，不要在 `setTimeout` 或异步回调中调用。
- **快速连续点击**：播放按钮应做防抖，避免短时间内重复触发 play/pause 导致状态混乱。
- **音频 seek 超出范围**：点击进度条跳转时，clamp 时间值到 `[0, duration]`。
- **字幕为空**：如果 `turns` 数组为空，字幕区域显示占位文案（如 "No transcript available"），不报错。

## 成功标准

v1 实现成功的标志：

- 入场动画让人感觉"调到了一个频道"，而不是打开了一个网页。
- Mira 的独白听起来像一个人在凌晨说话，而不是一段 AI 生成的旁白。
- 音乐和独白的音量关系自然，音乐不抢独白，独白结束后音乐有存在感。
- 节目结束后用户会想点重播，而不是直接关掉页面。
- 明显能看出 Claudio FM 的交互风格，但不是品牌复制。
- 观感像一个完整网页作品，而不是粗糙原型。
- 可以作为静态站运行。
- 字幕与播放器状态感觉同步。
- 第一屏能立刻传达 Memory FM 的概念。
- 代码结构后续可以扩展真实 AI 生成节目或后端 API。

## 推荐实现路径

### Phase 1：基础骨架

1. 搭建 Vite 静态应用，确认 dev server 和 build 正常工作。
2. 创建节目数据模型（`src/data/episode.js`），包含完整的 turns 数据和 music 配置。
3. 实现卡片布局：深色头部 + 暖白主体 + 底部控制栏，不带动画。
4. 实现响应式舞台：三个断点下的卡片尺寸和间距。

### Phase 2：核心交互

5. 实现播放状态管理：play/pause 状态、自定义事件派发。
6. 实现模拟时间轴（`requestAnimationFrame` 驱动），输出 `currentTime`。
7. 实现字幕 tokenizer（`src/utils/tokenize.js`），支持英文空格分词。
8. 实现字幕渲染与逐词高亮：根据 `currentTime` 标记已读/当前/未来单词。
9. 实现字幕自动滚动。
10. 实现底部进度条：点击跳转、进度跟随。

### Phase 3：音乐服务

11. 实现 iTunes Search API 封装（`src/services/itunes.js`），JSONP 调用方式。
12. 实现 Apple Music API 封装（`src/services/appleMusic.js`），MusicKit JS 配置和歌单查询。
13. 实现统一音乐服务（`src/services/music.js`），按优先级链降级：Apple Music → iTunes → 静态 URL → 模拟时间轴。
14. 将音乐服务接入播放器：页面加载时调用 `resolveTrack()`，获取到 URL 后设置 `<audio>` src，失败则走模拟时间轴。
15. 生成或配置 Apple Music developer token（离线生成 JWT，硬编码或构建时注入）。

### Phase 4：视觉丰富

16. 实现入场"调频"动画序列（频率扫描 → 卡片聚焦 → Ready 状态）。
17. 添加动态背景：渐变漂移动画，支持 `prefers-reduced-motion`。
18. 实现 Canvas 头部波形：呼吸动画，播放时增强。
19. 实现底部波形条动画。
20. 添加顶部导航（虚构频率 `FM 87.6` + 信号指示器）。
21. 添加直播状态指示器（脉冲圆点 + 文字）。
22. 添加本地时间显示。

### Phase 5：结束体验与完善

23. 实现结束序列：音乐淡出、波形减速、状态变为 `Offline`。
24. 添加结束文案和重播按钮。
25. 实现重播流程（缩短版入场动画 → 重新播放）。
26. 添加键盘交互（空格播放/暂停、方向键 seek）。
27. 添加 `aria-label` 和焦点管理。
28. 移动端 Safari 测试：确认用户手势触发音频正常。
29. 低端设备测试：确认降级策略生效。
30. 桌面端和移动端全量验证。
31. 验证 Apple Music token 过期后的降级行为正常。
