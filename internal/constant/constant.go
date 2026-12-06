package constant

const (
	AppName = "take_it_easy"
	Version = "0.1.0"

	DefaultBind               = "127.0.0.1"
	DefaultPort               = 8787
	DefaultDataDir            = "~/take_it_easy"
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

	MsgKindText     = "text"
	MsgKindGate     = "gate"
	MsgKindResult   = "result"
	MsgKindArtifact = "artifact"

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

	DecisionApprove = "approve"
	DecisionRevise  = "revise"
	DecisionRedo    = "redo"

	MonitorPlanA = "a"
	MonitorPlanB = "b"

	StepTotal   = 12
	StepBranch  = 1
	StepReqDoc  = 2
	StepParse   = 3
	StepAnalyze = 4
	StepGrill   = 5
	StepRadius  = 6
	StepSplit   = 7
	StepCode    = 8
	StepConfig  = 9
	StepTest    = 10
	StepDeliver = 11
	StepMonitor = 12

	BranchFeaturePrefix = "feature"
	BranchFixPrefix     = "fix"

	WorkspacesDirName = "workspaces"
	DocsDirName       = "docs"
	LogsDirName       = "logs"
	ClaudeDirName     = ".claude"
	GuardFileName     = "guard.sh"
	SettingsFileName  = "settings.json"

	DocSplitDirName  = "拆分"
	DocConfigDirName = "config"

	SseHeartbeatSeconds = 15
	SseReplayLimit      = 1000
	HubBufferSize       = 1024
	EventLogLimit       = 2000
	MessageListLimit    = 1000
	ToolInputMaxRunes   = 800
	SummaryMaxRunes     = 400
	ProcessKillWaitSec  = 5
	SlugGenTimeoutSec   = 10
	ServiceSearchSec    = 8
	GitLabSearchSec     = 8
	LocalSearchMaxDepth = 5
	GitLabRespLimit     = 4 << 20
	SlugMaxLen          = 40
	DefaultGitLabAPIURL = "https://git.huya.info/api/v4"
)
