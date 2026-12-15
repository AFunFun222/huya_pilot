-- Take It Easy schema
-- Source of record: docs/take_it_easy.sql
-- NOTE: no NOT NULL columns; use DEFAULT instead.

CREATE TABLE IF NOT EXISTS requirements (
  id             INTEGER PRIMARY KEY AUTOINCREMENT,
  name           TEXT DEFAULT '',
  description    TEXT DEFAULT '',
  slug           TEXT DEFAULT '',
  category       TEXT DEFAULT 'feature',
  branch_name    TEXT DEFAULT '',
  workspace_path TEXT DEFAULT '',
  repo_group_url TEXT DEFAULT '',
  status         TEXT DEFAULT 'draft',
  current_step   INTEGER DEFAULT 0,
  dev_mode       TEXT DEFAULT '',
  monitor_plan   TEXT DEFAULT 'b',
  monitor_plan_confirmed INTEGER DEFAULT 0,
  created_at     INTEGER DEFAULT 0,
  updated_at     INTEGER DEFAULT 0
);

CREATE TABLE IF NOT EXISTS requirement_repos (
  id             INTEGER PRIMARY KEY AUTOINCREMENT,
  requirement_id INTEGER DEFAULT 0,
  service_name   TEXT DEFAULT '',
  clone_url      TEXT DEFAULT '',
  local_path     TEXT DEFAULT '',
  branch_name    TEXT DEFAULT '',
  base_commit    TEXT DEFAULT '',
  clone_status   TEXT DEFAULT 'pending',
  branch_status  TEXT DEFAULT 'pending',
  created_at     INTEGER DEFAULT 0,
  updated_at     INTEGER DEFAULT 0
);

CREATE TABLE IF NOT EXISTS requirement_steps (
  id             INTEGER PRIMARY KEY AUTOINCREMENT,
  requirement_id INTEGER DEFAULT 0,
  step_no        INTEGER DEFAULT 0,
  step_key       TEXT DEFAULT '',
  status         TEXT DEFAULT 'pending',
  attempt        INTEGER DEFAULT 0,
  input_json     TEXT DEFAULT '{}',
  output_json    TEXT DEFAULT '{}',
  error_msg      TEXT DEFAULT '',
  started_at     INTEGER DEFAULT 0,
  finished_at    INTEGER DEFAULT 0,
  updated_at     INTEGER DEFAULT 0
);

CREATE TABLE IF NOT EXISTS agent_sessions (
  id             INTEGER PRIMARY KEY AUTOINCREMENT,
  requirement_id INTEGER DEFAULT 0,
  session_id     TEXT DEFAULT '',
  purpose        TEXT DEFAULT 'main',
  is_active      INTEGER DEFAULT 1,
  created_at     INTEGER DEFAULT 0
);

CREATE TABLE IF NOT EXISTS step_events (
  id             INTEGER PRIMARY KEY AUTOINCREMENT,
  requirement_id INTEGER DEFAULT 0,
  step_id        INTEGER DEFAULT 0,
  seq            INTEGER DEFAULT 0,
  type           TEXT DEFAULT '',
  payload_json   TEXT DEFAULT '{}',
  created_at     INTEGER DEFAULT 0
);

CREATE TABLE IF NOT EXISTS messages (
  id             INTEGER PRIMARY KEY AUTOINCREMENT,
  requirement_id INTEGER DEFAULT 0,
  role           TEXT DEFAULT '',
  kind           TEXT DEFAULT 'text',
  content        TEXT DEFAULT '',
  related_step   INTEGER DEFAULT 0,
  created_at     INTEGER DEFAULT 0
);

CREATE TABLE IF NOT EXISTS documents (
  id             INTEGER PRIMARY KEY AUTOINCREMENT,
  requirement_id INTEGER DEFAULT 0,
  doc_type       TEXT DEFAULT '',
  path           TEXT DEFAULT '',
  source_files   TEXT DEFAULT '[]',
  created_at     INTEGER DEFAULT 0
);

CREATE TABLE IF NOT EXISTS artifacts (
  id             INTEGER PRIMARY KEY AUTOINCREMENT,
  requirement_id INTEGER DEFAULT 0,
  kind           TEXT DEFAULT '',
  path           TEXT DEFAULT '',
  created_at     INTEGER DEFAULT 0
);

CREATE TABLE IF NOT EXISTS service_candidates (
  id             INTEGER PRIMARY KEY AUTOINCREMENT,
  requirement_id INTEGER DEFAULT 0,
  service_name   TEXT DEFAULT '',
  clone_url      TEXT DEFAULT '',
  evidence_json  TEXT DEFAULT '[]',
  score          INTEGER DEFAULT 0,
  decision       TEXT DEFAULT 'pending',
  created_at     INTEGER DEFAULT 0
);

CREATE TABLE IF NOT EXISTS redline_audits (
  id             INTEGER PRIMARY KEY AUTOINCREMENT,
  requirement_id INTEGER DEFAULT 0,
  step_id        INTEGER DEFAULT 0,
  command        TEXT DEFAULT '',
  verdict        TEXT DEFAULT '',
  reason         TEXT DEFAULT '',
  created_at     INTEGER DEFAULT 0
);

CREATE TABLE IF NOT EXISTS settings (
  key            TEXT PRIMARY KEY,
  value          TEXT DEFAULT '',
  updated_at     INTEGER DEFAULT 0
);

CREATE TABLE IF NOT EXISTS knowledge_skills (
  id                     INTEGER PRIMARY KEY AUTOINCREMENT,
  name                   TEXT DEFAULT '',
  description            TEXT DEFAULT '',
  when_to_use            TEXT DEFAULT '',
  content                TEXT DEFAULT '',
  tags                   TEXT DEFAULT '[]',
  kind                   TEXT DEFAULT 'task',
  source_requirement_id  INTEGER DEFAULT 0,
  created_at             INTEGER DEFAULT 0,
  updated_at             INTEGER DEFAULT 0
);

-- 存量库升级（新库已包含该列，执行前先判断）：
-- ALTER TABLE knowledge_skills ADD COLUMN kind TEXT DEFAULT 'task';

CREATE TABLE IF NOT EXISTS knowledge_records (
  id                     INTEGER PRIMARY KEY AUTOINCREMENT,
  content                TEXT DEFAULT '',
  tags                   TEXT DEFAULT '[]',
  source_requirement_id  INTEGER DEFAULT 0,
  created_at             INTEGER DEFAULT 0
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_skill_name ON knowledge_skills(name);
CREATE INDEX IF NOT EXISTS idx_skill_kind ON knowledge_skills(kind);
CREATE UNIQUE INDEX IF NOT EXISTS idx_record_content ON knowledge_records(content);
CREATE INDEX IF NOT EXISTS idx_record_created ON knowledge_records(created_at);

CREATE UNIQUE INDEX IF NOT EXISTS idx_step_unique ON requirement_steps(requirement_id, step_no);
CREATE UNIQUE INDEX IF NOT EXISTS idx_doc_unique ON documents(requirement_id, path);
CREATE UNIQUE INDEX IF NOT EXISTS idx_artifact_unique ON artifacts(requirement_id, path);
CREATE INDEX IF NOT EXISTS idx_req_status ON requirements(status, updated_at);
CREATE INDEX IF NOT EXISTS idx_repo_req ON requirement_repos(requirement_id);
CREATE INDEX IF NOT EXISTS idx_event_req_step ON step_events(requirement_id, step_id, seq);
CREATE INDEX IF NOT EXISTS idx_msg_req ON messages(requirement_id, created_at);
CREATE INDEX IF NOT EXISTS idx_cand_req ON service_candidates(requirement_id);
CREATE INDEX IF NOT EXISTS idx_audit_req ON redline_audits(requirement_id, created_at);
