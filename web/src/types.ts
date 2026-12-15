export interface Requirement {
  id: number
  name: string
  description: string
  slug: string
  category: string
  branch_name: string
  workspace_path: string
  repo_group_url: string
  status: string
  current_step: number
  dev_mode: string
  monitor_plan: string
  monitor_plan_confirmed: number
  created_at: number
  updated_at: number
}

export interface Step {
  id: number
  requirement_id: number
  step_no: number
  step_key: string
  status: string
  attempt: number
  input_json: string
  output_json: string
  error_msg: string
  started_at: number
  finished_at: number
  updated_at: number
}

export interface Repo {
  id: number
  requirement_id: number
  service_name: string
  clone_url: string
  local_path: string
  branch_name: string
  base_commit: string
  clone_status: string
  branch_status: string
}

export interface Artifact {
  id: number
  requirement_id: number
  kind: string
  path: string
  created_at: number
}

export interface Candidate {
  id: number
  requirement_id: number
  service_name: string
  clone_url: string
  evidence_json: string
  score: number
  decision: string
}

export interface Detail {
  requirement: Requirement
  steps: Step[]
  repos: Repo[]
  artifacts: Artifact[]
  candidates: Candidate[]
  main_service: string
  main_docs_path: string
  chat_active: boolean
}

export interface ChatLog {
  kind: 'thought' | 'action'
  text: string
}

export interface KnowledgeSkill {
  id: number
  name: string
  description: string
  when_to_use: string
  content: string
  tags: string
  kind: string
  source_requirement_id: number
  created_at: number
  updated_at: number
}

export interface CreateConventionPayload {
  name: string
  description: string
  when_to_use: string
  content: string
  tags: string[]
}

export interface KnowledgeSkillDraft {
  name: string
  description: string
  when_to_use: string
  content: string
  tags: string[]
}

export interface KnowledgeRecord {
  id: number
  content: string
  tags: string
  source_requirement_id: number
  created_at: number
}

export interface KnowledgeData {
  skills: KnowledgeSkill[]
  records: KnowledgeRecord[]
}

export interface OptimizeResult {
  skills: KnowledgeSkill[]
  summary: string
}

export interface ExecutionRecord {
  path: string
  content: string
}

export interface Message {
  id: number
  requirement_id: number
  role: string
  kind: string
  content: string
  related_step: number
  created_at: number
}

export interface StreamEvent {
  id: number
  type: string
  requirement_id: number
  step_id: number
  seq: number
  payload: unknown
  created_at: number
}

export interface Evidence {
  type: string
  summary: string
  ref: string
}

export interface CreatePayload {
  name: string
  category: string
  services: string[]
}

export interface ServiceSelection {
  name: string
  clone_url: string
}

export interface ServiceOption {
  name: string
  aliases: string[]
}

export interface Doc {
  id: number
  requirement_id: number
  doc_type: string
  path: string
  source_files: string
  created_at: number
}

export interface DocumentContent {
  path: string
  doc_type: string
  content: string
}

export interface GrillOption {
  key: string
  text: string
  detail?: string
}

export interface GrillQuestion {
  id: string
  title: string
  context?: string
  options: GrillOption[]
  multiple: boolean
  allow_other?: boolean
  recommended?: string
  recommend_reason?: string
}

export interface GrillRound {
  round: number
  questions: GrillQuestion[]
}

export interface DeleteResult {
  workspace_path: string
  workspace_removed: boolean
  warning?: string
}

export interface PromptPlaceholder {
  name: string
  desc: string
}

export interface PromptItem {
  step_no: number
  step_key: string
  title: string
  editable: boolean
  template: string
  is_custom: boolean
  note: string
  updated_at: number
}

export interface PromptData {
  steps: PromptItem[]
  placeholders: PromptPlaceholder[]
}
