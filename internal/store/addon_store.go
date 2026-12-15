package store

import (
	"context"
	"database/sql"

	"take_it_easy/internal/errs"
	"take_it_easy/internal/model"
)

func (s *Store) UpsertDocument(ctx context.Context, d *model.Document) error {
	if d.CreatedAt == 0 {
		d.CreatedAt = nowUnix()
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO documents(requirement_id,doc_type,path,source_files,created_at) VALUES(?,?,?,?,?)
		 ON CONFLICT(requirement_id,path) DO UPDATE SET doc_type=excluded.doc_type, source_files=excluded.source_files`,
		d.RequirementID, d.DocType, d.Path, d.SourceFiles, d.CreatedAt)
	if err != nil {
		return errs.Newf(errs.CodeInternal, "写入文档索引失败: %v", err)
	}
	return nil
}

func (s *Store) ListDocuments(ctx context.Context, reqID int64) ([]*model.Document, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id,requirement_id,doc_type,path,source_files,created_at FROM documents WHERE requirement_id=? ORDER BY id ASC`, reqID)
	if err != nil {
		return nil, errs.Newf(errs.CodeInternal, "查询文档失败: %v", err)
	}
	defer rows.Close()
	out := make([]*model.Document, 0)
	for rows.Next() {
		d := &model.Document{}
		if err := rows.Scan(&d.ID, &d.RequirementID, &d.DocType, &d.Path, &d.SourceFiles, &d.CreatedAt); err != nil {
			return nil, errs.Newf(errs.CodeInternal, "读取文档失败: %v", err)
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (s *Store) UpsertArtifact(ctx context.Context, a *model.Artifact) error {
	if a.CreatedAt == 0 {
		a.CreatedAt = nowUnix()
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO artifacts(requirement_id,kind,path,created_at) VALUES(?,?,?,?)
		 ON CONFLICT(requirement_id,path) DO UPDATE SET kind=excluded.kind`,
		a.RequirementID, a.Kind, a.Path, a.CreatedAt)
	if err != nil {
		return errs.Newf(errs.CodeInternal, "写入产物索引失败: %v", err)
	}
	return nil
}

func (s *Store) ListArtifacts(ctx context.Context, reqID int64) ([]*model.Artifact, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id,requirement_id,kind,path,created_at FROM artifacts WHERE requirement_id=? ORDER BY id ASC`, reqID)
	if err != nil {
		return nil, errs.Newf(errs.CodeInternal, "查询产物失败: %v", err)
	}
	defer rows.Close()
	out := make([]*model.Artifact, 0)
	for rows.Next() {
		a := &model.Artifact{}
		if err := rows.Scan(&a.ID, &a.RequirementID, &a.Kind, &a.Path, &a.CreatedAt); err != nil {
			return nil, errs.Newf(errs.CodeInternal, "读取产物失败: %v", err)
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *Store) ReplaceCandidates(ctx context.Context, reqID int64, list []*model.ServiceCandidate) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return errs.Newf(errs.CodeInternal, "开启事务失败: %v", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `DELETE FROM service_candidates WHERE requirement_id=? AND decision='pending'`, reqID); err != nil {
		return errs.Newf(errs.CodeInternal, "清理候选服务失败: %v", err)
	}
	for _, c := range list {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO service_candidates(requirement_id,service_name,clone_url,evidence_json,score,decision,created_at) VALUES(?,?,?,?,?,?,?)`,
			reqID, c.ServiceName, c.CloneURL, c.EvidenceJSON, c.Score, "pending", nowUnix()); err != nil {
			return errs.Newf(errs.CodeInternal, "写入候选服务失败: %v", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return errs.Newf(errs.CodeInternal, "提交候选服务失败: %v", err)
	}
	return nil
}

func (s *Store) ListCandidates(ctx context.Context, reqID int64) ([]*model.ServiceCandidate, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id,requirement_id,service_name,clone_url,evidence_json,score,decision,created_at FROM service_candidates WHERE requirement_id=? ORDER BY score DESC, id ASC`, reqID)
	if err != nil {
		return nil, errs.Newf(errs.CodeInternal, "查询候选服务失败: %v", err)
	}
	defer rows.Close()
	out := make([]*model.ServiceCandidate, 0)
	for rows.Next() {
		c := &model.ServiceCandidate{}
		if err := rows.Scan(&c.ID, &c.RequirementID, &c.ServiceName, &c.CloneURL, &c.EvidenceJSON, &c.Score, &c.Decision, &c.CreatedAt); err != nil {
			return nil, errs.Newf(errs.CodeInternal, "读取候选服务失败: %v", err)
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) SetCandidateDecision(ctx context.Context, reqID int64, service, decision string) error {
	res, err := s.db.ExecContext(ctx,
		`UPDATE service_candidates SET decision=? WHERE requirement_id=? AND service_name=?`, decision, reqID, service)
	if err != nil {
		return errs.Newf(errs.CodeInternal, "更新候选服务失败: %v", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return errs.Newf(errs.CodeNotFound, "候选服务 %s 不存在", service)
	}
	return nil
}

func (s *Store) AddAudit(ctx context.Context, a *model.RedlineAudit) error {
	if a.CreatedAt == 0 {
		a.CreatedAt = nowUnix()
	}
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO redline_audits(requirement_id,step_id,command,verdict,reason,created_at) VALUES(?,?,?,?,?,?)`,
		a.RequirementID, a.StepID, a.Command, a.Verdict, a.Reason, a.CreatedAt)
	if err != nil {
		return errs.Newf(errs.CodeInternal, "写入红线审计失败: %v", err)
	}
	a.ID, _ = res.LastInsertId()
	return nil
}

func (s *Store) ListAudits(ctx context.Context, reqID int64, limit int) ([]*model.RedlineAudit, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id,requirement_id,step_id,command,verdict,reason,created_at FROM redline_audits WHERE requirement_id=? ORDER BY id DESC LIMIT ?`,
		reqID, limit)
	if err != nil {
		return nil, errs.Newf(errs.CodeInternal, "查询红线审计失败: %v", err)
	}
	defer rows.Close()
	out := make([]*model.RedlineAudit, 0)
	for rows.Next() {
		a := &model.RedlineAudit{}
		if err := rows.Scan(&a.ID, &a.RequirementID, &a.StepID, &a.Command, &a.Verdict, &a.Reason, &a.CreatedAt); err != nil {
			return nil, errs.Newf(errs.CodeInternal, "读取红线审计失败: %v", err)
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *Store) SaveSession(ctx context.Context, reqID int64, sessionID, purpose string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return errs.Newf(errs.CodeInternal, "开启事务失败: %v", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `UPDATE agent_sessions SET is_active=0 WHERE requirement_id=?`, reqID); err != nil {
		return errs.Newf(errs.CodeInternal, "更新会话失败: %v", err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO agent_sessions(requirement_id,session_id,purpose,is_active,created_at) VALUES(?,?,?,?,?)`,
		reqID, sessionID, purpose, 1, nowUnix()); err != nil {
		return errs.Newf(errs.CodeInternal, "保存会话失败: %v", err)
	}
	if err := tx.Commit(); err != nil {
		return errs.Newf(errs.CodeInternal, "提交会话失败: %v", err)
	}
	return nil
}

func (s *Store) GetActiveSession(ctx context.Context, reqID int64) (string, error) {
	var sessionID string
	err := s.db.QueryRowContext(ctx,
		`SELECT session_id FROM agent_sessions WHERE requirement_id=? AND is_active=1 ORDER BY id DESC LIMIT 1`, reqID).Scan(&sessionID)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", errs.Newf(errs.CodeInternal, "查询会话失败: %v", err)
	}
	return sessionID, nil
}

func (s *Store) GetSetting(ctx context.Context, key string) (string, error) {
	var value string
	err := s.db.QueryRowContext(ctx, `SELECT value FROM settings WHERE key=?`, key).Scan(&value)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", errs.Newf(errs.CodeInternal, "查询配置失败: %v", err)
	}
	return value, nil
}

func (s *Store) SetSetting(ctx context.Context, key, value string) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO settings(key,value,updated_at) VALUES(?,?,?)
		 ON CONFLICT(key) DO UPDATE SET value=excluded.value, updated_at=excluded.updated_at`,
		key, value, nowUnix())
	if err != nil {
		return errs.Newf(errs.CodeInternal, "写入配置失败: %v", err)
	}
	return nil
}

// DeleteSetting removes one setting; deleting a missing key is a no-op.
func (s *Store) DeleteSetting(ctx context.Context, key string) error {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM settings WHERE key=?`, key); err != nil {
		return errs.Newf(errs.CodeInternal, "删除配置失败: %v", err)
	}
	return nil
}

func (s *Store) ListSettings(ctx context.Context) ([]*model.Setting, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT key,value,updated_at FROM settings ORDER BY key ASC`)
	if err != nil {
		return nil, errs.Newf(errs.CodeInternal, "查询配置失败: %v", err)
	}
	defer rows.Close()
	out := make([]*model.Setting, 0)
	for rows.Next() {
		st := &model.Setting{}
		if err := rows.Scan(&st.Key, &st.Value, &st.UpdatedAt); err != nil {
			return nil, errs.Newf(errs.CodeInternal, "读取配置失败: %v", err)
		}
		out = append(out, st)
	}
	return out, rows.Err()
}
