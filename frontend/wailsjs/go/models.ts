export namespace app {
	
	export class ClipActionSettings {
	    enable_voice_indices: boolean;
	    voice_indices_value: number;
	    enable_voice_indices_h: boolean;
	    voice_indices_h_value: number;
	
	    static createFrom(source: any = {}) {
	        return new ClipActionSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enable_voice_indices = source["enable_voice_indices"];
	        this.voice_indices_value = source["voice_indices_value"];
	        this.enable_voice_indices_h = source["enable_voice_indices_h"];
	        this.voice_indices_h_value = source["voice_indices_h_value"];
	    }
	}
	export class ClipItemOverrides {
	    killer_pre_seconds?: number;
	    killer_post_seconds?: number;
	    victim_pre_seconds?: number;
	    victim_post_seconds?: number;
	    enable_voice?: boolean;
	    enable_spec_show_xray_zero?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ClipItemOverrides(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.killer_pre_seconds = source["killer_pre_seconds"];
	        this.killer_post_seconds = source["killer_post_seconds"];
	        this.victim_pre_seconds = source["victim_pre_seconds"];
	        this.victim_post_seconds = source["victim_post_seconds"];
	        this.enable_voice = source["enable_voice"];
	        this.enable_spec_show_xray_zero = source["enable_spec_show_xray_zero"];
	    }
	}
	export class ClipSettings {
	    killer_pre_seconds: number;
	    killer_post_seconds: number;
	    victim_pre_seconds: number;
	    victim_post_seconds: number;
	    auto_add_victim_view: boolean;
	    enable_voice: boolean;
	    record_fps: number;
	    record_quality: string;
	    motion_blur_enabled: boolean;
	    edit_fps: number;
	    edit_quality: string;
	    video_preset: string;
	    effective_video_preset?: string;
	    effective_video_encoder?: string;
	    effective_video_status?: string;
	    launch_resolution: string;
	    record_output_dir: string;
	    enable_spec_show_xray_zero: boolean;
	    hide_all_ui: boolean;
	    hide_player_avatars: boolean;
	    hide_chat_messages: boolean;
	    use_shoulder_camera: boolean;
	    brand_enabled: boolean;
	    pov_hud_enabled: boolean;
	    hlae_pov_enabled: boolean;
	    pov_radar_enabled: boolean;
	    sky_blackout: boolean;
	    disable_clouds: boolean;
	    left_hand_viewmodel: boolean;
	    disable_projectile_glow: boolean;
	    kill_feed_lifetime: number;
	    pov_kill_feed_only: boolean;
	    block_kill_feed: boolean;
	    noflash_strength: number;
	    effective_motion_blur_capture_fps?: number;
	
	    static createFrom(source: any = {}) {
	        return new ClipSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.killer_pre_seconds = source["killer_pre_seconds"];
	        this.killer_post_seconds = source["killer_post_seconds"];
	        this.victim_pre_seconds = source["victim_pre_seconds"];
	        this.victim_post_seconds = source["victim_post_seconds"];
	        this.auto_add_victim_view = source["auto_add_victim_view"];
	        this.enable_voice = source["enable_voice"];
	        this.record_fps = source["record_fps"];
	        this.record_quality = source["record_quality"];
	        this.motion_blur_enabled = source["motion_blur_enabled"];
	        this.edit_fps = source["edit_fps"];
	        this.edit_quality = source["edit_quality"];
	        this.video_preset = source["video_preset"];
	        this.effective_video_preset = source["effective_video_preset"];
	        this.effective_video_encoder = source["effective_video_encoder"];
	        this.effective_video_status = source["effective_video_status"];
	        this.launch_resolution = source["launch_resolution"];
	        this.record_output_dir = source["record_output_dir"];
	        this.enable_spec_show_xray_zero = source["enable_spec_show_xray_zero"];
	        this.hide_all_ui = source["hide_all_ui"];
	        this.hide_player_avatars = source["hide_player_avatars"];
	        this.hide_chat_messages = source["hide_chat_messages"];
	        this.use_shoulder_camera = source["use_shoulder_camera"];
	        this.brand_enabled = source["brand_enabled"];
	        this.pov_hud_enabled = source["pov_hud_enabled"];
	        this.hlae_pov_enabled = source["hlae_pov_enabled"];
	        this.pov_radar_enabled = source["pov_radar_enabled"];
	        this.sky_blackout = source["sky_blackout"];
	        this.disable_clouds = source["disable_clouds"];
	        this.left_hand_viewmodel = source["left_hand_viewmodel"];
	        this.disable_projectile_glow = source["disable_projectile_glow"];
	        this.kill_feed_lifetime = source["kill_feed_lifetime"];
	        this.pov_kill_feed_only = source["pov_kill_feed_only"];
	        this.block_kill_feed = source["block_kill_feed"];
	        this.noflash_strength = source["noflash_strength"];
	        this.effective_motion_blur_capture_fps = source["effective_motion_blur_capture_fps"];
	    }
	}
	export class DebugCommandRequest {
	    commands: string[];
	
	    static createFrom(source: any = {}) {
	        return new DebugCommandRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.commands = source["commands"];
	    }
	}
	export class DebugCommandResponse {
	    request_id: string;
	    status: string;
	    error?: string;
	    commands: string[];
	
	    static createFrom(source: any = {}) {
	        return new DebugCommandResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.request_id = source["request_id"];
	        this.status = source["status"];
	        this.error = source["error"];
	        this.commands = source["commands"];
	    }
	}
	export class DebugSettingPlan {
	    key: string;
	    commands: string[];
	    on?: string[];
	    off?: string[];
	
	    static createFrom(source: any = {}) {
	        return new DebugSettingPlan(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.commands = source["commands"];
	        this.on = source["on"];
	        this.off = source["off"];
	    }
	}
	export class DebugConsolePlan {
	    settings: DebugSettingPlan[];
	    apply_all: string[];
	    recording: string[];
	    effective_video_preset: string;
	    effective_video_encoder: string;
	    effective_video_status: string;
	    record_output_dir: string;
	
	    static createFrom(source: any = {}) {
	        return new DebugConsolePlan(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.settings = this.convertValues(source["settings"], DebugSettingPlan);
	        this.apply_all = source["apply_all"];
	        this.recording = source["recording"];
	        this.effective_video_preset = source["effective_video_preset"];
	        this.effective_video_encoder = source["effective_video_encoder"];
	        this.effective_video_status = source["effective_video_status"];
	        this.record_output_dir = source["record_output_dir"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DebugLaunchRequest {
	    inject_plugin: boolean;
	    pov_hud_enabled: boolean;
	    brand_enabled: boolean;
	    pov_radar_enabled: boolean;
	    launch_resolution: string;
	    launch_arguments?: string;
	    startup_commands?: string[];
	
	    static createFrom(source: any = {}) {
	        return new DebugLaunchRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.inject_plugin = source["inject_plugin"];
	        this.pov_hud_enabled = source["pov_hud_enabled"];
	        this.brand_enabled = source["brand_enabled"];
	        this.pov_radar_enabled = source["pov_radar_enabled"];
	        this.launch_resolution = source["launch_resolution"];
	        this.launch_arguments = source["launch_arguments"];
	        this.startup_commands = source["startup_commands"];
	    }
	}
	export class DebugPlayDemoRequest {
	    demo_path: string;
	    commands?: string[];
	
	    static createFrom(source: any = {}) {
	        return new DebugPlayDemoRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.demo_path = source["demo_path"];
	        this.commands = source["commands"];
	    }
	}
	export class DebugPlayDemoResponse {
	    request_id: string;
	    status: string;
	    error?: string;
	    demo_path: string;
	
	    static createFrom(source: any = {}) {
	        return new DebugPlayDemoResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.request_id = source["request_id"];
	        this.status = source["status"];
	        this.error = source["error"];
	        this.demo_path = source["demo_path"];
	    }
	}
	export class DebugPluginDLLOverrideState {
	    active: boolean;
	    path: string;
	
	    static createFrom(source: any = {}) {
	        return new DebugPluginDLLOverrideState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.active = source["active"];
	        this.path = source["path"];
	    }
	}
	export class DebugRecordingRequest {
	    record_fps: number;
	    record_quality: string;
	    video_preset: string;
	    motion_blur_enabled: boolean;
	    keep_intermediate_files: boolean;
	
	    static createFrom(source: any = {}) {
	        return new DebugRecordingRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.record_fps = source["record_fps"];
	        this.record_quality = source["record_quality"];
	        this.video_preset = source["video_preset"];
	        this.motion_blur_enabled = source["motion_blur_enabled"];
	        this.keep_intermediate_files = source["keep_intermediate_files"];
	    }
	}
	export class DebugRecordingStatus {
	    recording_id: string;
	    demo_path: string;
	    take_name: string;
	    status: string;
	    error?: string;
	    directory: string;
	    video_path?: string;
	    audio_path?: string;
	    final_path?: string;
	    start_tick?: number;
	    end_tick?: number;
	    started_at_ms: number;
	    updated_at_ms: number;
	
	    static createFrom(source: any = {}) {
	        return new DebugRecordingStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.recording_id = source["recording_id"];
	        this.demo_path = source["demo_path"];
	        this.take_name = source["take_name"];
	        this.status = source["status"];
	        this.error = source["error"];
	        this.directory = source["directory"];
	        this.video_path = source["video_path"];
	        this.audio_path = source["audio_path"];
	        this.final_path = source["final_path"];
	        this.start_tick = source["start_tick"];
	        this.end_tick = source["end_tick"];
	        this.started_at_ms = source["started_at_ms"];
	        this.updated_at_ms = source["updated_at_ms"];
	    }
	}
	export class DebugSessionState {
	    session_id: string;
	    status: string;
	    inject_plugin: boolean;
	    pov_hud_enabled: boolean;
	    brand_enabled: boolean;
	    pov_radar_enabled: boolean;
	    launch_resolution: string;
	    launch_arguments: string;
	    startup_commands: string[];
	    startup_command_result?: DebugCommandResponse;
	    process_started: boolean;
	    cs2_pid: number;
	    plugin_enabled: boolean;
	    plugin_connected: boolean;
	    plugin_ready: boolean;
	    plugin_message: string;
	    plugin_state: string;
	    demo_path: string;
	    demo_playing: boolean;
	    demo_paused: boolean;
	    demo_play_pending: boolean;
	    recording?: DebugRecordingStatus;
	    recordings: DebugRecordingStatus[];
	    error: string;
	    updated_at_ms: number;
	
	    static createFrom(source: any = {}) {
	        return new DebugSessionState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.session_id = source["session_id"];
	        this.status = source["status"];
	        this.inject_plugin = source["inject_plugin"];
	        this.pov_hud_enabled = source["pov_hud_enabled"];
	        this.brand_enabled = source["brand_enabled"];
	        this.pov_radar_enabled = source["pov_radar_enabled"];
	        this.launch_resolution = source["launch_resolution"];
	        this.launch_arguments = source["launch_arguments"];
	        this.startup_commands = source["startup_commands"];
	        this.startup_command_result = this.convertValues(source["startup_command_result"], DebugCommandResponse);
	        this.process_started = source["process_started"];
	        this.cs2_pid = source["cs2_pid"];
	        this.plugin_enabled = source["plugin_enabled"];
	        this.plugin_connected = source["plugin_connected"];
	        this.plugin_ready = source["plugin_ready"];
	        this.plugin_message = source["plugin_message"];
	        this.plugin_state = source["plugin_state"];
	        this.demo_path = source["demo_path"];
	        this.demo_playing = source["demo_playing"];
	        this.demo_paused = source["demo_paused"];
	        this.demo_play_pending = source["demo_play_pending"];
	        this.recording = this.convertValues(source["recording"], DebugRecordingStatus);
	        this.recordings = this.convertValues(source["recordings"], DebugRecordingStatus);
	        this.error = source["error"];
	        this.updated_at_ms = source["updated_at_ms"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class DebugSettingsDraft {
	    pov_radar_enabled: boolean;
	    sky_blackout: boolean;
	    disable_clouds: boolean;
	    left_hand_viewmodel: boolean;
	    disable_projectile_glow: boolean;
	    hide_all_ui: boolean;
	    hide_player_avatars: boolean;
	    hide_chat_messages: boolean;
	    enable_spec_show_xray_zero: boolean;
	    enable_voice: boolean;
	    use_shoulder_camera: boolean;
	    kill_feed_lifetime: number;
	    pov_kill_feed_only: boolean;
	    block_kill_feed: boolean;
	    noflash_strength: number;
	    record_fps: number;
	    record_quality: string;
	    motion_blur_enabled: boolean;
	    video_preset: string;
	    launch_resolution: string;
	
	    static createFrom(source: any = {}) {
	        return new DebugSettingsDraft(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pov_radar_enabled = source["pov_radar_enabled"];
	        this.sky_blackout = source["sky_blackout"];
	        this.disable_clouds = source["disable_clouds"];
	        this.left_hand_viewmodel = source["left_hand_viewmodel"];
	        this.disable_projectile_glow = source["disable_projectile_glow"];
	        this.hide_all_ui = source["hide_all_ui"];
	        this.hide_player_avatars = source["hide_player_avatars"];
	        this.hide_chat_messages = source["hide_chat_messages"];
	        this.enable_spec_show_xray_zero = source["enable_spec_show_xray_zero"];
	        this.enable_voice = source["enable_voice"];
	        this.use_shoulder_camera = source["use_shoulder_camera"];
	        this.kill_feed_lifetime = source["kill_feed_lifetime"];
	        this.pov_kill_feed_only = source["pov_kill_feed_only"];
	        this.block_kill_feed = source["block_kill_feed"];
	        this.noflash_strength = source["noflash_strength"];
	        this.record_fps = source["record_fps"];
	        this.record_quality = source["record_quality"];
	        this.motion_blur_enabled = source["motion_blur_enabled"];
	        this.video_preset = source["video_preset"];
	        this.launch_resolution = source["launch_resolution"];
	    }
	}
	export class DemoStorageStats {
	    demo_dir: string;
	    demo_count: number;
	    total_size_bytes: number;
	
	    static createFrom(source: any = {}) {
	        return new DemoStorageStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.demo_dir = source["demo_dir"];
	        this.demo_count = source["demo_count"];
	        this.total_size_bytes = source["total_size_bytes"];
	    }
	}
	export class EditConcatClip {
	    video_path: string;
	    duration: number;
	    start_seconds?: number;
	    end_seconds?: number;
	
	    static createFrom(source: any = {}) {
	        return new EditConcatClip(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.video_path = source["video_path"];
	        this.duration = source["duration"];
	        this.start_seconds = source["start_seconds"];
	        this.end_seconds = source["end_seconds"];
	    }
	}
	export class EditConcatTransition {
	    type: string;
	    duration: number;
	    after_index?: number;
	
	    static createFrom(source: any = {}) {
	        return new EditConcatTransition(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.type = source["type"];
	        this.duration = source["duration"];
	        this.after_index = source["after_index"];
	    }
	}
	export class EditConcatRequest {
	    clips: EditConcatClip[];
	    transitions: EditConcatTransition[];
	    export_preset?: string;
	    vertical_fit?: string;
	
	    static createFrom(source: any = {}) {
	        return new EditConcatRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.clips = this.convertValues(source["clips"], EditConcatClip);
	        this.transitions = this.convertValues(source["transitions"], EditConcatTransition);
	        this.export_preset = source["export_preset"];
	        this.vertical_fit = source["vertical_fit"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class ExportProduceHistoryResult {
	    cancelled: boolean;
	    target_dir?: string;
	    total: number;
	    moved: number;
	    failed: number;
	    errors?: string[];
	
	    static createFrom(source: any = {}) {
	        return new ExportProduceHistoryResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cancelled = source["cancelled"];
	        this.target_dir = source["target_dir"];
	        this.total = source["total"];
	        this.moved = source["moved"];
	        this.failed = source["failed"];
	        this.errors = source["errors"];
	    }
	}
	export class FullRoundPOVItem {
	    player_steam_id: string;
	
	    static createFrom(source: any = {}) {
	        return new FullRoundPOVItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.player_steam_id = source["player_steam_id"];
	    }
	}
	export class GameInfoHealth {
	    status: string;
	    needs_repair: boolean;
	    gameinfo_path: string;
	    message: string;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new GameInfoHealth(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.status = source["status"];
	        this.needs_repair = source["needs_repair"];
	        this.gameinfo_path = source["gameinfo_path"];
	        this.message = source["message"];
	        this.error = source["error"];
	    }
	}
	export class GeneratePluginJSONBatchDebug {
	    keep_intermediate_files: boolean;
	
	    static createFrom(source: any = {}) {
	        return new GeneratePluginJSONBatchDebug(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.keep_intermediate_files = source["keep_intermediate_files"];
	    }
	}
	export class ProduceTakePlan {
	    demo_path: string;
	    take_index: number;
	    take_name?: string;
	    view: string;
	    spec_mode: number;
	    kill_ids: string[];
	    source_id?: string;
	    round?: number;
	    player_name?: string;
	    player_steam_id?: string;
	    start_tick?: number;
	    end_tick?: number;
	    end_reason?: string;
	    tick_rate?: number;
	    record_start_tick?: number;
	    record_end_tick?: number;
	    kill_offsets_seconds?: number[];
	
	    static createFrom(source: any = {}) {
	        return new ProduceTakePlan(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.demo_path = source["demo_path"];
	        this.take_index = source["take_index"];
	        this.take_name = source["take_name"];
	        this.view = source["view"];
	        this.spec_mode = source["spec_mode"];
	        this.kill_ids = source["kill_ids"];
	        this.source_id = source["source_id"];
	        this.round = source["round"];
	        this.player_name = source["player_name"];
	        this.player_steam_id = source["player_steam_id"];
	        this.start_tick = source["start_tick"];
	        this.end_tick = source["end_tick"];
	        this.end_reason = source["end_reason"];
	        this.tick_rate = source["tick_rate"];
	        this.record_start_tick = source["record_start_tick"];
	        this.record_end_tick = source["record_end_tick"];
	        this.kill_offsets_seconds = source["kill_offsets_seconds"];
	    }
	}
	export class GeneratePluginJSONBatchItemResult {
	    demo_path: string;
	    json_path?: string;
	    sequence_count?: number;
	    segment_count?: number;
	    action_count?: number;
	    take_plans?: ProduceTakePlan[];
	    generated_take_count?: number;
	    skipped_by_history?: boolean;
	    skipped_reason?: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new GeneratePluginJSONBatchItemResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.demo_path = source["demo_path"];
	        this.json_path = source["json_path"];
	        this.sequence_count = source["sequence_count"];
	        this.segment_count = source["segment_count"];
	        this.action_count = source["action_count"];
	        this.take_plans = this.convertValues(source["take_plans"], ProduceTakePlan);
	        this.generated_take_count = source["generated_take_count"];
	        this.skipped_by_history = source["skipped_by_history"];
	        this.skipped_reason = source["skipped_reason"];
	        this.error = source["error"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SelectedClipItem {
	    kill: demo.ClipKill;
	    include_killer?: boolean;
	    include_victim: boolean;
	    killer_spec_mode: number;
	    victim_spec_mode: number;
	    primary_view?: string;
	    clip_overrides?: ClipItemOverrides;
	
	    static createFrom(source: any = {}) {
	        return new SelectedClipItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kill = this.convertValues(source["kill"], demo.ClipKill);
	        this.include_killer = source["include_killer"];
	        this.include_victim = source["include_victim"];
	        this.killer_spec_mode = source["killer_spec_mode"];
	        this.victim_spec_mode = source["victim_spec_mode"];
	        this.primary_view = source["primary_view"];
	        this.clip_overrides = this.convertValues(source["clip_overrides"], ClipItemOverrides);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class GeneratePluginJSONRequest {
	    demo_path: string;
	    tick_rate: number;
	    match_end_tick?: number;
	    selected_items?: SelectedClipItem[];
	    full_round_pov?: FullRoundPOVItem;
	    extra_commands?: string[];
	    batch_timestamp?: string;
	    selected_kills?: demo.ClipKill[];
	
	    static createFrom(source: any = {}) {
	        return new GeneratePluginJSONRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.demo_path = source["demo_path"];
	        this.tick_rate = source["tick_rate"];
	        this.match_end_tick = source["match_end_tick"];
	        this.selected_items = this.convertValues(source["selected_items"], SelectedClipItem);
	        this.full_round_pov = this.convertValues(source["full_round_pov"], FullRoundPOVItem);
	        this.extra_commands = source["extra_commands"];
	        this.batch_timestamp = source["batch_timestamp"];
	        this.selected_kills = this.convertValues(source["selected_kills"], demo.ClipKill);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class GeneratePluginJSONBatchRequest {
	    jobs: GeneratePluginJSONRequest[];
	    debug?: GeneratePluginJSONBatchDebug;
	
	    static createFrom(source: any = {}) {
	        return new GeneratePluginJSONBatchRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.jobs = this.convertValues(source["jobs"], GeneratePluginJSONRequest);
	        this.debug = this.convertValues(source["debug"], GeneratePluginJSONBatchDebug);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class GeneratePluginJSONBatchResult {
	    results: GeneratePluginJSONBatchItemResult[];
	    success_count: number;
	    failure_count: number;
	    batch_timestamp?: string;
	    launch_started?: boolean;
	    launched_demo_path?: string;
	    launch_error?: string;
	
	    static createFrom(source: any = {}) {
	        return new GeneratePluginJSONBatchResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.results = this.convertValues(source["results"], GeneratePluginJSONBatchItemResult);
	        this.success_count = source["success_count"];
	        this.failure_count = source["failure_count"];
	        this.batch_timestamp = source["batch_timestamp"];
	        this.launch_started = source["launch_started"];
	        this.launched_demo_path = source["launched_demo_path"];
	        this.launch_error = source["launch_error"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class GeneratePluginJSONResult {
	    json_path: string;
	    sequence_count: number;
	    segment_count: number;
	    action_count: number;
	    take_plans?: ProduceTakePlan[];
	
	    static createFrom(source: any = {}) {
	        return new GeneratePluginJSONResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.json_path = source["json_path"];
	        this.sequence_count = source["sequence_count"];
	        this.segment_count = source["segment_count"];
	        this.action_count = source["action_count"];
	        this.take_plans = this.convertValues(source["take_plans"], ProduceTakePlan);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class OutputsStorageStats {
	    output_dir: string;
	    video_count: number;
	    total_size_bytes: number;
	
	    static createFrom(source: any = {}) {
	        return new OutputsStorageStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.output_dir = source["output_dir"];
	        this.video_count = source["video_count"];
	        this.total_size_bytes = source["total_size_bytes"];
	    }
	}
	export class PendingChangelog {
	    version: string;
	    body_zh: string;
	    body_en: string;
	    should_show: boolean;
	
	    static createFrom(source: any = {}) {
	        return new PendingChangelog(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.body_zh = source["body_zh"];
	        this.body_en = source["body_en"];
	        this.should_show = source["should_show"];
	    }
	}
	export class PlatformClientCloseResult {
	    exe_name: string;
	    closed: boolean;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new PlatformClientCloseResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.exe_name = source["exe_name"];
	        this.closed = source["closed"];
	        this.error = source["error"];
	    }
	}
	export class PlatformClientStatus {
	    exe_name: string;
	    display_name: string;
	    running: boolean;
	    pid: number;
	
	    static createFrom(source: any = {}) {
	        return new PlatformClientStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.exe_name = source["exe_name"];
	        this.display_name = source["display_name"];
	        this.running = source["running"];
	        this.pid = source["pid"];
	    }
	}
	export class ProduceHistoryItem {
	    demo_path: string;
	    take_index: number;
	    take_name?: string;
	    view: string;
	    spec_mode: number;
	    kill_ids: string[];
	    kills?: demo.ClipKill[];
	    source_id?: string;
	    round?: number;
	    player_name?: string;
	    player_steam_id?: string;
	    start_tick?: number;
	    end_tick?: number;
	    end_reason?: string;
	    tick_rate?: number;
	    record_start_tick?: number;
	    record_end_tick?: number;
	    kill_offsets_seconds?: number[];
	    video_path: string;
	    history_type?: string;
	    source_label?: string;
	    completed_at_ms: number;
	
	    static createFrom(source: any = {}) {
	        return new ProduceHistoryItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.demo_path = source["demo_path"];
	        this.take_index = source["take_index"];
	        this.take_name = source["take_name"];
	        this.view = source["view"];
	        this.spec_mode = source["spec_mode"];
	        this.kill_ids = source["kill_ids"];
	        this.kills = this.convertValues(source["kills"], demo.ClipKill);
	        this.source_id = source["source_id"];
	        this.round = source["round"];
	        this.player_name = source["player_name"];
	        this.player_steam_id = source["player_steam_id"];
	        this.start_tick = source["start_tick"];
	        this.end_tick = source["end_tick"];
	        this.end_reason = source["end_reason"];
	        this.tick_rate = source["tick_rate"];
	        this.record_start_tick = source["record_start_tick"];
	        this.record_end_tick = source["record_end_tick"];
	        this.kill_offsets_seconds = source["kill_offsets_seconds"];
	        this.video_path = source["video_path"];
	        this.history_type = source["history_type"];
	        this.source_label = source["source_label"];
	        this.completed_at_ms = source["completed_at_ms"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ProduceHistorySnapshot {
	    items: ProduceHistoryItem[];
	    updated_at_ms: number;
	
	    static createFrom(source: any = {}) {
	        return new ProduceHistorySnapshot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], ProduceHistoryItem);
	        this.updated_at_ms = source["updated_at_ms"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ProduceTakeFile {
	    demo_path: string;
	    take_index: number;
	    take_name?: string;
	    view: string;
	    video_path?: string;
	    audio_path?: string;
	    status: string;
	    error?: string;
	    updated_at_ms: number;
	
	    static createFrom(source: any = {}) {
	        return new ProduceTakeFile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.demo_path = source["demo_path"];
	        this.take_index = source["take_index"];
	        this.take_name = source["take_name"];
	        this.view = source["view"];
	        this.video_path = source["video_path"];
	        this.audio_path = source["audio_path"];
	        this.status = source["status"];
	        this.error = source["error"];
	        this.updated_at_ms = source["updated_at_ms"];
	    }
	}
	export class ProduceTakeFileSnapshot {
	    items: ProduceTakeFile[];
	    updated_at_ms: number;
	
	    static createFrom(source: any = {}) {
	        return new ProduceTakeFileSnapshot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], ProduceTakeFile);
	        this.updated_at_ms = source["updated_at_ms"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	export class SteamImportRequest {
	    match_id: string;
	    share_code: string;
	
	    static createFrom(source: any = {}) {
	        return new SteamImportRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.match_id = source["match_id"];
	        this.share_code = source["share_code"];
	    }
	}
	export class WorkActivity {
	    produce_busy: boolean;
	    storage_busy: boolean;
	
	    static createFrom(source: any = {}) {
	        return new WorkActivity(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.produce_busy = source["produce_busy"];
	        this.storage_busy = source["storage_busy"];
	    }
	}
	export class WorkspaceState {
	    initialized: boolean;
	    data_dir: string;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new WorkspaceState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.initialized = source["initialized"];
	        this.data_dir = source["data_dir"];
	        this.error = source["error"];
	    }
	}
	export class WorkspaceValidateResult {
	    ok: boolean;
	    errorMessage: string;
	
	    static createFrom(source: any = {}) {
	        return new WorkspaceValidateResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.errorMessage = source["errorMessage"];
	    }
	}

}

export namespace config {
	
	export class ClipActionSettings {
	    enable_voice_indices: boolean;
	    voice_indices_value: number;
	    enable_voice_indices_h: boolean;
	    voice_indices_h_value: number;
	
	    static createFrom(source: any = {}) {
	        return new ClipActionSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enable_voice_indices = source["enable_voice_indices"];
	        this.voice_indices_value = source["voice_indices_value"];
	        this.enable_voice_indices_h = source["enable_voice_indices_h"];
	        this.voice_indices_h_value = source["voice_indices_h_value"];
	    }
	}
	export class Config {
	    cs2_dir: string;
	    cs2_exe: string;
	    hlae_exe: string;
	    hlae_channel?: string;
	    plugin_dll: string;
	    ffmpeg_dir: string;
	    fivee_player_name: string;
	    download_source: string;
	    country_code: string;
	    source_checked_at: string;
	    killer_pre_seconds: number;
	    killer_post_seconds: number;
	    victim_pre_seconds: number;
	    victim_post_seconds: number;
	    auto_add_victim_view: boolean;
	    record_fps: number;
	    record_quality: string;
	    motion_blur_enabled: boolean;
	    edit_fps: number;
	    edit_quality: string;
	    video_preset: string;
	    ffmpeg_detected_preset?: string;
	    ffmpeg_detected_encoders?: string[];
	    ffmpeg_detected_at?: string;
	    launch_resolution: string;
	    record_output_dir: string;
	    enable_spec_show_xray_zero: boolean;
	    hide_all_ui: boolean;
	    hide_player_avatars: boolean;
	    hide_chat_messages: boolean;
	    use_shoulder_camera: boolean;
	    brand_enabled: boolean;
	    pov_hud_enabled: boolean;
	    hlae_pov_enabled: boolean;
	    pov_radar_enabled: boolean;
	    sky_blackout: boolean;
	    disable_clouds: boolean;
	    left_hand_viewmodel: boolean;
	    disable_projectile_glow: boolean;
	    kill_feed_lifetime: number;
	    pov_kill_feed_only: boolean;
	    block_kill_feed: boolean;
	    noflash_strength: number;
	    last_changelog_version?: string;
	    clip_action_settings?: ClipActionSettings;
	
	    static createFrom(source: any = {}) {
	        return new Config(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cs2_dir = source["cs2_dir"];
	        this.cs2_exe = source["cs2_exe"];
	        this.hlae_exe = source["hlae_exe"];
	        this.hlae_channel = source["hlae_channel"];
	        this.plugin_dll = source["plugin_dll"];
	        this.ffmpeg_dir = source["ffmpeg_dir"];
	        this.fivee_player_name = source["fivee_player_name"];
	        this.download_source = source["download_source"];
	        this.country_code = source["country_code"];
	        this.source_checked_at = source["source_checked_at"];
	        this.killer_pre_seconds = source["killer_pre_seconds"];
	        this.killer_post_seconds = source["killer_post_seconds"];
	        this.victim_pre_seconds = source["victim_pre_seconds"];
	        this.victim_post_seconds = source["victim_post_seconds"];
	        this.auto_add_victim_view = source["auto_add_victim_view"];
	        this.record_fps = source["record_fps"];
	        this.record_quality = source["record_quality"];
	        this.motion_blur_enabled = source["motion_blur_enabled"];
	        this.edit_fps = source["edit_fps"];
	        this.edit_quality = source["edit_quality"];
	        this.video_preset = source["video_preset"];
	        this.ffmpeg_detected_preset = source["ffmpeg_detected_preset"];
	        this.ffmpeg_detected_encoders = source["ffmpeg_detected_encoders"];
	        this.ffmpeg_detected_at = source["ffmpeg_detected_at"];
	        this.launch_resolution = source["launch_resolution"];
	        this.record_output_dir = source["record_output_dir"];
	        this.enable_spec_show_xray_zero = source["enable_spec_show_xray_zero"];
	        this.hide_all_ui = source["hide_all_ui"];
	        this.hide_player_avatars = source["hide_player_avatars"];
	        this.hide_chat_messages = source["hide_chat_messages"];
	        this.use_shoulder_camera = source["use_shoulder_camera"];
	        this.brand_enabled = source["brand_enabled"];
	        this.pov_hud_enabled = source["pov_hud_enabled"];
	        this.hlae_pov_enabled = source["hlae_pov_enabled"];
	        this.pov_radar_enabled = source["pov_radar_enabled"];
	        this.sky_blackout = source["sky_blackout"];
	        this.disable_clouds = source["disable_clouds"];
	        this.left_hand_viewmodel = source["left_hand_viewmodel"];
	        this.disable_projectile_glow = source["disable_projectile_glow"];
	        this.kill_feed_lifetime = source["kill_feed_lifetime"];
	        this.pov_kill_feed_only = source["pov_kill_feed_only"];
	        this.block_kill_feed = source["block_kill_feed"];
	        this.noflash_strength = source["noflash_strength"];
	        this.last_changelog_version = source["last_changelog_version"];
	        this.clip_action_settings = this.convertValues(source["clip_action_settings"], ClipActionSettings);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace demo {
	
	export class ClipKill {
	    id: string;
	    round: number;
	    tick: number;
	    map_name: string;
	    killer_name: string;
	    killer_steam_id: string;
	    killer_slot: number;
	    killer_entity_id: number;
	    killer_side: string;
	    victim_name: string;
	    victim_steam_id: string;
	    victim_slot: number;
	    victim_entity_id: number;
	    victim_side: string;
	    weapon_name: string;
	    weapon_asset_id: string;
	    is_headshot: boolean;
	    is_wallbang: boolean;
	    weapon_class: string;
	    penetrated_objects: number;
	    distance: number;
	    hit_group: number;
	    is_noscope: boolean;
	    is_through_smoke: boolean;
	    is_attacker_blind: boolean;
	    is_assisted_flash: boolean;
	    is_team_kill: boolean;
	    has_assist: boolean;
	    assister_name?: string;
	    assister_steam_id?: string;
	    killer_health: number;
	    killer_armor: number;
	    killer_airborne: boolean;
	    killer_ducking: boolean;
	    killer_scoped: boolean;
	    victim_blinded: boolean;
	    is_opening_kill: boolean;
	    killer_round_kills: number;
	    is_clutch_kill: boolean;
	    bomb_planted: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ClipKill(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.round = source["round"];
	        this.tick = source["tick"];
	        this.map_name = source["map_name"];
	        this.killer_name = source["killer_name"];
	        this.killer_steam_id = source["killer_steam_id"];
	        this.killer_slot = source["killer_slot"];
	        this.killer_entity_id = source["killer_entity_id"];
	        this.killer_side = source["killer_side"];
	        this.victim_name = source["victim_name"];
	        this.victim_steam_id = source["victim_steam_id"];
	        this.victim_slot = source["victim_slot"];
	        this.victim_entity_id = source["victim_entity_id"];
	        this.victim_side = source["victim_side"];
	        this.weapon_name = source["weapon_name"];
	        this.weapon_asset_id = source["weapon_asset_id"];
	        this.is_headshot = source["is_headshot"];
	        this.is_wallbang = source["is_wallbang"];
	        this.weapon_class = source["weapon_class"];
	        this.penetrated_objects = source["penetrated_objects"];
	        this.distance = source["distance"];
	        this.hit_group = source["hit_group"];
	        this.is_noscope = source["is_noscope"];
	        this.is_through_smoke = source["is_through_smoke"];
	        this.is_attacker_blind = source["is_attacker_blind"];
	        this.is_assisted_flash = source["is_assisted_flash"];
	        this.is_team_kill = source["is_team_kill"];
	        this.has_assist = source["has_assist"];
	        this.assister_name = source["assister_name"];
	        this.assister_steam_id = source["assister_steam_id"];
	        this.killer_health = source["killer_health"];
	        this.killer_armor = source["killer_armor"];
	        this.killer_airborne = source["killer_airborne"];
	        this.killer_ducking = source["killer_ducking"];
	        this.killer_scoped = source["killer_scoped"];
	        this.victim_blinded = source["victim_blinded"];
	        this.is_opening_kill = source["is_opening_kill"];
	        this.killer_round_kills = source["killer_round_kills"];
	        this.is_clutch_kill = source["is_clutch_kill"];
	        this.bomb_planted = source["bomb_planted"];
	    }
	}
	export class ClipRound {
	    round: number;
	    kills: ClipKill[];
	
	    static createFrom(source: any = {}) {
	        return new ClipRound(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.round = source["round"];
	        this.kills = this.convertValues(source["kills"], ClipKill);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ClipPlayer {
	    name: string;
	    steam_id: string;
	    total_kills: number;
	    total_deaths?: number;
	    rounds: ClipRound[];
	
	    static createFrom(source: any = {}) {
	        return new ClipPlayer(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.steam_id = source["steam_id"];
	        this.total_kills = source["total_kills"];
	        this.total_deaths = source["total_deaths"];
	        this.rounds = this.convertValues(source["rounds"], ClipRound);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class FullRoundPOVSegment {
	    round: number;
	    start_tick: number;
	    freeze_end_tick: number;
	    round_end_tick: number;
	    official_end_tick?: number;
	    next_round_start_tick?: number;
	    death_tick?: number;
	    record_start_tick: number;
	    record_end_tick: number;
	    target_slot: number;
	    end_reason: string;
	
	    static createFrom(source: any = {}) {
	        return new FullRoundPOVSegment(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.round = source["round"];
	        this.start_tick = source["start_tick"];
	        this.freeze_end_tick = source["freeze_end_tick"];
	        this.round_end_tick = source["round_end_tick"];
	        this.official_end_tick = source["official_end_tick"];
	        this.next_round_start_tick = source["next_round_start_tick"];
	        this.death_tick = source["death_tick"];
	        this.record_start_tick = source["record_start_tick"];
	        this.record_end_tick = source["record_end_tick"];
	        this.target_slot = source["target_slot"];
	        this.end_reason = source["end_reason"];
	    }
	}
	export class FullRoundPOVPlan {
	    player_name: string;
	    player_steam_id: string;
	    segments: FullRoundPOVSegment[];
	
	    static createFrom(source: any = {}) {
	        return new FullRoundPOVPlan(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.player_name = source["player_name"];
	        this.player_steam_id = source["player_steam_id"];
	        this.segments = this.convertValues(source["segments"], FullRoundPOVSegment);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class PlayerInfo {
	    name: string;
	    steam_id: number;
	    steam_id_text?: string;
	    kills: number;
	    deaths: number;
	    assists: number;
	
	    static createFrom(source: any = {}) {
	        return new PlayerInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.steam_id = source["steam_id"];
	        this.steam_id_text = source["steam_id_text"];
	        this.kills = source["kills"];
	        this.deaths = source["deaths"];
	        this.assists = source["assists"];
	    }
	}
	export class Metadata {
	    file_path: string;
	    file_name: string;
	    map_name: string;
	    server_name: string;
	    duration: number;
	    tick_rate: number;
	    total_rounds: number;
	    overtime_count: number;
	    score_ct: number;
	    score_t: number;
	    clan_name_ct: string;
	    clan_name_t: string;
	    players: PlayerInfo[];
	    kills: ClipKill[];
	    clip_players: ClipPlayer[];
	    death_players: ClipPlayer[];
	    match_end_tick?: number;
	
	    static createFrom(source: any = {}) {
	        return new Metadata(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.file_path = source["file_path"];
	        this.file_name = source["file_name"];
	        this.map_name = source["map_name"];
	        this.server_name = source["server_name"];
	        this.duration = source["duration"];
	        this.tick_rate = source["tick_rate"];
	        this.total_rounds = source["total_rounds"];
	        this.overtime_count = source["overtime_count"];
	        this.score_ct = source["score_ct"];
	        this.score_t = source["score_t"];
	        this.clan_name_ct = source["clan_name_ct"];
	        this.clan_name_t = source["clan_name_t"];
	        this.players = this.convertValues(source["players"], PlayerInfo);
	        this.kills = this.convertValues(source["kills"], ClipKill);
	        this.clip_players = this.convertValues(source["clip_players"], ClipPlayer);
	        this.death_players = this.convertValues(source["death_players"], ClipPlayer);
	        this.match_end_tick = source["match_end_tick"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace envsetup {
	
	export class ChannelOption {
	    id: string;
	    name: string;
	    note: string;
	    tag: string;
	    local_version: string;
	    installed: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ChannelOption(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.note = source["note"];
	        this.tag = source["tag"];
	        this.local_version = source["local_version"];
	        this.installed = source["installed"];
	    }
	}
	export class ComponentStatus {
	    id: string;
	    name: string;
	    status: string;
	    local_version: string;
	    remote_version: string;
	    path: string;
	    error: string;
	    manual_url: string;
	    channel?: string;
	    channels?: ChannelOption[];
	
	    static createFrom(source: any = {}) {
	        return new ComponentStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.status = source["status"];
	        this.local_version = source["local_version"];
	        this.remote_version = source["remote_version"];
	        this.path = source["path"];
	        this.error = source["error"];
	        this.manual_url = source["manual_url"];
	        this.channel = source["channel"];
	        this.channels = this.convertValues(source["channels"], ChannelOption);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SelfUpdateState {
	    status: string;
	    available: boolean;
	    current: string;
	    latest: string;
	    url: string;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new SelfUpdateState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.status = source["status"];
	        this.available = source["available"];
	        this.current = source["current"];
	        this.latest = source["latest"];
	        this.url = source["url"];
	        this.error = source["error"];
	    }
	}
	export class SourceStepState {
	    status: string;
	    source: string;
	    country_code: string;
	    message: string;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new SourceStepState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.status = source["status"];
	        this.source = source["source"];
	        this.country_code = source["country_code"];
	        this.message = source["message"];
	        this.error = source["error"];
	    }
	}
	export class StartupAd {
	    id: string;
	    enabled: boolean;
	    placement: string;
	    click_url: string;
	    image_url: string;
	    image_alt?: string;
	
	    static createFrom(source: any = {}) {
	        return new StartupAd(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.enabled = source["enabled"];
	        this.placement = source["placement"];
	        this.click_url = source["click_url"];
	        this.image_url = source["image_url"];
	        this.image_alt = source["image_alt"];
	    }
	}
	export class StartupState {
	    mode: string;
	    phase: string;
	    running: boolean;
	    source_step: SourceStepState;
	    fatal_error: string;
	    entry_notice: string;
	    ads: StartupAd[];
	    self_update: SelfUpdateState;
	    steps: ComponentStatus[];
	    can_enter_main: boolean;
	    config: config.Config;
	
	    static createFrom(source: any = {}) {
	        return new StartupState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mode = source["mode"];
	        this.phase = source["phase"];
	        this.running = source["running"];
	        this.source_step = this.convertValues(source["source_step"], SourceStepState);
	        this.fatal_error = source["fatal_error"];
	        this.entry_notice = source["entry_notice"];
	        this.ads = this.convertValues(source["ads"], StartupAd);
	        this.self_update = this.convertValues(source["self_update"], SelfUpdateState);
	        this.steps = this.convertValues(source["steps"], ComponentStatus);
	        this.can_enter_main = source["can_enter_main"];
	        this.config = this.convertValues(source["config"], config.Config);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace fivee {
	
	export class FiveEMatchItem {
	    match_id: string;
	    download_match_id: string;
	    map_name: string;
	    score1: number;
	    score2: number;
	    kill: number;
	    death: number;
	    assist: number;
	    rating: number;
	    end_time: string;
	
	    static createFrom(source: any = {}) {
	        return new FiveEMatchItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.match_id = source["match_id"];
	        this.download_match_id = source["download_match_id"];
	        this.map_name = source["map_name"];
	        this.score1 = source["score1"];
	        this.score2 = source["score2"];
	        this.kill = source["kill"];
	        this.death = source["death"];
	        this.assist = source["assist"];
	        this.rating = source["rating"];
	        this.end_time = source["end_time"];
	    }
	}
	export class FiveEMatchListResult {
	    player_name: string;
	    matches: FiveEMatchItem[];
	
	    static createFrom(source: any = {}) {
	        return new FiveEMatchListResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.player_name = source["player_name"];
	        this.matches = this.convertValues(source["matches"], FiveEMatchItem);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace matches {
	
	export class ImportRequest {
	    match_id: number;
	    demo_link: string;
	    match_url: string;
	
	    static createFrom(source: any = {}) {
	        return new ImportRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.match_id = source["match_id"];
	        this.demo_link = source["demo_link"];
	        this.match_url = source["match_url"];
	    }
	}
	export class MatchItem {
	    match_id: number;
	    url: string;
	    team1: string;
	    team2: string;
	    score: string;
	    winner: string;
	    event: string;
	    match_date: string;
	    match_time: string;
	    demo_link: string;
	
	    static createFrom(source: any = {}) {
	        return new MatchItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.match_id = source["match_id"];
	        this.url = source["url"];
	        this.team1 = source["team1"];
	        this.team2 = source["team2"];
	        this.score = source["score"];
	        this.winner = source["winner"];
	        this.event = source["event"];
	        this.match_date = source["match_date"];
	        this.match_time = source["match_time"];
	        this.demo_link = source["demo_link"];
	    }
	}
	export class MatchListResult {
	    data: MatchItem[];
	    page: number;
	    size: number;
	    total: number;
	    totalPages: number;
	    hasNext: boolean;
	
	    static createFrom(source: any = {}) {
	        return new MatchListResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], MatchItem);
	        this.page = source["page"];
	        this.size = source["size"];
	        this.total = source["total"];
	        this.totalPages = source["totalPages"];
	        this.hasNext = source["hasNext"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace producews {
	
	export class QueueState {
	    running: boolean;
	    total: number;
	    completed: number;
	    current_index: number;
	    current_demo_path?: string;
	    pending_ack: boolean;
	    last_error?: string;
	    demos?: string[];
	    updated_at_ms: number;
	
	    static createFrom(source: any = {}) {
	        return new QueueState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.running = source["running"];
	        this.total = source["total"];
	        this.completed = source["completed"];
	        this.current_index = source["current_index"];
	        this.current_demo_path = source["current_demo_path"];
	        this.pending_ack = source["pending_ack"];
	        this.last_error = source["last_error"];
	        this.demos = source["demos"];
	        this.updated_at_ms = source["updated_at_ms"];
	    }
	}
	export class TakeStatus {
	    demo_path?: string;
	    take_index?: number;
	    take_name?: string;
	    record_phase?: string;
	    status: string;
	    tick?: number;
	    record_start_tick?: number;
	    record_end_tick?: number;
	    cmd?: string;
	    ts_ms: number;
	
	    static createFrom(source: any = {}) {
	        return new TakeStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.demo_path = source["demo_path"];
	        this.take_index = source["take_index"];
	        this.take_name = source["take_name"];
	        this.record_phase = source["record_phase"];
	        this.status = source["status"];
	        this.tick = source["tick"];
	        this.record_start_tick = source["record_start_tick"];
	        this.record_end_tick = source["record_end_tick"];
	        this.cmd = source["cmd"];
	        this.ts_ms = source["ts_ms"];
	    }
	}
	export class TakeStatusSnapshot {
	    items: TakeStatus[];
	    total_takes: number;
	    started_takes: number;
	    completed_takes: number;
	    last_event?: TakeStatus;
	    updated_at_ms: number;
	
	    static createFrom(source: any = {}) {
	        return new TakeStatusSnapshot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], TakeStatus);
	        this.total_takes = source["total_takes"];
	        this.started_takes = source["started_takes"];
	        this.completed_takes = source["completed_takes"];
	        this.last_event = this.convertValues(source["last_event"], TakeStatus);
	        this.updated_at_ms = source["updated_at_ms"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class WSState {
	    address: string;
	    connected: boolean;
	    last_error?: string;
	    updated_at_ms: number;
	
	    static createFrom(source: any = {}) {
	        return new WSState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.address = source["address"];
	        this.connected = source["connected"];
	        this.last_error = source["last_error"];
	        this.updated_at_ms = source["updated_at_ms"];
	    }
	}

}

export namespace steam {
	
	export class MatchItem {
	    match_id: string;
	    reservation_id: string;
	    share_code: string;
	    map_name: string;
	    game_mode: string;
	    score1: number;
	    score2: number;
	    kill: number;
	    death: number;
	    assist: number;
	    rating: number;
	    end_time: string;
	    duration_seconds: number;
	    demo_available: boolean;
	    player_count: number;
	
	    static createFrom(source: any = {}) {
	        return new MatchItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.match_id = source["match_id"];
	        this.reservation_id = source["reservation_id"];
	        this.share_code = source["share_code"];
	        this.map_name = source["map_name"];
	        this.game_mode = source["game_mode"];
	        this.score1 = source["score1"];
	        this.score2 = source["score2"];
	        this.kill = source["kill"];
	        this.death = source["death"];
	        this.assist = source["assist"];
	        this.rating = source["rating"];
	        this.end_time = source["end_time"];
	        this.duration_seconds = source["duration_seconds"];
	        this.demo_available = source["demo_available"];
	        this.player_count = source["player_count"];
	    }
	}
	export class MatchListResult {
	    status: string;
	    steam_id?: string;
	    matches: MatchItem[];
	    raw_match_count: number;
	    skipped_match_count: number;
	    downloadable_match_count: number;
	
	    static createFrom(source: any = {}) {
	        return new MatchListResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.status = source["status"];
	        this.steam_id = source["steam_id"];
	        this.matches = this.convertValues(source["matches"], MatchItem);
	        this.raw_match_count = source["raw_match_count"];
	        this.skipped_match_count = source["skipped_match_count"];
	        this.downloadable_match_count = source["downloadable_match_count"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace wanmei {
	
	export class WanmeiMatchItem {
	    match_id: string;
	    download_match_id: string;
	    map_name: string;
	    score1: number;
	    score2: number;
	    kill: number;
	    death: number;
	    assist: number;
	    k4: number;
	    k5: number;
	    rating: number;
	    end_time: string;
	
	    static createFrom(source: any = {}) {
	        return new WanmeiMatchItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.match_id = source["match_id"];
	        this.download_match_id = source["download_match_id"];
	        this.map_name = source["map_name"];
	        this.score1 = source["score1"];
	        this.score2 = source["score2"];
	        this.kill = source["kill"];
	        this.death = source["death"];
	        this.assist = source["assist"];
	        this.k4 = source["k4"];
	        this.k5 = source["k5"];
	        this.rating = source["rating"];
	        this.end_time = source["end_time"];
	    }
	}
	export class WanmeiMatchListResult {
	    status: string;
	    nickname?: string;
	    steam_id?: string;
	    matches: WanmeiMatchItem[];
	
	    static createFrom(source: any = {}) {
	        return new WanmeiMatchListResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.status = source["status"];
	        this.nickname = source["nickname"];
	        this.steam_id = source["steam_id"];
	        this.matches = this.convertValues(source["matches"], WanmeiMatchItem);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

