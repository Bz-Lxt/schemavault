// Package store 基于 SQLite 持久化模式库状态。
//
// 使用 modernc.org/sqlite（纯 Go，无 CGO），单连接串行化写操作。
// 与 wal 配合：写路径先追加 WAL，再调用本包落库；重放时把 WAL 中
// 已提交但未落库的记录补回 SQLite。
package store

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"

	"github.com/Bz-Lxt/schemavault/clock"

	_ "modernc.org/sqlite"
)

// DB 封装 SQLite 句柄与时钟，是 store 包的入口结构。
type DB struct {
	sql   *sql.DB
	clock clock.Clock
	path  string
}

// Open 打开或创建指定路径的 SQLite 文件并建表。clk 为 nil 时使用北京时间。
// 父目录不存在时自动创建。设置 MaxOpenConns(1) 串行化并发写，避免锁冲突。
func Open(path string, clk clock.Clock) (*DB, error) {
	if clk == nil {
		clk = clock.Beijing{}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	sqlDB, err := sql.Open("sqlite", path+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(1)
	if _, err := sqlDB.Exec(schemaSQL); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	return &DB{sql: sqlDB, clock: clk, path: path}, nil
}

// Close 关闭底层连接，可重复调用。
func (db *DB) Close() error {
	if db == nil || db.sql == nil {
		return nil
	}
	return db.sql.Close()
}

// SQL 暴露底层 *sql.DB，供需要直接执行 SQL 的调用方使用。
func (db *DB) SQL() *sql.DB { return db.sql }

// Clock 返回库使用的时钟。
func (db *DB) Clock() clock.Clock { return db.clock }

// Path 返回 SQLite 文件路径。
func (db *DB) Path() string { return db.path }

// Ping 检查数据库连接是否可用。
func (db *DB) Ping(ctx context.Context) error {
	return db.sql.PingContext(ctx)
}

// SetMeta 写入或更新一条元信息（键值）。
func (db *DB) SetMeta(ctx context.Context, key, value string) error {
	_, err := db.sql.ExecContext(ctx,
		`INSERT INTO meta(key,value) VALUES(?,?)
		 ON CONFLICT(key) DO UPDATE SET value=excluded.value`, key, value)
	return err
}

// Meta 读取一条元信息，不存在返回 ("", nil)。
func (db *DB) Meta(ctx context.Context, key string) (string, error) {
	var v string
	err := db.sql.QueryRowContext(ctx, `SELECT value FROM meta WHERE key=?`, key).Scan(&v)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return v, err
}

// BeginTx 在底层数据库上开启事务，便于 engine 组合多步写。
func (db *DB) BeginTx(ctx context.Context) (*sql.Tx, error) {
	return db.sql.BeginTx(ctx, nil)
}
