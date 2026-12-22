package store

import (
	"context"
	"database/sql"
	"time"

	"take_it_easy/internal/constant"
	"take_it_easy/internal/errs"
	"take_it_easy/internal/model"
)

const stepColumns = "id,requirement_id,step_no,step_key,status,attempt,input_json,output_json,error_msg,started_at,finished_at,updated_at"

func scanStep(row interface{ Scan(...any) error }) (*model.RequirementStep, error) {
	st := &model.RequirementStep{}
	err := row.Scan(&st.ID, &st.RequirementID, &st.StepNo, &st.StepKey, &st.Status, &st.Attempt,
		&st.InputJSON, &st.OutputJSON, &st.ErrorMsg, &st.StartedAt, &st.FinishedAt, &st.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return st, nil
}

func (s *Store) EnsureSteps(ctx context.Context, reqID int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return errs.Newf(errs.CodeInternal, "开启事务失败: %v", err)
	}
	defer func() { _ = tx.Rollback() }()
	now := nowUnix()
	for no := 1; no <= constant.StepTotal; no++ {
		_, execErr := tx.ExecContext(ctx,
			`INSERT OR IGNORE INTO requirement_steps(requirement_id,step_no,step_key,status,attempt,input_json,output_json,error_msg,started_at,finished_at,updated_at)
			 VALUES(?,?,?,?,?,?,?,?,?,?,?)`,
			reqID, no, constant.StepKey(no), constant.StepStatusPending, 0, "{}", "{}", "", 0, 0, now)
		if execErr != nil {
			return errs.Newf(errs.CodeInternal, "初始化步骤失败: %v", execErr)
		}
	}
	if err := tx.Commit(); err != nil {
		return errs.Newf(errs.CodeInternal, "提交步骤初始化失败: %v", err)
	}
	return nil
}

func (s *Store) ListSteps(ctx context.Context, reqID int64) ([]*model.RequirementStep, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT `+stepColumns+` FROM requirement_steps WHERE requirement_id=? AND step_no<=? ORDER BY step_no ASC`,
		reqID, constant.StepTotal)
	if err != nil {
		return nil, errs.Newf(errs.CodeInternal, "查询步骤失败: %v", err)
	}
	defer rows.Close()
	out := make([]*model.RequirementStep, 0, constant.StepTotal)
	for rows.Next() {
		st, err := scanStep(rows)
		if err != nil {
			return nil, errs.Newf(errs.CodeInternal, "读取步骤失败: %v", err)
		}
		out = append(out, st)
	}
	return out, rows.Err()
}

func (s *Store) GetStep(ctx context.Context, reqID int64, no int) (*model.RequirementStep, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+stepColumns+` FROM requirement_steps WHERE requirement_id=? AND step_no=?`, reqID, no)
	st, err := scanStep(row)
	if err == sql.ErrNoRows {
		return nil, errs.Newf(errs.CodeNotFound, "步骤 %d 不存在", no)
	}
	if err != nil {
		return nil, errs.Newf(errs.CodeInternal, "查询步骤失败: %v", err)
	}
	return st, nil
}

func (s *Store) UpdateStep(ctx context.Context, st *model.RequirementStep) error {
	st.UpdatedAt = nowUnix()
	res, err := s.db.ExecContext(ctx,
		`UPDATE requirement_steps SET status=?,attempt=?,input_json=?,output_json=?,error_msg=?,started_at=?,finished_at=?,updated_at=? WHERE id=?`,
		st.Status, st.Attempt, st.InputJSON, st.OutputJSON, st.ErrorMsg, st.StartedAt, st.FinishedAt, st.UpdatedAt, st.ID)
	if err != nil {
		return errs.Newf(errs.CodeInternal, "更新步骤失败: %v", err)
	}
	return ensureAffected(res, 1)
}

func (s *Store) ResetStep(ctx context.Context, reqID int64, no int) error {
	res, err := s.db.ExecContext(ctx,
		`UPDATE requirement_steps SET status=?,error_msg='',output_json='{}',started_at=0,finished_at=0,updated_at=? WHERE requirement_id=? AND step_no=?`,
		constant.StepStatusPending, nowUnix(), reqID, no)
	if err != nil {
		return errs.Newf(errs.CodeInternal, "重置步骤失败: %v", err)
	}
	return ensureAffected(res, 1)
}

// RecoverInterrupted marks steps and requirements left running by a previous process as failed.
func (s *Store) RecoverInterrupted(ctx context.Context) (int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, errs.Newf(errs.CodeInternal, "开启事务失败: %v", err)
	}
	defer func() { _ = tx.Rollback() }()
	now := nowUnix()
	if _, err := tx.ExecContext(ctx,
		`UPDATE requirements SET status=?, updated_at=? WHERE status=? OR (status=? AND id IN (SELECT requirement_id FROM requirement_steps WHERE status=?))`,
		constant.ReqStatusFailed, now, constant.ReqStatusRunning, constant.ReqStatusWaitingHuman, constant.StepStatusRunning); err != nil {
		return 0, errs.Newf(errs.CodeInternal, "恢复中断需求失败: %v", err)
	}
	res, err := tx.ExecContext(ctx,
		`UPDATE requirement_steps SET status=?, error_msg=?, finished_at=?, updated_at=? WHERE status=?`,
		constant.StepStatusFailed, "服务重启导致执行中断，请重新执行该步骤", now, now, constant.StepStatusRunning)
	if err != nil {
		return 0, errs.Newf(errs.CodeInternal, "恢复中断步骤失败: %v", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, errs.Newf(errs.CodeInternal, "读取恢复行数失败: %v", err)
	}
	if err := tx.Commit(); err != nil {
		return 0, errs.Newf(errs.CodeInternal, "提交恢复失败: %v", err)
	}
	return n, nil
}

// ResetStepsFrom clears the target step and every step after it, including their logs.
func (s *Store) ResetStepsFrom(ctx context.Context, reqID int64, fromStep int) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return errs.Newf(errs.CodeInternal, "开启事务失败: %v", err)
	}
	defer func() { _ = tx.Rollback() }()
	res, err := tx.ExecContext(ctx,
		`UPDATE requirement_steps SET status=?,attempt=0,input_json='{}',output_json='{}',error_msg='',started_at=0,finished_at=0,updated_at=? WHERE requirement_id=? AND step_no>=? AND step_no<=?`,
		constant.StepStatusPending, nowUnix(), reqID, fromStep, constant.StepTotal)
	if err != nil {
		return errs.Newf(errs.CodeInternal, "回退步骤失败: %v", err)
	}
	want := int64(constant.StepTotal - fromStep + 1)
	if err := ensureAffected(res, want); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM step_events WHERE requirement_id=? AND step_id IN (SELECT id FROM requirement_steps WHERE requirement_id=? AND step_no>=? AND step_no<=?)`,
		reqID, reqID, fromStep, constant.StepTotal); err != nil {
		return errs.Newf(errs.CodeInternal, "清理回退步骤日志失败: %v", err)
	}
	if err := tx.Commit(); err != nil {
		return errs.Newf(errs.CodeInternal, "提交回退失败: %v", err)
	}
	return nil
}

func (s *Store) AppendEvent(ctx context.Context, ev *model.StepEvent) error {
	if ev.Seq == 0 {
		ev.Seq = time.Now().UnixMilli()
	}
	if ev.CreatedAt == 0 {
		ev.CreatedAt = nowUnix()
	}
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO step_events(requirement_id,step_id,seq,type,payload_json,created_at) VALUES(?,?,?,?,?,?)`,
		ev.RequirementID, ev.StepID, ev.Seq, ev.Type, ev.PayloadJSON, ev.CreatedAt)
	if err != nil {
		return errs.Newf(errs.CodeInternal, "写入执行事件失败: %v", err)
	}
	ev.ID, _ = res.LastInsertId()
	return nil
}

func (s *Store) ListEventsAfter(ctx context.Context, reqID int64, afterID int64, limit int) ([]*model.StepEvent, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id,requirement_id,step_id,seq,type,payload_json,created_at FROM step_events WHERE requirement_id=? AND id>? ORDER BY id ASC LIMIT ?`,
		reqID, afterID, limit)
	if err != nil {
		return nil, errs.Newf(errs.CodeInternal, "查询执行事件失败: %v", err)
	}
	defer rows.Close()
	out := make([]*model.StepEvent, 0)
	for rows.Next() {
		ev := &model.StepEvent{}
		if err := rows.Scan(&ev.ID, &ev.RequirementID, &ev.StepID, &ev.Seq, &ev.Type, &ev.PayloadJSON, &ev.CreatedAt); err != nil {
			return nil, errs.Newf(errs.CodeInternal, "读取执行事件失败: %v", err)
		}
		out = append(out, ev)
	}
	return out, rows.Err()
}

// ListRecentEvents returns the latest limit events of a requirement in ascending order.
func (s *Store) ListRecentEvents(ctx context.Context, reqID int64, limit int) ([]*model.StepEvent, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id,requirement_id,step_id,seq,type,payload_json,created_at FROM step_events WHERE requirement_id=? ORDER BY id DESC LIMIT ?`,
		reqID, limit)
	if err != nil {
		return nil, errs.Newf(errs.CodeInternal, "查询执行事件失败: %v", err)
	}
	defer rows.Close()
	out := make([]*model.StepEvent, 0, limit)
	for rows.Next() {
		ev := &model.StepEvent{}
		if err := rows.Scan(&ev.ID, &ev.RequirementID, &ev.StepID, &ev.Seq, &ev.Type, &ev.PayloadJSON, &ev.CreatedAt); err != nil {
			return nil, errs.Newf(errs.CodeInternal, "读取执行事件失败: %v", err)
		}
		out = append(out, ev)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out, nil
}

func (s *Store) ListStepEvents(ctx context.Context, reqID, stepID int64, limit int) ([]*model.StepEvent, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id,requirement_id,step_id,seq,type,payload_json,created_at FROM step_events WHERE requirement_id=? AND step_id=? ORDER BY id DESC LIMIT ?`,
		reqID, stepID, limit)
	if err != nil {
		return nil, errs.Newf(errs.CodeInternal, "查询步骤日志失败: %v", err)
	}
	defer rows.Close()
	out := make([]*model.StepEvent, 0)
	for rows.Next() {
		ev := &model.StepEvent{}
		if err := rows.Scan(&ev.ID, &ev.RequirementID, &ev.StepID, &ev.Seq, &ev.Type, &ev.PayloadJSON, &ev.CreatedAt); err != nil {
			return nil, errs.Newf(errs.CodeInternal, "读取步骤日志失败: %v", err)
		}
		out = append(out, ev)
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out, rows.Err()
}

func (s *Store) AddMessage(ctx context.Context, m *model.Message) error {
	if m.CreatedAt == 0 {
		m.CreatedAt = nowUnix()
	}
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO messages(requirement_id,role,kind,content,related_step,created_at) VALUES(?,?,?,?,?,?)`,
		m.RequirementID, m.Role, m.Kind, m.Content, m.RelatedStep, m.CreatedAt)
	if err != nil {
		return errs.Newf(errs.CodeInternal, "写入消息失败: %v", err)
	}
	m.ID, _ = res.LastInsertId()
	return nil
}

func (s *Store) ListMessages(ctx context.Context, reqID int64, limit int) ([]*model.Message, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id,requirement_id,role,kind,content,related_step,created_at FROM messages WHERE requirement_id=? ORDER BY id DESC LIMIT ?`,
		reqID, limit)
	if err != nil {
		return nil, errs.Newf(errs.CodeInternal, "查询消息失败: %v", err)
	}
	defer rows.Close()
	out := make([]*model.Message, 0)
	for rows.Next() {
		m := &model.Message{}
		if err := rows.Scan(&m.ID, &m.RequirementID, &m.Role, &m.Kind, &m.Content, &m.RelatedStep, &m.CreatedAt); err != nil {
			return nil, errs.Newf(errs.CodeInternal, "读取消息失败: %v", err)
		}
		out = append(out, m)
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out, rows.Err()
}
