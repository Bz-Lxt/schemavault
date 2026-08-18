package store

import (
	"context"
	"database/sql"

	"github.com/Bz-Lxt/schemavault/types"
)

// Subjects 列出所有主题的概要信息，按名称升序。
func (db *DB) Subjects(ctx context.Context) ([]types.SubjectSummary, error) {
	rows, err := db.sql.QueryContext(ctx,
		`SELECT s.subject, COALESCE(s.latest,0), s.count, s.deprecated
		 FROM subjects s
		 ORDER BY s.subject ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []types.SubjectSummary
	for rows.Next() {
		var s types.SubjectSummary
		if err := rows.Scan(&s.Subject, &s.Latest, &s.Count, &s.Deprecated); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// SubjectCount 返回主题总数。
func (db *DB) SubjectCount(ctx context.Context) (int, error) {
	var n int
	err := db.sql.QueryRowContext(ctx, `SELECT COUNT(1) FROM subjects`).Scan(&n)
	return n, err
}

// VersionCount 返回全部主题的版本总数。
func (db *DB) VersionCount(ctx context.Context) (int, error) {
	var n int
	err := db.sql.QueryRowContext(ctx, `SELECT COUNT(1) FROM versions`).Scan(&n)
	return n, err
}

// SubjectExists 判断主题是否已存在。
func (db *DB) SubjectExists(ctx context.Context, subject string) (bool, error) {
	var n int
	err := db.sql.QueryRowContext(ctx,
		`SELECT 1 FROM subjects WHERE subject=?`, subject).Scan(&n)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// RecomputeSubject 重算某主题的版本计数与最新版本号，
// 在重放结束后调用，保证 subjects 表与 versions 表一致。
func (db *DB) RecomputeSubject(ctx context.Context, subject string) error {
	var latest, count, dep int
	err := db.sql.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(version),0), COUNT(1), COALESCE(SUM(deprecated),0)
		 FROM versions WHERE subject=?`, subject).Scan(&latest, &count, &dep)
	if err != nil {
		return err
	}
	if count == 0 {
		_, err = db.sql.ExecContext(ctx, `DELETE FROM subjects WHERE subject=?`, subject)
		return err
	}
	_, err = db.sql.ExecContext(ctx,
		`INSERT INTO subjects(subject,latest,count,deprecated,created,updated)
		 VALUES(?,?,?,?,?,?)
		 ON CONFLICT(subject) DO UPDATE SET latest=excluded.latest, count=excluded.count,
		 deprecated=excluded.deprecated, updated=excluded.updated`,
		subject, latest, count, dep, "", "")
	return err
}

// FindByFingerprint 按指纹查找版本，返回首个匹配（同主题内）。
func (db *DB) FindByFingerprint(ctx context.Context, subject, fp string) (types.Version, error) {
	var v types.Version
	var dep int
	err := db.sql.QueryRowContext(ctx,
		`SELECT subject,version,body,fp,created,deprecated FROM versions
		 WHERE subject=? AND fp=? ORDER BY version DESC LIMIT 1`, subject, fp).
		Scan(&v.Subject, &v.Version, &v.Body, &v.Fingerprint, &v.Created, &dep)
	if err == sql.ErrNoRows {
		return v, types.ErrNotFound
	}
	v.Deprecated = dep != 0
	return v, err
}
