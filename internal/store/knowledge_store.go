package store

import (
	"context"
	"database/sql"
	"strings"

	"take_it_easy/internal/constant"
	"take_it_easy/internal/errs"
	"take_it_easy/internal/model"
)

const skillColumns = "id,name,description,when_to_use,content,tags,kind,source_requirement_id,created_at,updated_at"

// ReplaceRequirementKnowledge keeps exactly one task skill and one record set per session.
func (s *Store) ReplaceRequirementKnowledge(ctx context.Context, reqID int64, skill *model.KnowledgeSkill, records []*model.KnowledgeRecord) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return errs.Newf(errs.CodeInternal, "开启事务失败: %v", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, "DELETE FROM knowledge_skills WHERE source_requirement_id=? AND kind=?",
		reqID, constant.KnowledgeKindTask); err != nil {
		return errs.Newf(errs.CodeInternal, "清理旧技能失败: %v", err)
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM knowledge_records WHERE source_requirement_id=?", reqID); err != nil {
		return errs.Newf(errs.CodeInternal, "清理旧知识记录失败: %v", err)
	}
	now := nowUnix()
	if err := insertSkill(ctx, tx, skill, constant.KnowledgeKindTask, reqID, now); err != nil {
		return err
	}
	if len(records) > 0 {
		var b strings.Builder
		b.WriteString("INSERT OR IGNORE INTO knowledge_records(content,tags,source_requirement_id,created_at) VALUES ")
		args := make([]any, 0, len(records)*4)
		for i, r := range records {
			if i > 0 {
				b.WriteString(",")
			}
			b.WriteString("(?,?,?,?)")
			args = append(args, r.Content, r.Tags, reqID, now)
		}
		if _, err := tx.ExecContext(ctx, b.String(), args...); err != nil {
			return errs.Newf(errs.CodeInternal, "保存知识记录失败: %v", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return errs.Newf(errs.CodeInternal, "提交会话知识失败: %v", err)
	}
	return nil
}

// ReplaceRequirementConvention keeps exactly one convention skill per session.
func (s *Store) ReplaceRequirementConvention(ctx context.Context, reqID int64, skill *model.KnowledgeSkill) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return errs.Newf(errs.CodeInternal, "开启事务失败: %v", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, "DELETE FROM knowledge_skills WHERE source_requirement_id=? AND kind=?",
		reqID, constant.KnowledgeKindConvention); err != nil {
		return errs.Newf(errs.CodeInternal, "清理旧约定失败: %v", err)
	}
	if err := insertSkill(ctx, tx, skill, constant.KnowledgeKindConvention, reqID, nowUnix()); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return errs.Newf(errs.CodeInternal, "提交约定失败: %v", err)
	}
	return nil
}

// CreateSkill inserts one skill, usually a user defined convention.
func (s *Store) CreateSkill(ctx context.Context, sk *model.KnowledgeSkill) error {
	now := nowUnix()
	res, err := s.db.ExecContext(ctx,
		"INSERT INTO knowledge_skills(name,description,when_to_use,content,tags,kind,source_requirement_id,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?)",
		sk.Name, sk.Description, sk.WhenToUse, sk.Content, sk.Tags, sk.Kind, sk.SourceRequirementID, now, now)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return errs.New(errs.CodeConflict, "同名技能已存在")
		}
		return errs.Newf(errs.CodeInternal, "保存技能失败: %v", err)
	}
	sk.ID, _ = res.LastInsertId()
	sk.CreatedAt, sk.UpdatedAt = now, now
	return nil
}

func insertSkill(ctx context.Context, tx *sql.Tx, sk *model.KnowledgeSkill, kind string, reqID int64, now int64) error {
	res, err := tx.ExecContext(ctx,
		"INSERT INTO knowledge_skills(name,description,when_to_use,content,tags,kind,source_requirement_id,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?)",
		sk.Name, sk.Description, sk.WhenToUse, sk.Content, sk.Tags, kind, reqID, now, now)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return errs.New(errs.CodeConflict, "同名技能已存在")
		}
		return errs.Newf(errs.CodeInternal, "保存技能失败: %v", err)
	}
	sk.Kind = kind
	sk.SourceRequirementID = reqID
	sk.ID, _ = res.LastInsertId()
	sk.CreatedAt, sk.UpdatedAt = now, now
	return nil
}

// ListSkillsByIDs returns the requested skills in one query.
func (s *Store) ListSkillsByIDs(ctx context.Context, ids []int64) ([]*model.KnowledgeSkill, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	args := make([]any, 0, len(ids))
	for _, id := range ids {
		args = append(args, id)
	}
	rows, err := s.db.QueryContext(ctx,
		"SELECT "+skillColumns+" FROM knowledge_skills WHERE id IN ("+placeholders(len(ids))+")", args...)
	if err != nil {
		return nil, errs.Newf(errs.CodeInternal, "查询技能失败: %v", err)
	}
	defer rows.Close()
	out := make([]*model.KnowledgeSkill, 0, len(ids))
	for rows.Next() {
		sk := &model.KnowledgeSkill{}
		if err := rows.Scan(&sk.ID, &sk.Name, &sk.Description, &sk.WhenToUse, &sk.Content, &sk.Tags,
			&sk.Kind, &sk.SourceRequirementID, &sk.CreatedAt, &sk.UpdatedAt); err != nil {
			return nil, errs.Newf(errs.CodeInternal, "读取技能失败: %v", err)
		}
		out = append(out, sk)
	}
	return out, rows.Err()
}

// UpdateSkillContents updates editable skill fields in a single statement.
func (s *Store) UpdateSkillContents(ctx context.Context, skills []*model.KnowledgeSkill) error {
	if len(skills) == 0 {
		return nil
	}
	var b strings.Builder
	args := make([]any, 0, len(skills)*9+1)
	now := nowUnix()
	b.WriteString("UPDATE knowledge_skills SET updated_at=?,description=CASE id")
	args = append(args, now)
	for _, sk := range skills {
		b.WriteString(" WHEN ? THEN ?")
		args = append(args, sk.ID, sk.Description)
	}
	b.WriteString(" END,when_to_use=CASE id")
	for _, sk := range skills {
		b.WriteString(" WHEN ? THEN ?")
		args = append(args, sk.ID, sk.WhenToUse)
	}
	b.WriteString(" END,content=CASE id")
	for _, sk := range skills {
		b.WriteString(" WHEN ? THEN ?")
		args = append(args, sk.ID, sk.Content)
	}
	b.WriteString(" END,tags=CASE id")
	for _, sk := range skills {
		b.WriteString(" WHEN ? THEN ?")
		args = append(args, sk.ID, sk.Tags)
	}
	b.WriteString(" END WHERE id IN (")
	for i, sk := range skills {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString("?")
		args = append(args, sk.ID)
	}
	b.WriteString(")")
	res, err := s.db.ExecContext(ctx, b.String(), args...)
	if err != nil {
		return errs.Newf(errs.CodeInternal, "更新技能失败: %v", err)
	}
	return ensureAffected(res, int64(len(skills)))
}

// ListSkills returns all skills ordered by update time desc.
func (s *Store) ListSkills(ctx context.Context) ([]*model.KnowledgeSkill, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT "+skillColumns+" FROM knowledge_skills ORDER BY updated_at DESC, id DESC")
	if err != nil {
		return nil, errs.Newf(errs.CodeInternal, "查询技能失败: %v", err)
	}
	defer rows.Close()
	out := make([]*model.KnowledgeSkill, 0)
	for rows.Next() {
		sk := &model.KnowledgeSkill{}
		if err := rows.Scan(&sk.ID, &sk.Name, &sk.Description, &sk.WhenToUse, &sk.Content, &sk.Tags,
			&sk.Kind, &sk.SourceRequirementID, &sk.CreatedAt, &sk.UpdatedAt); err != nil {
			return nil, errs.Newf(errs.CodeInternal, "读取技能失败: %v", err)
		}
		out = append(out, sk)
	}
	return out, rows.Err()
}

// ListKnowledgeRecords returns the latest knowledge records.
func (s *Store) ListKnowledgeRecords(ctx context.Context, limit int) ([]*model.KnowledgeRecord, error) {
	if limit <= 0 {
		limit = 500
	}
	rows, err := s.db.QueryContext(ctx,
		"SELECT id,content,tags,source_requirement_id,created_at FROM knowledge_records ORDER BY id DESC LIMIT ?", limit)
	if err != nil {
		return nil, errs.Newf(errs.CodeInternal, "查询知识记录失败: %v", err)
	}
	defer rows.Close()
	out := make([]*model.KnowledgeRecord, 0)
	for rows.Next() {
		r := &model.KnowledgeRecord{}
		if err := rows.Scan(&r.ID, &r.Content, &r.Tags, &r.SourceRequirementID, &r.CreatedAt); err != nil {
			return nil, errs.Newf(errs.CodeInternal, "读取知识记录失败: %v", err)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) DeleteSkill(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, "DELETE FROM knowledge_skills WHERE id=?", id)
	if err != nil {
		return errs.Newf(errs.CodeInternal, "删除技能失败: %v", err)
	}
	return ensureAffected(res, 1)
}

func (s *Store) UpdateSkill(ctx context.Context, sk *model.KnowledgeSkill) error {
	res, err := s.db.ExecContext(ctx,
		"UPDATE knowledge_skills SET name=?,description=?,when_to_use=?,content=?,tags=?,updated_at=? WHERE id=?",
		sk.Name, sk.Description, sk.WhenToUse, sk.Content, sk.Tags, nowUnix(), sk.ID)
	if err != nil {
		return errs.Newf(errs.CodeInternal, "更新技能失败: %v", err)
	}
	return ensureAffected(res, 1)
}

func (s *Store) UpdateKnowledgeRecord(ctx context.Context, r *model.KnowledgeRecord) error {
	res, err := s.db.ExecContext(ctx,
		"UPDATE knowledge_records SET content=?,tags=? WHERE id=?",
		r.Content, r.Tags, r.ID)
	if err != nil {
		return errs.Newf(errs.CodeInternal, "更新知识记录失败: %v", err)
	}
	return ensureAffected(res, 1)
}

func (s *Store) DeleteKnowledgeRecord(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, "DELETE FROM knowledge_records WHERE id=?", id)
	if err != nil {
		return errs.Newf(errs.CodeInternal, "删除知识记录失败: %v", err)
	}
	return ensureAffected(res, 1)
}
