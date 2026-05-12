# Claudio FM 音乐 Agent 全流程编排重构设计

日期：2026-05-12

## 目标

把 Claudio FM 的音乐能力从“会输出回复和动作的聊天控制器”升级成“真正的音乐 Agent”。

新系统必须具备以下能力：

- 能识别不同类型的音乐请求，而不是把所有请求都压成 `reply + actions`
- 能维护独立的音乐会话状态，支持连续纠偏、续播、协商和节目式播放
- 能先做内部判断和工具执行，再生成对用户可见的话术
- 能在查歌、候选协商、插队、续播、失败恢复之间做稳定编排
- 迁移期内尽量兼容现有前端和 HTTP 接口，避免一次性推倒全部交互层

## 设计原则

- Agent 优先于 Controller：内部先做决策和执行，最终回复只是结果表达
- 工具事实优先于模型想象：模型不能假装已经搜到或已经播放成功
- 音乐状态独立于普通聊天历史：聊天是归档，音乐会话是工作内存
- 简单请求走短链路，复杂请求走多步编排
- 只有存在歧义时才打断用户确认，默认自动完成
- 电台感来自持续状态和过渡编排，不来自堆砌提示词

## 现状问题

当前系统已经具备基础能力：

- `server/internal/brain/openai.go` 可以生成 `PlanChat` 和 `PlanMusicQueue`
- `server/internal/planner/planner.go` 能把 chat 动作和 music queue 串起来
- `server/internal/state` 已有 conversation memory 和 queue state
- 前端已能消费 `reply`、`actions`、候选列表和 queue 接口

但当前方案仍有明显限制：

- 音乐意图识别粗糙，点歌、氛围、纠偏、续播常被压成同类动作
- 反馈闭环弱，像“太吵了”“继续这个感觉”“第二个版本”缺少稳定承接
- DJ 人格主要停留在 prompt 层，执行顺序仍接近“先说后赌工具成功”
- queue 更像推荐结果缓存，不像持续运转的节目编排状态
- 无独立音乐会话工作内存，导致每轮都像重新理解一次

## 总体方案

采用全流程编排型音乐 Agent。

新增一个统一入口 `RunMusicAgent`，取代当前“单次模型调用直接返回 `reply + actions`”的主路径。这个入口在每轮消息中按固定阶段推进：

1. `Interpret`
识别本轮音乐任务与交互模式。

2. `Plan`
生成有限步骤的内部执行计划。

3. `Execute Tools`
读取状态、查歌、补全播放信息、更新队列、写入会话状态。

4. `Reconcile`
根据真实工具结果修正计划，处理多版本、空结果、冲突约束和失败恢复。

5. `Narrate`
基于已经确认的执行结果生成 DJ 式用户回复。

该架构的关键差异是：用户可见回复必须晚于工具执行结果，不能再由模型单独假设执行成功。

## 核心组件

### 1. Music Agent Orchestrator

位置建议：`server/internal/musicagent/orchestrator.go`

职责：

- 接收 profile、memory、当前音乐状态、用户消息、当前时间
- 组织完整的 agent 生命周期
- 为简单请求选择短链路，为复杂请求选择多步链路
- 汇总最终的执行结果、状态变更和用户可见响应

### 2. Intent Interpreter

位置建议：`server/internal/musicagent/interpreter.go`

职责：

- 识别消息主意图和置信度
- 区分纯聊天和音乐控制任务
- 判断是否需要搜索、是否需要候选协商、是否需要读取当前 queue

首批显式支持的 `intent`：

- `play_named_song`
- `recommend_by_mood`
- `recommend_by_scene`
- `refine_current_music`
- `continue_current_flow`
- `switch_mode`
- `pause_or_resume`
- `choose_candidate`
- `ordinary_chat`

### 3. Session State Store

位置建议：`server/internal/musicagent/state.go`

职责：

- 持久化音乐会话工作内存
- 保存当前 mission、约束、队列关联、待确认决策和最近反馈
- 提供读取、更新、清理过期状态的接口

### 4. Decision Planner

位置建议：`server/internal/musicagent/planner.go`

职责：

- 基于解释结果和当前状态生成内部 `toolPlan`
- 决定应该直接播歌、给候选、调整 queue、只记录偏好、还是只回复
- 选择失败恢复策略和是否需要用户确认

### 5. Tool Executor

位置建议：`server/internal/musicagent/executor.go`

职责：

- 调用 QQ 搜索和播放链接补全
- 读取和修改 music queue
- 写入音乐会话状态
- 将真实工具结果结构化返回给 orchestrator

### 6. DJ Narrator

位置建议：`server/internal/musicagent/narrator.go`

职责：

- 把确认后的动作和结果写成自然的 DJ 回复
- 根据行为模式选择确认、协商、续播、失败恢复等话术模板
- 避免系统感和命令执行感

## 音乐会话状态模型

新增 `MusicSessionState`，与普通 `ConversationDay` 分离。

建议字段：

```go
type MusicSessionState struct {
    CurrentMission      string
    ActiveConstraints   []MusicConstraint
    InteractionMode     string
    CurrentQueueID      string
    CurrentQueueSlot    string
    CurrentTrack        contracts.StaticTrack
    RecentAccepted      []TrackFeedback
    RecentRejected      []TrackFeedback
    OpenDecision        *PendingDecision
    LastBehaviorMode    string
    LastAgentTurnAt     string
    UpdatedAt           string
}
```

辅助结构建议：

- `MusicConstraint`
  - `type`
  - `value`
  - `source`
  - `expiresAt`
- `TrackFeedback`
  - `track`
  - `verdict`
  - `reason`
  - `at`
- `PendingDecision`
  - `kind`
  - `prompt`
  - `options`
  - `createdAt`

该状态用于承接：

- “太吵了”“还是太飘”这类纠偏
- “继续这个感觉”“顺着放”这类延续任务
- “第二个版本”这类候选选择
- 电台连续播放期间的 mission 持续存在

`CurrentQueueID` 在首版可以是逻辑标识，不要求先引入全新的 queue 表结构；可以先基于当前 queue 的生成时间和 slot 组合得到稳定 ID，后续再升级为显式主键。

## 内部决策模型

新增 `MusicDecision`，作为 Agent 的中间层，而不是直接面向前端。

```go
type MusicDecision struct {
    Intent           string
    BehaviorMode     string
    Mission          string
    Constraints      []MusicConstraint
    ToolPlan         []ToolStep
    NeedsChoice      bool
    FallbackStrategy string
}
```

`BehaviorMode` 首批建议包含：

- `named_song_fulfillment`
- `mood_recommendation`
- `corrective_feedback`
- `continuation`
- `candidate_negotiation`
- `dj_broadcast`
- `soft_failure_recovery`
- `chat_only`

`ToolStep` 首批建议包含：

- `read_session_state`
- `read_current_queue`
- `search_tracks`
- `resolve_play_url`
- `insert_track`
- `refresh_queue`
- `update_constraints`
- `open_candidate_decision`
- `clear_open_decision`
- `persist_session_state`
- `generate_narration`

## 编排流程

### 短链路

适用场景：

- 暂停、继续、重播
- 明确的模式切换
- 无歧义的简单点歌

流程：

`Interpret -> Plan -> Execute -> Narrate`

这类请求通常不需要候选协商，也不需要复杂 queue 重排。

### 长链路

适用场景：

- 情绪/场景推荐
- 连续纠偏
- 延续当前气氛
- 多版本选择
- 队列重排

流程：

`Interpret -> Read Session/Queue -> Plan -> Search/Resolve -> Reconcile -> Persist State -> Narrate`

### 每轮执行边界

为了控制延迟和复杂度，首版增加两条硬限制：

- 每轮最多一次外部搜索批次
- 每轮最多进入一次候选协商状态

这样可以避免 agent 在单轮内无限扩展。

## 用户可见行为规范

### Named Song Fulfillment

- 搜到单一可播结果：直接播放并简短确认
- 搜到多个合理版本：进入 `candidate_negotiation`
- 搜不到：进入 `soft_failure_recovery`，给相近替代

### Mood And Scene Recommendation

- 将 mood、场景、时间、精力理解成组合约束
- 输出可为单首起始歌或短队列，而不是固定只能给一首
- 夜间、工作、散步、提神等任务可映射到不同 queue policy

### Corrective Feedback

- 不把“太吵了”“换个更清醒的”当成全新请求
- 保持当前 mission，更新 `ActiveConstraints`
- 下一步基于已有上下文继续修正

### Continuation

- “继续”“再来一首”“顺着放”必须使用当前 track、queue 和 mission
- 优先生成延续性决策，而不是回退到泛化推荐

### Candidate Negotiation

- 用简短选择提示，不做长篇解释
- 建立 `OpenDecision`
- 支持后续用“第二个”“第一个版本”承接

### DJ Broadcast

- 允许短引子、过渡句和节目段落感
- 每首歌都解释会显得过度，首版仅在切换段落或新 mission 开始时加轻量过渡

### Soft Failure Recovery

- 找不到歌时优先给替代方案
- 链接补全失败时不打断当前播放
- 当前动作无法执行时保留现状并说明下一步选择

## 数据契约

### 新增内部结果结构

```go
type MusicAgentRunResult struct {
    SessionState MusicSessionState
    Decision     MusicDecision
    Effects      []AgentEffect
    Response     MusicAgentResponse
    Debug        *AgentDebug
}
```

### 新增前端可见结构

```go
type MusicAgentResponse struct {
    Reply        string
    Actions      []contracts.ChatAction
    Options      []contracts.StaticTrack
    Queue        *contracts.MusicQueue
    CurrentTrack *contracts.StaticTrack
    Mode         string
}
```

### 兼容策略

迁移期内，`/chat` 仍返回当前 `contracts.ChatResponse` 形状，但由新 Agent 结果投影生成：

- `Reply` 取自 `MusicAgentResponse.Reply`
- `Actions` 取自投影后的执行结果
- `Episode` 继续沿用现有生成逻辑，直到后续单独重构 broadcast 层

必要时可新增内部专用结构，但首版不要求前端一次性消费全部新增字段。

## 存储设计

首版固定新增独立存储文件：

- `server/data/music_agent_state.json`

后续如果进入多用户场景，再拆分为：

- `server/data/music-agent/<user-id>.json`

不建议：

- 把工作内存混进 `ConversationDay`
- 把音乐会话塞进现有 `Snapshot.Messages`
- 继续只靠前端临时状态保存协商过程

## 与现有模块的关系

### 保留

- `server/internal/music/qq.go` 继续作为主要音乐搜索与播放链接工具
- `server/internal/state/conversation.go` 继续提供长期记忆上下文
- `server/internal/state/store.go` 中的 queue 能力可以暂时复用
- `frontend/src/services/brainActions.js` 迁移期继续消费投影后的 actions

### 需要重构或替换

- `server/internal/brain/openai.go` 中以 `PlanChat` 为主的单次控制模式
- `server/internal/planner/planner.go` 中 chat 与 music queue 的混合决策路径
- 仅靠 `recommend_song` 表达所有音乐意图的方式

## 迁移计划

### Phase 1：引入新 Agent 内核，保持外部兼容

- 新增 `musicagent` 包
- 在 planner 中把 chat 主路径切到 `RunMusicAgent`
- 仍向前端返回旧 `ChatResponse`
- 保持现有 `music/queue` API 可用

### Phase 2：前端消费 Agent 新能力

- 前端开始识别 `options`
- 候选协商使用 `OpenDecision` 驱动，而不是临时拼装
- queue 更新和当前曲目切换改为消费更明确的 agent 结果

### Phase 3：弱化旧 action-only 逻辑

- 把简单动作解析降为 fallback
- 由 `MusicDecision + MusicSessionState` 成为主要决策依据
- 为后续 broadcast narrator 和语音 DJ 扩展留出接口

## 错误处理

- 搜索失败：不清空当前 mission，进入恢复路径
- 播放链接失败：不覆盖当前播放状态
- 多版本冲突：优先进入候选协商，不硬选
- 状态损坏或缺失：回退到空会话状态，保证主链路可运行
- 模型输出不完整：通过显式 schema 和默认值收束到安全决策

## 测试策略

### 1. 意图识别测试

验证不同消息会进入正确 `intent` 和 `behaviorMode`。

重点覆盖：

- 点名歌曲
- 情绪推荐
- 连续纠偏
- 继续当前感觉
- 候选选择

### 2. 编排测试

验证复杂请求的工具步骤顺序正确，且不会跳过必要的状态读取和修正。

### 3. 状态演进测试

验证以下多轮流程：

- “放《晴天》” -> “第二个版本”
- “太吵了” -> “继续这个感觉”
- “不要中文” -> “再来一首”

### 4. 兼容测试

验证迁移期内：

- `/chat` 仍可被前端现有调用消费
- `music queue` 接口不回归
- 原有简单动作仍可执行

### 5. 失败恢复测试

验证：

- 搜不到歌
- 搜到多版本
- 补全播放链接失败
- 状态文件缺失或损坏

## 非目标

- 首版不接入多轮自主循环或无限工具调用
- 首版不做多用户隔离设计
- 首版不重写前端全部音乐 UI
- 首版不引入新的外部音乐源
- 首版不把语音 DJ 播报和音乐 Agent 强耦合

## 成功标准

当以下体验稳定出现时，重构视为成功：

- 用户点名歌曲时，系统优先完成请求而不是泛化推荐
- 用户说“太吵了”“继续这个感觉”“第二个版本”时，系统能连续承接
- 复杂音乐请求的回复建立在真实工具结果之上，不再假设执行成功
- queue 不再只是推荐缓存，而成为可持续调整的播放工作区
- 前端在迁移期内仍可工作，且新能力可逐步放出
