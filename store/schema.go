package store

// schemaSQL 是建库 DDL。
//
// subjects 记录主题级元信息（最新版本号、版本计数、废弃计数），
// versions 记录每个版本的具体内容，按 (subject, version) 唯一。
// meta 记录进程级键值（如初始化标记、校准时间）。
const schemaSQL = `
CREATE TABLE IF NOT EXISTS meta(
	key   TEXT PRIMARY KEY,
	value TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS subjects(
	subject     TEXT PRIMARY KEY,
	latest      INTEGER NOT NULL DEFAULT 0,
	count       INTEGER NOT NULL DEFAULT 0,
	deprecated  INTEGER NOT NULL DEFAULT 0,
	created     TEXT NOT NULL DEFAULT '',
	updated     TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS versions(
	subject      TEXT NOT NULL,
	version      INTEGER NOT NULL,
	body         TEXT NOT NULL,
	fp           TEXT NOT NULL,
	created      TEXT NOT NULL,
	deprecated   INTEGER NOT NULL DEFAULT 0,
	seq          INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY(subject, version)
);
CREATE INDEX IF NOT EXISTS idx_versions_subject ON versions(subject, version);
CREATE INDEX IF NOT EXISTS idx_versions_seq ON versions(seq);
CREATE INDEX IF NOT EXISTS idx_versions_fp ON versions(fp);
`

// MetaKeyInit 是标记数据库已初始化的元信息键。
const MetaKeyInit = "init_at"

// MetaKeySeq 是记录最大 WAL 序号的元信息键，用于断点续传。
const MetaKeySeq = "max_seq"
