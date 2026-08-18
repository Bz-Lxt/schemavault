// Package wal 实现应用层预写日志（Write-Ahead Log）。
//
// 日志是 append-only 的二进制文件，每条记录由「魔数 + 长度 + JSON 载荷」
// 组成。写路径先追加日志并 fsync，再落 SQLite；进程被杀死后，
// 重新 Open 会重放日志，使最后一次成功提交在 SQLite 中可见。
package wal

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
)

// Magic 是日志帧的魔数，用于校验文件头是否属于本日志格式。
const Magic uint32 = 0x53565654 // "SVVT"

// OpRegister 表示一条登记操作。
const OpRegister = "register"

// OpDeprecate 表示一条废弃操作。
const OpDeprecate = "deprecate"

// HeaderLen 是每帧固定头长度（4 字节魔数 + 4 字节长度）。
const HeaderLen = 8

// Record 是单条日志记录的逻辑表示。
type Record struct {
	// Op 是操作类型，取 OpRegister / OpDeprecate 等。
	Op string `json:"op"`
	// Seq 是单调递增的日志序号，从 1 开始。
	Seq uint64 `json:"seq"`
	// Subject 是该记录涉及的主题。
	Subject string `json:"subject,omitempty"`
	// Version 是该记录涉及的版本号（0 表示不适用）。
	Version int `json:"version,omitempty"`
	// Body 是模式定义原文，仅 OpRegister 使用。
	Body string `json:"body,omitempty"`
	// Fingerprint 是模式摘要，仅 OpRegister 使用。
	Fingerprint string `json:"fp,omitempty"`
	// Stamp 是写入时的北京时间字符串。
	Stamp string `json:"stamp,omitempty"`
	// Payload 是原始 JSON 载荷，重放时反序列化使用。
	Payload json.RawMessage `json:"-"`
}

// Encode 把记录编码为一帧字节。返回的切片可直接写入日志文件。
func Encode(rec Record) ([]byte, error) {
	payload, err := json.Marshal(rec)
	if err != nil {
		return nil, err
	}
	buf := make([]byte, HeaderLen+len(payload))
	binary.BigEndian.PutUint32(buf[0:4], Magic)
	binary.BigEndian.PutUint32(buf[4:8], uint32(len(payload)))
	copy(buf[HeaderLen:], payload)
	return buf, nil
}

// Decode 把一帧字节解码回记录。校验魔数与长度，不匹配时返回错误。
func Decode(frame []byte) (Record, error) {
	if len(frame) < HeaderLen {
		return Record{}, fmt.Errorf("wal: short frame %d", len(frame))
	}
	if binary.BigEndian.Uint32(frame[0:4]) != Magic {
		return Record{}, fmt.Errorf("wal: bad magic")
	}
	n := binary.BigEndian.Uint32(frame[4:8])
	if int(n) != len(frame)-HeaderLen {
		return Record{}, fmt.Errorf("wal: length mismatch: want %d got %d", n, len(frame)-HeaderLen)
	}
	var rec Record
	if err := json.Unmarshal(frame[HeaderLen:], &rec); err != nil {
		return Record{}, err
	}
	return rec, nil
}

// IsRegister 判断记录是否为登记操作。
func IsRegister(rec Record) bool {
	return rec.Op == OpRegister
}

// IsDeprecate 判断记录是否为废弃操作。
func IsDeprecate(rec Record) bool {
	return rec.Op == OpDeprecate
}
