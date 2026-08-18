package store

import (
	"context"
	"database/sql"

	"github.com/Bz-Lxt/schemavault/types"
)

// PutVersion 插入或覆盖一条版本记录，并在同一事务内更新主题摘要。
// seq 是对应 WAL 序号，用于重放时去重与断点定位。返回 (version, error)。
func (db *DB) PutVersion(ctx context.Context, v types.Version, seq uint64) (int, error) {
	tx, err := db.BeginTx(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `INSERT INTO versions(subject,version,body,fp,created,deprecated,seq)
		VALUES(?,?,?,?,?,?,?)
		ON CONFLICT(subject,version) DO UPDATE SET
			body=excluded.body, fp=excluded.fp, created=excluded.created,
			deprecated=excluded.deprecated, seq=excluded.seq`,
		v.Subject, v.Version, v.Body, v.Fingerprint, v.Created, boolToInt(v.Deprecated), seq); err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO subjects(subject,latest,count,deprecated,created,updated)
		VALUES(?,?,?,?,?,?)
		ON CONFLICT(subject) DO UPDATE SET
			latest=excluded.latest, count=excluded.count,
			deprecated=excluded.deprecated, updated=excluded.updated`,
		v.Subject, v.Version, 1, 0, v.Created, v.Created); err != nil {
		return 0, err
	}
	// 主题计数与最新版本号在回放后由 recompute 修正，此处先占位。
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return v.Version, nil
}

// GetVersion 读取指定主题与版本号的版本记录。不存在返回 ErrNotFound。
func (db *DB) GetVersion(ctx context.Context, subject string, version int) (types.Version, error) {
	var v types.Version
	var dep int
	err := db.sql.QueryRowContext(ctx,
		`SELECT subject,version,body,fp,created,deprecated FROM versions WHERE subject=? AND version=?`,
		subject, version).Scan(&v.Subject, &v.Version, &v.Body, &v.Fingerprint, &v.Created, &dep)
	if err == sql.ErrNoRows {
		return v, types.ErrNotFound
	}
	v.Deprecated = dep != 0
	return v, err
}

// LatestVersion 读取指定主题的最新版本。无版本返回 ErrNotFound。
func (db *DB) LatestVersion(ctx context.Context, subject string) (types.Version, error) {
	var v types.Version
	var dep int
	err := db.sql.QueryRowContext(ctx,
		`SELECT subject,version,body,fp,created,deprecated FROM versions
		 WHERE subject=? ORDER BY version DESC LIMIT 1`, subject).
		Scan(&v.Subject, &v.Version, &v.Body, &v.Fingerprint, &v.Created, &dep)
	if err == sql.ErrNoRows {
		return v, types.ErrNotFound
	}
	v.Deprecated = dep != 0
	return v, err
}

// ListVersions 按版本号升序列出主题下的全部版本。
func (db *DB) ListVersions(ctx context.Context, subject string) ([]types.Version, error) {
	rows, err := db.sql.QueryContext(ctx,
		`SELECT subject,version,body,fp,created,deprecated FROM versions
		 WHERE subject=? ORDER BY version ASC`, subject)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []types.Version
	for rows.Next() {
		var v types.Version
		var dep int
		if err := rows.Scan(&v.Subject, &v.Version, &v.Body, &v.Fingerprint, &v.Created, &dep); err != nil {
			return nil, err
		}
		v.Deprecated = dep != 0
		out = append(out, v)
	}
	return out, rows.Err()
}

// MarkDeprecated 把指定版本标记为废弃，返回是否实际更新。
func (db *DB) MarkDeprecated(ctx context.Context, subject string, version int, stamp string) (bool, error) {
	res, err := db.sql.ExecContext(ctx,
		`UPDATE versions SET deprecated=1 WHERE subject=? AND version=? AND deprecated=0`,
		subject, version)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

// VersionExists 判断指定版本是否存在。
func (db *DB) VersionExists(ctx context.Context, subject string, version int) (bool, error) {
	var n int
	err := db.sql.QueryRowContext(ctx,
		`SELECT 1 FROM versions WHERE subject=? AND version=?`, subject, version).Scan(&n)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

// MaxSeq 返回已落库记录的最大 WAL 序号，用于重放时跳过已应用部分。
func (db *DB) MaxSeq(ctx context.Context) (uint64, error) {
	var n sql.NullInt64
	err := db.sql.QueryRowContext(ctx, `SELECT MAX(seq) FROM versions`).Scan(&n)
	if err != nil {
		return 0, err
	}
	if !n.Valid {
		return 0, nil
	}
	return uint64(n.Int64), nil
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
