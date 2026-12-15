package model

type Requirement struct {
	ID                   int64  `json:"id"`
	Name                 string `json:"name"`
	Description          string `json:"description"`
	Slug                 string `json:"slug"`
	Category             string `json:"category"`
	BranchName           string `json:"branch_name"`
	WorkspacePath        string `json:"workspace_path"`
	RepoGroupURL         string `json:"repo_group_url"`
	Status               string `json:"status"`
	CurrentStep          int    `json:"current_step"`
	DevMode              string `json:"dev_mode"`
	MonitorPlan          string `json:"monitor_plan"`
	MonitorPlanConfirmed int    `json:"monitor_plan_confirmed"`
	CreatedAt            int64  `json:"created_at"`
	UpdatedAt            int64  `json:"updated_at"`
}

type RequirementRepo struct {
	ID            int64  `json:"id"`
	RequirementID int64  `json:"requirement_id"`
	ServiceName   string `json:"service_name"`
	CloneURL      string `json:"clone_url"`
	LocalPath     string `json:"local_path"`
	BranchName    string `json:"branch_name"`
	BaseCommit    string `json:"base_commit"`
	CloneStatus   string `json:"clone_status"`
	BranchStatus  string `json:"branch_status"`
	CreatedAt     int64  `json:"created_at"`
	UpdatedAt     int64  `json:"updated_at"`
}

type RequirementStep struct {
	ID            int64  `json:"id"`
	RequirementID int64  `json:"requirement_id"`
	StepNo        int    `json:"step_no"`
	StepKey       string `json:"step_key"`
	Status        string `json:"status"`
	Attempt       int    `json:"attempt"`
	InputJSON     string `json:"input_json"`
	OutputJSON    string `json:"output_json"`
	ErrorMsg      string `json:"error_msg"`
	StartedAt     int64  `json:"started_at"`
	FinishedAt    int64  `json:"finished_at"`
	UpdatedAt     int64  `json:"updated_at"`
}

type StepEvent struct {
	ID            int64  `json:"id"`
	RequirementID int64  `json:"requirement_id"`
	StepID        int64  `json:"step_id"`
	StepNo        int    `json:"step_no"`
	Seq           int64  `json:"seq"`
	Type          string `json:"type"`
	PayloadJSON   string `json:"payload_json"`
	CreatedAt     int64  `json:"created_at"`
}

type Message struct {
	ID            int64  `json:"id"`
	RequirementID int64  `json:"requirement_id"`
	Role          string `json:"role"`
	Kind          string `json:"kind"`
	Content       string `json:"content"`
	RelatedStep   int    `json:"related_step"`
	CreatedAt     int64  `json:"created_at"`
}

type Document struct {
	ID            int64  `json:"id"`
	RequirementID int64  `json:"requirement_id"`
	DocType       string `json:"doc_type"`
	Path          string `json:"path"`
	SourceFiles   string `json:"source_files"`
	CreatedAt     int64  `json:"created_at"`
}

type Artifact struct {
	ID            int64  `json:"id"`
	RequirementID int64  `json:"requirement_id"`
	Kind          string `json:"kind"`
	Path          string `json:"path"`
	CreatedAt     int64  `json:"created_at"`
}

type ServiceCandidate struct {
	ID            int64  `json:"id"`
	RequirementID int64  `json:"requirement_id"`
	ServiceName   string `json:"service_name"`
	CloneURL      string `json:"clone_url"`
	EvidenceJSON  string `json:"evidence_json"`
	Score         int64  `json:"score"`
	Decision      string `json:"decision"`
	CreatedAt     int64  `json:"created_at"`
}

type RedlineAudit struct {
	ID            int64  `json:"id"`
	RequirementID int64  `json:"requirement_id"`
	StepID        int64  `json:"step_id"`
	Command       string `json:"command"`
	Verdict       string `json:"verdict"`
	Reason        string `json:"reason"`
	CreatedAt     int64  `json:"created_at"`
}

type AgentSession struct {
	ID            int64  `json:"id"`
	RequirementID int64  `json:"requirement_id"`
	SessionID     string `json:"session_id"`
	Purpose       string `json:"purpose"`
	IsActive      int    `json:"is_active"`
	CreatedAt     int64  `json:"created_at"`
}

type Setting struct {
	Key       string `json:"key"`
	Value     string `json:"value"`
	UpdatedAt int64  `json:"updated_at"`
}

type KnowledgeSkill struct {
	ID                  int64  `json:"id"`
	Name                string `json:"name"`
	Description         string `json:"description"`
	WhenToUse           string `json:"when_to_use"`
	Content             string `json:"content"`
	Tags                string `json:"tags"`
	Kind                string `json:"kind"`
	SourceRequirementID int64  `json:"source_requirement_id"`
	CreatedAt           int64  `json:"created_at"`
	UpdatedAt           int64  `json:"updated_at"`
}

type KnowledgeRecord struct {
	ID                  int64  `json:"id"`
	Content             string `json:"content"`
	Tags                string `json:"tags"`
	SourceRequirementID int64  `json:"source_requirement_id"`
	CreatedAt           int64  `json:"created_at"`
}

type Detail struct {
	Requirement  *Requirement        `json:"requirement"`
	Steps        []*RequirementStep  `json:"steps"`
	Repos        []*RequirementRepo  `json:"repos"`
	Artifacts    []*Artifact         `json:"artifacts"`
	Candidates   []*ServiceCandidate `json:"candidates"`
	MainService  string              `json:"main_service"`
	MainDocsPath string              `json:"main_docs_path"`
	ChatActive   bool                `json:"chat_active"`
}
