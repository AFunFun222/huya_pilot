package constant

const (
	AppName = "take_it_easy"
	Version = "1.0.0"

	DefaultBind               = "127.0.0.1"
	DefaultPort               = 8787
	DefaultDataDir            = "~/take_it_easy"
	DefaultCodeDir            = "~/huya_pilot_code"
	DefaultBranchPrefix       = "zjx"
	DefaultConcurrency        = 2
	DefaultStepTimeoutMinutes = 60
	DefaultTestTimeoutMinutes = 30
	DefaultMonitorPlan        = "b"
	DefaultCloneURLTemplate   = "git@git.huya.info:projecta/%s.git"
	DefaultRepoGroupURL       = "https://git.huya.info/projecta"
	DefaultTestBranch         = "feature/test"
	DefaultStoreTestBranch    = "feature/new-test"
	StoreServiceName          = "acommunity_store_svr"

	CategoryFeature = "feature"
	CategoryFix     = "fix"

	ReqStatusDraft        = "draft"
	ReqStatusRunning      = "running"
	ReqStatusWaitingHuman = "waiting_human"
	ReqStatusCompleted    = "completed"
	ReqStatusArchived     = "archived"
	ReqStatusAborted      = "aborted"
	ReqStatusFailed       = "failed"

	StepStatusPending      = "pending"
	StepStatusRunning      = "running"
	StepStatusWaitingHuman = "waiting_human"
	StepStatusSucceeded    = "succeeded"
	StepStatusFailed       = "failed"
	StepStatusSkipped      = "skipped"

	CloneStatusPending = "pending"
	CloneStatusCloned  = "cloned"
	CloneStatusFailed  = "failed"

	BranchStatusPending = "pending"
	BranchStatusCreated = "created"
	BranchStatusFailed  = "failed"

	MasterBranch = "master"
	MainBranch   = "main"

	RoleUser      = "user"
	RoleAssistant = "assistant"
	RoleSystem    = "system"

	MsgKindText      = "text"
	MsgKindGate      = "gate"
	MsgKindResult    = "result"
	MsgKindArtifact  = "artifact"
	MsgKindQuestions = "questions"
	MsgKindOral      = "oral"

	// KnowledgeKindTask is a session summary skill; KnowledgeKindConvention is a user behavior rule.
	KnowledgeKindTask       = "task"
	KnowledgeKindConvention = "convention"

	// SettingNotifyWebhook stores the WeCom webhook URL set through the local settings API.
	SettingNotifyWebhook = "notify.webhook"

	EventLog           = "log"
	EventTool          = "tool"
	EventAssistant     = "assistant"
	EventResult        = "result"
	EventError         = "error"
	EventGate          = "gate"
	EventRedline       = "redline"
	EventRaw           = "raw"
	EventRequirementUp = "requirement.updated"
	EventStepStarted   = "step.started"
	EventStepLog       = "step.log"
	EventStepTool      = "step.tool"
	EventStepGate      = "step.gate"
	EventStepFinished  = "step.finished"
	EventStepFailed    = "step.failed"
	EventMessageNew    = "message.created"
	EventArtifactNew   = "artifact.created"
	EventRedlineDeny   = "redline.denied"
	EventChatStarted   = "chat.started"
	EventChatLog       = "chat.log"
	EventChatFinished  = "chat.finished"
	EventChatFailed    = "chat.failed"

	DecisionApprove = "approve"
	DecisionRevise  = "revise"
	DecisionRedo    = "redo"

	MonitorPlanA = "a"
	MonitorPlanB = "b"

	StepTotal   = 11
	StepBranch  = 1
	StepReqDoc  = 2
	StepParse   = 3
	StepAnalyze = 4
	StepGrill   = 5
	StepRadius  = 6
	StepSplit   = 7
	StepConfig  = 8
	StepCode    = 9
	StepTest    = 10
	StepDeliver = 11
	// StepMonitor is kept for legacy step rows and labels; the flow has no step 12.
	StepMonitor = 12

	BranchFeaturePrefix = "feature"
	BranchFixPrefix     = "fix"

	DocsDirName      = "docs"
	LogsDirName      = "logs"
	ClaudeDirName    = ".claude"
	GuardFileName    = "guard.sh"
	SettingsFileName = "settings.json"

	// LegacyWorkspacesDirName is the old workspace root under data_dir.
	LegacyWorkspacesDirName = "workspaces"

	DirPerm = 0o755

	DocSplitDirName  = "拆分"
	DocConfigDirName = "config"

	SseHeartbeatSeconds = 15
	SseReplayLimit      = 1000
	SseRecentLimit      = 200
	HubBufferSize       = 1024
	EventLogLimit       = 2000
	MessageListLimit    = 1000
	ToolInputMaxRunes   = 800
	SummaryMaxRunes     = 400
	ProcessKillWaitSec  = 5
	StopWaitTimeoutSec  = 15
	SlugGenTimeoutSec   = 10
	ServiceSearchSec    = 8
	GitLabSearchSec     = 8
	LocalSearchMaxDepth = 5
	GitLabRespLimit     = 4 << 20
	DocReadLimit        = 2 << 20
	SlugMaxLen          = 40
	DefaultGitLabAPIURL = "https://git.huya.info/api/v4"
)

// DefaultCommonServices lists locally cloned services that zhengjingxuan has committed to,
// ordered by commit count. Override with config.yaml common_services.
var DefaultCommonServices = []string{
	"acommunity_store_svr",
	"coupon_svr",
	"acommunity_task_svr",
	"acommunity_user_svr",
	"acommunity_svr",
	"vl_recall_service",
	"acommunity_slow_speed_guarantee",
	"asdk_svr",
	"reconciliation_service",
	"acommunity_aitoken_site_svr",
	"acommunity_point_svr",
	"vl_recall_app_detail",
	"vl_recall_channel",
	"acommunity_vip_svr",
	"acommunity_web_push_manager",
	"acommunity_push_svr",
	"lucky_draw_svr",
	"user_info_svr",
	"search_push_svr",
	"download_hub_svr",
	"incr_update_svr",
	"singtel_svr",
	"projecta_config_svr",
	"search_svr",
	"welfare_centre",
	"exchange_svr",
	"app_id_svr",
	"dynamic_popup_svr",
	"game_center_svr",
	"out_api_svr",
	"third_party_apk_proxy_svr",
}
