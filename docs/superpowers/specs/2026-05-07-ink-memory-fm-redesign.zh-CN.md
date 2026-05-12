# Ink Memory FM 水墨国风改版规格

## 目标

将当前 Memory FM 从“深夜霓虹 AI 电台”改成 **传统国风水墨私人电台**。

新版页面应该像一张悬浮在夜色水墨山水中的电台笺：有宣纸质感、墨色留白、淡雾远山，也保留现代网页里的播放、逐词高亮、波形、结束和重播交互。

核心气质：

> 深夜水墨山水 + 宣纸电台卡片 + 跟随文字流动的墨光。

## 整体视觉方向

页面不再使用蓝紫霓虹光团。视觉基调改为低对比度、传统水墨、宣纸暖色和淡青绿色信号光。

推荐色板：

```txt
背景墨色：#060604 / #11100c
宣纸色：#f3ead8
淡墨色：#2b2922
灰墨字：#6f6a5d
青绿光：#7fd6b2
暖金光：#c9a86a
```

整体要避免做成卡通国风、复古邮票、红章海报或毛笔字堆砌。它应该是现代网页中的传统水墨气质。

## 背景

生成一张横向水墨山水背景图，放在：

```txt
public/assets/ink-landscape.png
```

图片提示词：

```txt
传统中国水墨山水画背景，深墨色夜晚，远山、薄雾、大片留白，画面中央留出干净暗色空间用于放置网页播放器卡片，细腻宣纸质感，低对比度，优雅克制，没有文字，没有人物，没有红色印章，横向网页背景，高清
```

页面背景层级：

- 最底层：水墨山水图，`cover` 全屏。
- 中间层：暗色墨雾遮罩，降低背景对比度。
- 上层：非常轻的纸纹或墨色渐变。
- 不再使用明显霓虹光团。

## 主卡片

主卡片从“手机播放器卡片”改成“宣纸电台笺”。

建议样式：

```txt
宽度：420px
高度：min(740px, calc(100vh - 48px))
背景：#f3ead8
圆角：18px
边框：1px solid rgba(80, 65, 42, 0.25)
阴影：柔和深墨阴影
```

卡片应该像一张被放在暗处的纸，而不是玻璃拟物或 SaaS 卡片。可以添加轻微纸纹，但不能太脏。

## 顶部品牌区

原来的黑色 console 改成“题字区”。

结构：

```txt
FM 87.6                         16:26

Memory FM
Mira · Ready
```

要求：

- `FM 87.6` 出现在卡片内部左上角，小字号等宽字体。
- 当前时间出现在卡片内部右上角，小字号等宽字体。
- `Memory FM` 是主视觉标题，字号更大，使用艺术 serif/display 字体。
- 不使用粗终端字体。
- Mira 状态放在标题下方，小字号、淡墨色。
- 播放时显示 `Mira · Broadcasting`。
- 暂停时显示 `Mira · Paused`。
- 结束时显示 `Mira · Offline`。
- 直播圆点保留，但改成淡青绿墨点，不使用强霓虹脉冲。

推荐标题字体：

```css
font-family: "Cormorant Garamond", "Noto Serif SC", serif;
```

或：

```css
font-family: "Playfair Display", "Noto Serif SC", serif;
```

## 顶部波形

原来的竖条波形改成“墨山线”。

要求：

- 高度降低，不像栏杆。
- 颜色使用淡墨灰。
- 播放时线条轻微起伏。
- 暂停时线条几乎静止。
- 可以继续用 Canvas，但绘制方式改为连续曲线或低矮细柱。
- 波形只作为“信号在纸上流动”的暗示，不抢标题。

## 节目信息区

当前右侧曲目信息过挤，改成纵向排版：

```txt
Pilot Episode: 02:17
Soft Static — Demo Preview
For the person who stayed awake a little longer than planned.
```

要求：

- `Pilot Episode: 02:17` 是正文主标题。
- 曲目信息在标题下方，淡墨色。
- tagline 更小、更淡。
- 不再使用左右分栏。

## 字幕区

字幕区像纸上的一块浅墨阅读区域。

建议样式：

```txt
背景：rgba(255, 250, 235, 0.55)
边框：淡墨线
圆角：14px
```

要求：

- 去掉明显点阵背景。
- 字体清晰可读。
- 当前句正常深色。
- 未来句淡一点，但仍可读。
- 未来字幕透明度最低约 `0.45`，不能像 disabled。

字幕结构：

```txt
Mira · 0:00
It is 2:17 in the morning.
```

说话人和时间使用小号淡墨色，正文使用深墨色。

## 当前字光晕

这是本次改版的核心新增交互。

实现方式：

- 在字幕面板内新增绝对定位元素：

```html
<div class="word-glow"></div>
```

- 每次 `player:timeupdate` 时：
  - 找到 `.word.current`。
  - 计算它相对字幕面板的位置。
  - 将 `.word-glow` 移动到当前字中心。
  - 光晕宽度根据当前字宽度变化。

视觉建议：

```css
.word-glow {
  position: absolute;
  width: var(--glow-width);
  height: 26px;
  border-radius: 999px;
  background: radial-gradient(
    ellipse,
    rgba(127, 214, 178, 0.42),
    rgba(201, 168, 106, 0.20) 45%,
    transparent 72%
  );
  filter: blur(7px);
  transform: translate3d(var(--x), var(--y), 0);
  transition: transform 180ms ease, width 180ms ease, opacity 180ms ease;
  pointer-events: none;
}
```

当前词本身不要使用绿色方块。它只需要更深一点的墨色和轻微发光，看起来像“光照到了这个字”。

## 底部播放器

播放器改成墨迹进度条。

要求：

- 时间小字在左侧。
- 中间是低矮墨色波形。
- 已播放部分使用深墨。
- 未播放部分使用浅墨。
- 播放按钮为深墨圆形，图标使用宣纸色。
- hover 时可以有轻微墨色扩散阴影。
- 不要太像现代音乐 App 控件。

## 入场动画

入场从科技扫描改为水墨调频。

序列：

1. 背景先出现，像墨色慢慢铺开。
2. 屏幕中央出现小字：`FM 87.6 — listening...`。
3. 小字淡出。
4. 宣纸卡片从雾中浮现，轻微上移并变清晰。
5. 波形出现，状态为 `Ready`。

注意：

- 不自动播放声音。
- 不使用强烈 blur。
- 不做科技扫描感。

## 结束状态

结束状态像一段淡墨落款。

文案：

```txt
Thanks for tuning in.
Memory FM will be back when you need it.
```

要求：

- 文案放在字幕区上方或中间。
- 使用淡墨色。
- `Listen again` 按钮可以像一枚深墨小印，但不要红章。
- 点击后恢复到初始状态，并保留缩短版入场动画。

## 代码修改范围

主要修改：

```txt
index.html
src/styles.css
src/components/transcript.js
src/components/waveform.js
src/main.js
```

新增资源：

```txt
public/assets/ink-landscape.png
```

## 验收标准

改版完成后应满足：

- 第一眼是传统水墨国风，不是霓虹科技风。
- `Memory FM` 有明显艺术标题感。
- `FM 87.6` 出现在卡片左上角。
- 当前词播放时，光晕会跟随当前字移动。
- 字幕未来内容可读，不像 disabled。
- 波形更像墨山线，不像机械栏杆。
- 底部进度条像墨迹，而不是普通播放器条。
- 移动端卡片不溢出。
- 不出现红章、人物、毛笔大字堆砌、卡通国风元素。
- 不自动播放声音。
