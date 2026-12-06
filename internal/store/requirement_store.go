package store

import (
	"context"
	"database/sql"
	"strings"

	"take_it_easy/internal/errs"
	"take_it_easy/internal/model"
)

const requirementColumns = "id,name,description,slug,category,branch_name,workspace_path,repo_group_url,status,current_step,dev_mode,monitor_plan,monitor_plan_confirmed,created_at,updated_at"

func scanRequirement(row interface{ Scan(...any) error }) (*model.Requirement, error) {
	r := &model.Requirement{}
	err := row.Scan(&r.ID, &r.Name, &r.Description, &r.Slug, &r.Category, &r.BranchName, &r.WorkspacePath, &r.RepoGroupURL,
		&r.Status, &r.CurrentStep, &r.DevMode, &r.MonitorPlan, &r.MonitorPlanConfirmed, &r.CreatedAt, &r.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return r, nil
}

func (s *Store) CreateRequirement(ctx context.Context, r *model.Requirement) error {
	now := nowUnix()
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO requirements(name,description,slug,category,branch_name,workspace_path,repo_group_url,status,current_step,dev_mode,monitor_plan,monitor_plan_confirmed,created_at,updated_at)
		 VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		r.Name, r.Description, r.Slug, r.Category, r.BranchName, r.WorkspacePath, r.RepoGroupURL, r.Status,
		r.CurrentStep, r.DevMode, r.MonitorPlan, r.MonitorPlanConfirmed, now, now)
	if err != nil {
		return errs.Newf(errs.CodeInternal, "创建需求失败: %v", err)
	}
	r.ID, _ = res.LastInsertId()
	r.CreatedAt, r.UpdatedAt = now, now
	return nil
}

func (s *Store) GetRequirement(ctx context.Context, id int64) (*model.Requirement, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+requirementColumns+` FROM requirements WHERE id=?`, id)
	r, err := scanRequirement(row)
	if err == sql.ErrNoRows {
		return nil, errs.Newf(errs.CodeNotFound, "需求 %d 不存在", id)
	}
	if err != nil {
		return nil, errs.Newf(errs.CodeInternal, "查询需求失败: %v", err)
	}
	return r, nil
}

func (s *Store) GetRequirementBySlug(ctx context.Context, slug string) (*model.Requirement, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+requirementColumns+` FROM requirements WHERE slug=? ORDER BY id DESC LIMIT 1`, slug)
	r, err := scanRequirement(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, errs.Newf(errs.CodeInternal, "查询需求失败: %v", err)
	}
	return r, nil
}

func (s *Store) ListRequirements(ctx context.Context, statuses []string) ([]*model.Requirement, error) {
	query := `SELECT ` + requirementColumns + ` FROM requirements`
	args := make([]any, 0, len(statuses))
	if len(statuses) > 0 {
		query += ` WHERE status IN (` + placeholders(len(statuses)) + `)`
		for _, st := range statuses {
			args = append(args, st)
		}
	}
	query += ` ORDER BY updated_at DESC, id DESC`
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, errs.Newf(errs.CodeInternal, "查询需求列表失败: %v", err)
	}
	defer rows.Close()
	out := make([]*model.Requirement, 0)
	for rows.Next() {
		r, err := scanRequirement(rows)
		if err != nil {
			return nil, errs.Newf(errs.CodeInternal, "读取需求失败: %v", err)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) UpdateRequirement(ctx context.Context, r *model.Requirement) error {
	r.UpdatedAt = nowUnix()
	_, err := s.db.ExecContext(ctx,
		`UPDATE requirements SET name=?,description=?,slug=?,category=?,branch_name=?,workspace_path=?,repo_group_url=?,status=?,current_step=?,dev_mode=?,monitor_plan=?,monitor_plan_confirmed=?,updated_at=? WHERE id=?`,
		r.Name, r.Description, r.Slug, r.Category, r.BranchName, r.WorkspacePath, r.RepoGroupURL, r.Status,
		r.CurrentStep, r.DevMode, r.MonitorPlan, r.MonitorPlanConfirmed, r.UpdatedAt, r.ID)
	if err != nil {
		return errs.Newf(errs.CodeInternal, "更新需求失败: %v", err)
	}
	return nil
}

func (s *Store) UpdateRequirementStatus(ctx context.Context, id int64, status string) error {
	res, err := s.db.ExecContext(ctx, `UPDATE requirements SET status=?, updated_at=? WHERE id=?`, status, nowUnix(), id)
	if err != nil {
		return errs.Newf(errs.CodeInternal, "更新需求状态失败: %v", err)
	}
	return ensureAffected(res, 1)
}

func (s *Store) UpdateRequirementStep(ctx context.Context, id int64, step int, status string) error {
	res, err := s.db.ExecContext(ctx, `UPDATE requirements SET current_step=?, status=?, updated_at=? WHERE id=?`, step, status, nowUnix(), id)
	if err != nil {
		return errs.Newf(errs.CodeInternal, "更新需求进度失败: %v", err)
	}
	return ensureAffected(res, 1)
}

func (s *Store) SetDevMode(ctx context.Context, id int64, mode string) error {
	res, err := s.db.ExecContext(ctx, `UPDATE requirements SET dev_mode=?, updated_at=? WHERE id=?`, mode, nowUnix(), id)
	if err != nil {
		return errs.Newf(errs.CodeInternal, "更新开发模式失败: %v", err)
	}
	return ensureAffected(res, 1)
}

func (s *Store) SetMonitorPlan(ctx context.Context, id int64, plan string) error {
	res, err := s.db.ExecContext(ctx, `UPDATE requirements SET monitor_plan=?, monitor_plan_confirmed=1, updated_at=? WHERE id=?`, plan, nowUnix(), id)
	if err != nil {
		return errs.Newf(errs.CodeInternal, "更新监控方案失败: %v", err)
	}
	return ensureAffected(res, 1)
}

func placeholders(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.TrimSuffix(strings.Repeat("?,", n), ",")
}

func ensureAffected(res sql.Result, want int64) error {
	n, err := res.RowsAffected()
	if err != nil {
		return errs.Newf(errs.CodeInternal, "读取影响行数失败: %v", err)
	}
	if n != want {
		return errs.Newf(errs.CodeInternal, "更新行数不符，期望 %d 实际 %d", want, n)
	}
	return nil
}
