// Package types 定义模式库领域模型与错误。
//
// 本包只描述数据结构与错误，不依赖任何存储或网络实现，
// 供 engine / store / httpapi 共享。
package types

// Version 是某个 subject 下登记的一个模式版本。
type Version struct {
	// Subject 是该版本所属的主题名。
	Subject string
	// Version 是单调递增的版本号，从 1 开始。
	Version int
	// Body 是模式定义原文，由调用方提供。
	Body string
	// Fingerprint 是对 Body 规范化后计算的摘要，用于去重与比对。
	Fingerprint string
	// Created 是登记时的北京时间字符串。
	Created string
	// Deprecated 标记该版本是否已被废弃。
	Deprecated bool
}

// SubjectSummary 是某主题的概要信息。
type SubjectSummary struct {
	// Subject 是主题名。
	Subject string
	// Latest 是当前最新版本号，无版本时为 0。
	Latest int
	// Count 是已登记的版本数。
	Count int
	// Deprecated 是已被废弃的版本数。
	Deprecated int
	// Preview 是该主题最新未废弃版本的正文，便于列表入口在不额外请求版本的前提下展示当前可用形态。
	// 主题下版本全部废弃时为空串。
	Preview string
}
