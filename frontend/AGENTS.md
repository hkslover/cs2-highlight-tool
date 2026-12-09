# AGENTS.md（前端）

作用域：`frontend/**`。与根级 `AGENTS.md` 同时生效；跨层字段、事件和默认值统一见根文件。本文件补充前端组织、状态消费与交互约束。

## 目录与路由

- `src/app/`：应用壳、导航和路由；`src/features/`：按业务域组织页面、组件和 composables；`src/domains/`：跨页面复用的领域状态与无头业务逻辑（仅 TypeScript，不放 Vue SFC）；`src/shared/`：通用类型、状态、i18n 和工具。
- `src/shared/backend/` 是唯一的强类型 Wails 方法调用适配层，`src/shared/ui/` 放跨 feature 复用的展示组件；业务页面组件放在对应 `src/features/*/components/`。
- `tests/` 包含 Node 原生领域单元测试和 TypeScript 契约检查；不把测试运行时产物提交到仓库。
- 路由入口为 `src/app/router.ts`，使用 hash 模式。导入、片段、制作三步骤为 `/import`、`/clips`、`/produce`；另有 `/edit`、`/settings`。
- `/debug` 是调试工作台路由，仅在品牌点击 10 次激活 debug（`useDebugSettings().debugEnabled`）后可用：导航第五步与 `MainApp.vue` 的步骤映射同步条件渲染，未激活时 hash 直接访问 `/debug` 会被重定向到 `/import`。
- `/import` 是导入方式入口，子路由为 `/import/wanmei`、`/import/5e`、`/import/steam`、`/import/matches`；本地文件选择由入口按钮触发，不增加文件导入子路由。`ImportPage.vue` 通过嵌套 router-view 渲染子页面。
- Steam 官方匹配页（`features/import/pages/SteamImport.vue` + `useSteamImport.ts`）只消费后端 `SteamMatchListResult.status` 状态枚举（不按文案猜状态），列表无分页；手动输入支持分享码或比赛 ID，分享码可导入不在列表中的比赛。`demo_available=false` 的行禁用导入；下载进度复用 `download_progress`（`steam_import_` 前缀），分享码解析出的比赛 ID 由后端事件的 `component_id` 天然携带，页面内联进度与 Topbar 托盘都按该 ID 消费，不需要前端占位认领或串行闸门。
- 比赛页（`features/import/pages/MatchesImport.vue`、`useMatchesImport.ts`、可注入的 `matchImportCore.ts`）消费 `ListMatches` 的 10 条分页结果，显示队伍/比分/赛事/本地时间/胜方；已成功加载的分页由模块级缓存保留，再次进入或翻回已缓存页直接复用缓存不重发请求，仅点击刷新或工作目录切换（`resetMatchesListCacheForWorkspace`）清空缓存重拉。导入请求冻结行内 `match_id/demo_link/url` 并调用 `ImportMatch`，将返回的全部 Demo 路径一次 `demos-selected` 交给共享 Demo 领域，不只导入首个文件。进度只消费匹配 `match_import_<matchID>` 的事件并按 `stage`（`resolving|downloading|extracting`）展示真实阶段；卸载移除订阅并使旧列表/导入成功、错误和 finally 写入失效，不取消工作目录级下载，重入可重新导入缓存。下载/解压错误（含 HLTV 403 验证）保持可见，不误报成功。
- 工作目录初始化与启动向导由应用状态控制，不能擅自改成与后端 mode 冲突的本地阶段。
- 优先使用 `@/` 引用 `src/**`，减少深层相对路径。

## 类型、绑定与 i18n

- 后端调用边界保持为 `window.go.app.App.*`，由 `src/shared/backend/` 的强类型适配层统一访问；保留 `window.go` 尚未加载时的防御逻辑和显式错误，避免静默失败。新增或重构的业务调用不得自定义 `callBackend` 或使用 `any` 绕过契约。
- 手写类型入口为 `src/shared/types/` 与 `src/global.d.ts`；与后端模型保持语义一致，不用本地自定义枚举替代后端状态。
- 不得手工编辑 `wailsjs/**`、`src/auto-imports.d.ts`、`src/components.d.ts`；调整生成源并通过项目生成流程更新。
- Vue API（ref、computed、watch、nextTick、onMounted 等）须在 script setup 中从 `vue` 显式导入，不依赖自动导入的全局声明，避免 Windows 构建 TS2304。
- strict TypeScript 下，模板回调使用具名且显式声明参数类型的函数，或在表达式中显式标注类型，避免 TS7006。
- Node 原生 ESM 直接加载的领域模块，其相对导入须匹配编译后的 `.js` 路径；仅由 Vite 解析的模块可按现有 alias/扩展名规范书写，不为表面一致性机械改动。
- i18n 默认只修改 `src/shared/i18n/zh-CN.json`，不自行生成或修改 `en-US.json`；用户明确要求同步英文时按该要求执行。

## 启动与展示状态

- 启动状态以 `GetStartupState` 加事件流为单一事实来源，持续正确消费 `startup_state_changed`、`download_progress`，保持 `StartupState/ProgressMessage` 与后端一致。
- `workspace_init` 消费工作目录初始化接口；已初始化与否由后端返回，目录合法性由 `ValidateWorkspaceDir` 校验。
- 状态文本、tag、进度及按钮可用性须匹配根文件枚举和 `running/self_update/can_enter_main` 语义；只在 checking/downloading/installing 等活跃状态展示进度条。
- `self_update` 归一化逻辑须可解释且兼容后端状态；改变状态展示时同步文档和验证步骤。
- HLAE 版本通道下拉框只消费后端下发的 `channel/channels[]`，至少两个通道时展示在版本信息行右侧，高度与该行文字一致以保持各卡片等高（已下载以本地磁盘图标标识，不用与选中标记冲突的对号；通道备注与下载状态只在悬浮选项时提示）；`running` 或 HLAE 处于 checking/downloading/installing 时禁用，切换调用 `SelectHLAEChannel`，不在前端推断已下载状态或本地回退。
- 广告支持 `main_steps_top_banner`（主流程顶部横幅）与 `main_entry_popup`（进入主界面时的纯图弹窗），均为纯图卡片：整块图片即点击目标，不渲染任何文本层、不使用 `v-html`（`rich_html` 不再进入前端契约，也无净化流程）。顶部横幅槽位高度固定 `113px`：最小窗口下素材盒为 `890×111`（约 `8:1`，同 728×90 Leaderboard 家族），广告主规格为 2 倍图 `1780×222`；窗口宽高比与素材比例的差异由「模糊背景（`cover`+`blur`）+ 前景原图（`contain`）」双层渲染吸收，不得改回用 `cover` 裁切主图。弹窗广告在进入主界面时弹出，图片等比自适应且保留右上角关闭按钮，关闭后会话内不再重复弹出。点击均走外部浏览器，图片加载失败按广告失败处理并移除该条。窗口下限 `920×680`，布局按此下限设计，不在导入方式卡片区混入广告入口。
- gameinfo 健康状态以 `GetGameInfoHealth` / `RepairGameInfo` 为来源，不自行读文件或推断状态。

## 片段与制作

- `src/domains/clip-selection/` 维护普通片段选择、筛选器和整局 POV 的独立状态；`src/domains/demo/` 维护 Demo 列表/解析状态，页面组件不得把整局 POV 塞回 Demo 元数据列表。
- `src/domains/production/` 先建立事件订阅再读取初始快照，并按 `updated_at_ms` 与来源优先级合并；事件不能被延迟快照回滚。初始化/重试/销毁必须沿用其生命周期 API。
- `src/domains/settings/` 是跨设置入口共享的草稿与确认状态，保存防抖、`flush` 和 `dispose` 必须等待在途读写；读取失败不得把前端占位默认值写回后端。工作目录切换进入 `workspace_init` 时调用 `resetForWorkspace`，离开该阶段后由 `init` 读取新工作目录；旧 generation 的在途读写不得回写当前状态。
- `src/domains/edit/` 管理剪辑序列和合成进度；应用生命周期使用 `init`/`dispose` 管理订阅，编辑路由卸载不得销毁共享 domain，保证在途导出跨路由完成；旧 epoch 的导出完成或事件不得污染新实例。对方视角快节奏剪辑由 `fastEdit.ts` 提供无头纯函数，开关默认关闭；只处理带完整录制标记的 victim take，按用户序列中相邻且同 Demo/回合/击杀者分组，缺标记素材保持整段，无法满足裁后时长或过长转场时保持整段/硬切。工作区切换须清理序列、开关和 duration 缓存，导出期间冻结请求并禁用编辑。
- ClipSettings 的允许值、默认值、命令开关语义遵循根文件“设置与插件计划”；前端不得自行决定编码能力或绕过后端归一化。编码器自动探测完成后展示后端返回的 `effective_video_preset/effective_video_encoder`，但提交时仍保留 `video_preset=auto` 用户策略，不把只读结果写回草稿。
- “隐藏聊天信息”使用共享设置字段 `hide_chat_messages`，默认开启，设置页与片段设置入口共用可搜索开关和草稿保存流程；后端返回的显式关闭值优先于前端默认值。
- “启用工具水印”使用共享设置字段 `brand_enabled`，默认开启，设置页通过可搜索开关持久化到正式设置；调试工作台的会话级 `brand_enabled` 暂不跟随该正式设置，仍保留各自默认状态。
- “闪光弱化强度”使用共享设置字段 `noflash_strength`（HLAE `mirv_noflash` 强度 `0–1`，`0` 表示不写入命令）：设置页在可搜索设置列表中用百分比滑动条呈现（`settings-schema.ts` 的 `slider` 条目，0–100%、5% 步进），换算只发生在展示层（`sliderPercentToStrength`/`strengthToSliderPercent`），提交给后端的仍是 0–1 强度；命令文本、归一化与启用判定由后端决定，前端不拼命令、不设默认强度。
- “仅显示当前视角下的击杀信息”使用共享设置字段 `pov_kill_feed_only`，与 `block_kill_feed` 在设置页互斥（开启一个会关闭另一个），但互斥只是 UI 约束：过滤命令、逐 pass 时序与 block 优先级均由后端决定，前端不拼 `mirv_deathmsg` 命令。
- “运动模糊”使用共享设置字段 `motion_blur_enabled`（默认 false）：设置页与调试页只提供开关，不拼 sampler 命令、不自行计算采集帧率；提示文案只说明拖影效果与录制耗时增加，不展示采集率或耗时倍数。调试手动录制请求必须携带草稿的 `motion_blur_enabled`，与录制初始化预览保持一致。
- 精确 SteamID 使用 `steam_id_text` 或对应字符串字段；不得将 number 形式的 `steam_id` 作为请求值。
- 主视角/对方视角通过 `primary_view` 映射，复用 `src/shared/clip-views.ts`；死亡模式的主视角是 victim，录制角色仍是 killer/victim。
- 整局 POV 是 Demo 级独立状态，不伪装成普通击杀片段。请求通过 `full_round_pov.player_steam_id` 传递，普通片段通过 `selected_items[]` 传递；victim-only 项传 `include_killer=false`。
- `PreviewFullRoundPOV` 的 segments 为空时显示空态并阻止生成，不能为零击杀玩家伪造可录制回合。
- 制作状态消费对应快照和事件，名称见根文件；历史 `history_type/source_label` 保持向后兼容，缺省按 `produce_clip` 处理。普通击杀片段的完成状态按 Demo、kill ID、明确 killer/victim 角色和实际 spec mode 区分；仅成功 `produce_clip` 历史参与，整局 POV、编辑历史和未知视角不阻断补录，待制作投影不得改写原选择。
- 制作按钮、设置页清理按钮使用 `src/shared/state/useWorkActivity.ts` 和 `GetWorkActivity` 的状态；未加载或查询失败时禁用。制作忙碌包含收尾，不能仅看录制是否结束。
- 顶部下载托盘由 `src/domains/downloads/`（全局任务表）+ `src/app/components/DownloadTray.vue` 构成，按钮常驻 Topbar（无任务时点开显示空状态与提示，角标仍只计传输中行），只消费带导入前缀（`wanmei_import_`、`fivee_import_`、`steam_import_`、`match_import_`）的 `download_progress` 事件，并按后端给出的 `component_id` 建行/更新/收口；启动组件（`hlae`/`plugin`/`ffmpeg`/`cs2`/`self_update`）进度仍归启动向导，不进入托盘。`AppShell` 是唯一的事件入口并按 `isDemoDownloadComponentId` 分流（导入事件进托盘后直接结束，不再写入启动向导的 `progressMap`），页面级 composable 的订阅只服务页内内联进度，因此离开导入页后托盘仍继续显示下载。后端为每次真实尝试在协调闭包内统一发开始事件（`active=true`）与 `finished` 终态事件（`error` 非空为失败，保留错误文案），缓存命中亦然；Steam 查址是逐调用方阶段，其开始/终态带独立 `request_id` 并只写该调用方自己的行（成功即删除交接、失败保留错误），共享下载行由协调任务独占开始/终态，后加入者的 `preparing` 不得回退在跑进度。普通 `active=false` 脉冲只表示字节传输结束（转解压/提交），不标记完成。前端不预登记任务、不推导比赛 ID 来绑定事件：共享行开始事件使已终结行复活为新尝试并刷新计时，终态行忽略迟到停脉冲与无新开始的重复终态，未知 ID 的孤脉冲不建行。页内内联进度仍用前端归一化（`fiveeMatchID.ts`/`wanmeiMatchID.ts`，须与 `internal/fivee/client.go:extractMatchID`、`internal/wanmei/client.go:ExtractNumericMatchID` 一致，含百分号解码与 basename 优先），但托盘不依赖该归一化。阶段与百分比是否可用相互独立：活跃事件即使没有显式 `stage`、没有 `Content-Length`，也展示「下载中」，由 `indeterminate` 决定进度条样式；`resolving` 才映射为「准备中」。Topbar 角标与摘要的「N 个下载中」只统计 `downloading` 阶段行（`summary.transferring`/`transferringCount`），准备中/解压/收尾行保留各自阶段文案、无传输时摘要显示「N 个处理中」。工作目录切换进入 `workspace_init` 时调用 `resetDownloadsForWorkspace` 清空任务表（无序号/句柄可复用，后端也不再向已关闭工作目录发进度）。
- debug DLL override 仅在 debug 设置组展示，以 Get/Pick/Clear 接口返回值为事实来源，不写前端持久化状态；`debug.keep_intermediate_files` 仅随本次批量启动请求传递。
- 剪辑通过 `ProbeClipDuration` / `ConcatEditClips` 和 `compose_progress` 协作；不得继续使用源码已移除的工程保存、素材自动匹配等接口。
- 前端本地事件复用 `src/shared/events.ts` 常量；不要与后端 Wails 事件混淆。订阅与组件/composable 生命周期配对清理。

## 调试工作台

- `/debug` 是调试会话页面，只在品牌点击 10 次激活 debug 后可用；进入/离开不改变正式设置，也不关闭调试游戏。
- 会话状态由 `src/domains/debug/` 持有：先订阅 `debug_session_state_changed` 再读 `GetDebugSessionState`，按 `updated_at_ms` 与事件/快照优先级合并，事件不得被延迟快照回滚；工作目录切换调用 `resetDebugSessionForWorkspace` 清空本地草稿与旧结果。`launch`/`stop` 以 generation 守卫状态、错误与 loading 写入，迟到的成功或失败响应返回 `null` 且不得回写新工作目录；插件连接变化由后端重发 `debug_session_state_changed`，前端不另订阅 `produce_ws_state_changed`。
- 启动选项草稿从已确认设置初始化，操作只调用 `LaunchDebugGame`/`StopDebugGame`，不调用 `SaveClipSettings`。“启动插件”是布尔开关，直接映射 `inject_plugin`；`status` 为 `idle|starting|running|stopping|failed`，进程启动、插件连接与 `plugin_ready` 分开展示；`plugin_ready` 只来自后端握手结果，不得把已连接当作就绪。插件标签按后端 `plugin_state`（`disabled|waiting_connection|waiting_ready|ready|error`）映射文字与颜色，不按 `plugin_message` 文案猜状态，`plugin_message` 仅作排障详情。
- 启动卡片支持可编辑的 CS2 启动参数（`launch_arguments`，不含 HLAE 自身参数，单行文本框、可恢复默认）与每行一条的启动后指令（`startup_commands[]`，保留分号/引号、忽略空行）。二者草稿由 `debugSessionStore.ts` 保存，跨路由保留、切换工作目录清空；游戏活跃时锁定。未启用插件时禁用指令框并发送空列表，后端仍拒绝绕过 UI 的无插件非空指令。启动卡片不再有分辨率下拉：渲染分辨率由启动参数自带（默认 `-w 1280 -h 960`），`parseLaunchResolutionFromArguments` 按双引号与反斜杠边界解析 `-w/-h`（不把引号内的命令文本当参数）得到录制 profile 并同步到 `settingsDraft.launch_resolution` 供命令预览；后端 `normalizeDebugLaunchRequest` 用同一规则重新推导 `launch_resolution`（客户端字段被忽略），调试启动不再追加 `-w/-h`。自动执行完全由后端等待握手后触发一次，不由页面 watch/挂载发送；会话卡展示 `startup_command_result` 回执或错误。启动参数与指令输入框不提供提示文案（`launch_arguments_hint`/`startup_commands_hint` 已移除，指令框 placeholder 为空）。
- 启动后 `inject_plugin`、POV HUD、标识水印（`brand_enabled`）只锁定不可编辑，不显示“重启后生效”标签；启动卡片不再有 POV 雷达开关，页面构造 `DebugLaunchRequest` 时固定发送 `pov_radar_enabled=false`，雷达改由运行时控制台快捷指令控制，与 POV HUD 独立。未启用插件显示“未启用插件”，不是连接失败。
- `src/domains/debug/` 另维护独立的调试设置草稿（`debugSettingsCore.ts`/`debugSettingsStore.ts`）：只在 `GetClipSettings` 成功读取后初始化，读取失败只显示错误且不写回占位值；“从正式设置重新加载”才强制重新读取并替换草稿，页面因路由切换重新挂载时不得重读覆盖会话草稿；草稿修改只防抖刷新 `GetDebugConsolePlan` 的命令预览，绝不触发 settings 保存防抖或 `SaveClipSettings`。启动卡片与播放命令都不再维护草稿雷达状态：播放请求携带空快捷指令列表，不得用隐藏草稿值覆盖用户刚发送的雷达或其他运行时命令；雷达实际状态不另存前端，也不由自定义命令反推。显式“应用”使用独立入口 `applyDebugPlan`：先取消未触发的预览防抖，等待期间的草稿编辑只延后预览，后台预览不得让应用请求变成过期结果；显式请求（应用与重载）串行执行，应用期间禁用重载、重载期间禁用应用，后到的显式请求不得抢占等待中的计划。画面/声音不再有独立运行时开关行或“正式工作流专用项”展示区，全部操作进入“控制台命令”卡片的快捷指令；录制配置组的 FPS/质量/preset 构成录制初始化预览，可展开/收起“命令”折叠区查看完整 `recording` 命令并可按 `recording` 发送，输出目录显示后端返回的受管控目录；工作目录切换调用 `resetDebugSettingsForWorkspace` 清空草稿。
- 启动/停止按钮、忙碌态和错误来自会话 domain。Demo 播放目标由调试页自持的 `debugDemoKey` 决定（选项用 Demo 稳定 `key`、同名文件用父目录区分），与导入页/片段页选择互不影响，随工作目录重置清空；空列表或无选择时禁用播放。播放按钮调用 `playDebugDemo`（`PlayDebugDemo`），只在 `status=running && plugin_ready && !recordingBusy` 时可用，点击才冻结路径（播放请求携带空快捷指令列表，不得用隐藏草稿值覆盖运行时命令）；切换下拉不发送命令，也不得把旧 Demo 的播放观测伪装成新选择已播放。页面分别展示播放回执（`lastPlayResult`，文案“播放命令已执行”）与后端观测的实际播放状态（`sessionState.demo_path/demo_playing/demo_paused`），不得用回执冒充播放中。文件路径旁的按钮调用 `OpenDemoInFolder`，只在真实路径仍位于受管控 `demo` 根内的 `.dem` 上打开其父目录（链接越界、缺失文件均拒绝并显示可见错误）。
- 手动录制卡复用会话 domain 的录制状态：开始按钮在 `status=running`、`plugin_ready`、实际 `demo_playing`、无 `demo_play_pending` 且没有活跃段时可用，请求携带草稿的 `record_fps/record_quality/video_preset` 与 `keepProduceIntermediates`，由 `startDebugRecording` 调用 `StartDebugRecording`；停止按钮只在活跃段为 `starting|recording` 时可用，调用 `stopDebugRecording` 并快速返回，不得等待 ffmpeg。段状态、错误、源/最终路径与列表只以后端 `DebugSessionState.recording/recordings` 为事实来源，前端不维护第二份列表；合并失败显示错误并保留“重试合并”（`retryDebugRecordingMerge` → `RetryDebugRecordingMerge`，在任何其他活跃录制/合并期间禁用），定位按钮调用 `openDebugRecordingInFolder` → `OpenDebugRecordingInFolder`。有活跃录制/合并时禁用开始、切换 Demo 与录制配置应用，普通画面/声音命令仍可发送。
- 暂停/继续合并为一个按钮：`demo_paused` 为假时显示“暂停”（warning），为真时显示“继续”（success）；启用条件由 `canToggleDemoPause` 统一判定：运行、`plugin_ready`、`commandInFlight`/`playRequestInFlight`/`demo_play_pending` 均为假、且实际 `demo_playing`；处理函数还要在点击时再检查一次准入。`demo_play_pending` 从播放发送前登记直到引擎确认目标 Demo，此窗口内播放及暂停/继续均禁用并可用 hint 说明；成功回执不重新置位，确认超时由后端主动推送解除等待及可见错误，不依赖页面轮询，不把“命令已执行”当成目标加载完成。发送期间禁用防连点，命令由 `debugPauseCommand(demo_paused)` 选出并复用 `sendDebugConsoleCommand` 发送 `demo_pause`/`demo_resume`，不另建请求 DTO；回执只表示命令已执行，不直接翻转暂停事实，失败/超时保留原观测状态并显示错误。
- 快捷指令与自定义命令合并在“控制台命令”卡片：`src/domains/debug/debugQuickCommands.ts` 把后端计划转换为可搜索、按画面/声音分组的快捷指令（命令只来自 `settings[].on/off/commands`，缺失计划或空命令不生成选项）；选择只把命令填入共用可编辑输入框，覆盖原内容、不自动发送、不改草稿、不写正式设置，手改后取消选中、再次选择同项可恢复。多条命令按顺序以分号连接成一个完整命令字符串，发送按钮统一调用 `sendDebugConsoleCommand`（`SendDebugConsoleCommand`），只在 `status=running && plugin_ready` 时可用；自定义输入整体作为一个命令元素发送，保留分号与引号，不由前端做白名单。预览刷新、重载、工作目录切换与路由重挂载不得覆盖正在编辑的命令。`sending`、请求错误与最近一次 `lastCommandResult` 由会话 domain 持有，`failed` 回执是结果不是抛错；工作目录切换清空最近结果。
- Debug 页根容器局部启用文字选择（`user-select: text`）以支持复制标题、标签、状态、路径、命令、错误与结果文字；这是对全局 `user-select: none` 的页面级例外，不得推广到其他业务页面；全局 `dragstart` 阻止原生拖拽，但选中与 Ctrl/Cmd+C 仍可用。

## 验证与维护

- 前端代码改动执行 `cd frontend && npm run build`；领域状态或后端适配层改动同时执行 `cd frontend && npm test`；前后端契约变更还须执行 `go test ./...`。
- `npm test` 目前主要覆盖可注入 runtime 的领域 core/helper、适配层和类型契约；未覆盖真实 `productionStore`/`EventsOn` wrapper、Vue 页面/路由交互或 selection-state/materials 的完整页面链路，不能把它们当作已验证项。
- 状态或按钮策略改动，核对相关路径：工作目录初始化 → 自动启动检查 → 组件状态变化 → 重试/导入按钮 → 进入主页面。
- 路由或视图改动，核对三步骤导航、导入子页返回、受影响的剪辑/设置入口；制作或清理按钮改动，核对忙碌、未加载和查询失败状态。
- 无法在当前环境完成 UI 或 Windows 实机核对时，明确记录未验证项；不以构建通过代替交互验证。
- 新增/重命名契约、状态映射或目录职责时同步根文件和适用的子规则；仅文档改动按根文件的文档检查执行。
