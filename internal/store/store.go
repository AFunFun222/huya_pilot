package store

import (
	"context"
	"database/sql"
	_ "embed"
	"time"

	_ "modernc.org/sqlite"

	"take_it_easy/internal/constant"
	"take_it_easy/internal/errs"
)

//go:embed schema.sql
var schema string

type Store struct {
	db *sql.DB
}

func Open(path string) (*Store, error) {
	dsn := path + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, errs.Newf(errs.CodeInternal, "打开数据库失败: %v", err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)
	if _, err := db.Exec(schema); err != nil {
		_ = db.Close()
		return nil, errs.Newf(errs.CodeInternal, "初始化数据库失败: %v", err)
	}
	if err := migrate(db); err != nil {
		_ = db.Close()
		return nil, errs.Newf(errs.CodeInternal, "迁移数据库失败: %v", err)
	}
	return &Store{db: db}, nil
}

// migrate adds columns introduced after the first release to existing databases.
func migrate(db *sql.DB) error {
	if err := ensureColumn(db, "knowledge_skills", "kind", "TEXT DEFAULT 'task'"); err != nil {
		return err
	}
	if _, err := db.Exec(`CREATE INDEX IF NOT EXISTS idx_skill_kind ON knowledge_skills(kind)`); err != nil {
		return err
	}
	if _, err := db.Exec(`UPDATE requirements SET current_step=? WHERE current_step>?`,
		constant.StepTotal, constant.StepTotal); err != nil {
		return err
	}
	return nil
}

// ensureColumn adds one column when the table does not have it yet.
func ensureColumn(db *sql.DB, table, column, ddl string) error {
	exists, err := hasColumn(db, table, column)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}
	_, err = db.Exec("ALTER TABLE " + table + " ADD COLUMN " + column + " " + ddl)
	return err
}

func hasColumn(db *sql.DB, table, column string) (bool, error) {
	rows, err := db.Query("PRAGMA table_info(" + table + ")")
	if err != nil {
		return false, err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			cid       int
			name      string
			ctype     string
			notNull   int
			defaultV  sql.NullString
			primaryPK int
		)
		if err := rows.Scan(&cid, &name, &ctype, &notNull, &defaultV, &primaryPK); err != nil {
			return false, err
		}
		if name == column {
			return true, nil
		}
	}
	return false, rows.Err()
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) DB() *sql.DB {
	return s.db
}

func nowUnix() int64 {
	return time.Now().Unix()
}

func (s *Store) Ping(ctx context.Context) error {
	return s.db.PingContext(ctx)
}
