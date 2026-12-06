package store

import (
	"context"
	"database/sql"

	"take_it_easy/internal/errs"
	"take_it_easy/internal/model"
)

const repoColumns = "id,requirement_id,service_name,clone_url,local_path,branch_name,base_commit,clone_status,branch_status,created_at,updated_at"

func scanRepo(row interface{ Scan(...any) error }) (*model.RequirementRepo, error) {
	r := &model.RequirementRepo{}
	err := row.Scan(&r.ID, &r.RequirementID, &r.ServiceName, &r.CloneURL, &r.LocalPath, &r.BranchName,
		&r.BaseCommit, &r.CloneStatus, &r.BranchStatus, &r.CreatedAt, &r.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return r, nil
}

func (s *Store) CreateRepo(ctx context.Context, r *model.RequirementRepo) error {
	now := nowUnix()
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO requirement_repos(requirement_id,service_name,clone_url,local_path,branch_name,base_commit,clone_status,branch_status,created_at,updated_at)
		 VALUES(?,?,?,?,?,?,?,?,?,?)`,
		r.RequirementID, r.ServiceName, r.CloneURL, r.LocalPath, r.BranchName, r.BaseCommit,
		r.CloneStatus, r.BranchStatus, now, now)
	if err != nil {
		return errs.Newf(errs.CodeInternal, "创建服务记录失败: %v", err)
	}
	r.ID, _ = res.LastInsertId()
	r.CreatedAt, r.UpdatedAt = now, now
	return nil
}

func (s *Store) ListRepos(ctx context.Context, reqID int64) ([]*model.RequirementRepo, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+repoColumns+` FROM requirement_repos WHERE requirement_id=? ORDER BY id ASC`, reqID)
	if err != nil {
		return nil, errs.Newf(errs.CodeInternal, "查询服务列表失败: %v", err)
	}
	defer rows.Close()
	out := make([]*model.RequirementRepo, 0)
	for rows.Next() {
		r, err := scanRepo(rows)
		if err != nil {
			return nil, errs.Newf(errs.CodeInternal, "读取服务失败: %v", err)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) GetRepo(ctx context.Context, id int64) (*model.RequirementRepo, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+repoColumns+` FROM requirement_repos WHERE id=?`, id)
	r, err := scanRepo(row)
	if err == sql.ErrNoRows {
		return nil, errs.Newf(errs.CodeNotFound, "服务 %d 不存在", id)
	}
	if err != nil {
		return nil, errs.Newf(errs.CodeInternal, "查询服务失败: %v", err)
	}
	return r, nil
}

func (s *Store) UpdateRepo(ctx context.Context, r *model.RequirementRepo) error {
	r.UpdatedAt = nowUnix()
	res, err := s.db.ExecContext(ctx,
		`UPDATE requirement_repos SET service_name=?,clone_url=?,local_path=?,branch_name=?,base_commit=?,clone_status=?,branch_status=?,updated_at=? WHERE id=?`,
		r.ServiceName, r.CloneURL, r.LocalPath, r.BranchName, r.BaseCommit, r.CloneStatus, r.BranchStatus, r.UpdatedAt, r.ID)
	if err != nil {
		return errs.Newf(errs.CodeInternal, "更新服务失败: %v", err)
	}
	return ensureAffected(res, 1)
}

func (s *Store) UpdateRepoStatus(ctx context.Context, id int64, cloneStatus, branchStatus, baseCommit string) error {
	res, err := s.db.ExecContext(ctx,
		`UPDATE requirement_repos SET clone_status=?,branch_status=?,base_commit=?,updated_at=? WHERE id=?`,
		cloneStatus, branchStatus, baseCommit, nowUnix(), id)
	if err != nil {
		return errs.Newf(errs.CodeInternal, "更新服务状态失败: %v", err)
	}
	return ensureAffected(res, 1)
}

func (s *Store) FindRepoCloneURL(ctx context.Context, service string) (string, error) {
	var url string
	err := s.db.QueryRowContext(ctx,
		`SELECT clone_url FROM requirement_repos WHERE service_name=? AND clone_url<>'' ORDER BY id DESC LIMIT 1`, service).Scan(&url)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", errs.Newf(errs.CodeInternal, "查询历史服务地址失败: %v", err)
	}
	return url, nil
}

func (s *Store) ServiceCooccurrence(ctx context.Context, reqID int64, selected []string) ([]string, error) {
	if len(selected) == 0 {
		return nil, nil
	}
	args := make([]any, 0, len(selected)+1)
	args = append(args, reqID)
	for _, v := range selected {
		args = append(args, v)
	}
	query := `SELECT DISTINCT r2.service_name FROM requirement_repos r1
		JOIN requirement_repos r2 ON r1.requirement_id = r2.requirement_id
		WHERE r1.requirement_id = ? AND r1.service_name IN (` + placeholders(len(selected)) + `)
		AND r2.service_name NOT IN (` + placeholders(len(selected)) + `)`
	for _, v := range selected {
		args = append(args, v)
	}
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, errs.Newf(errs.CodeInternal, "查询历史共现失败: %v", err)
	}
	defer rows.Close()
	out := make([]string, 0)
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, errs.Newf(errs.CodeInternal, "读取共现服务失败: %v", err)
		}
		out = append(out, name)
	}
	return out, rows.Err()
}
