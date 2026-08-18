// Package clock 提供可注入的时钟与北京时间格式化工具。
//
// 业务时间统一使用 Asia/Shanghai（GMT+8），禁止直接用 time.Now().UTC()
// 作为业务时间。所有领域代码通过 Clock 接口取当前时间，便于测试注入。
package clock

import (
	"sync"
	"time"
)

// Offset 是北京时间相对 UTC 的固定偏移（8 小时）。
const Offset = 8 * time.Hour

// Clock 抽象取当前时间的来源。领域层依赖该接口而非具体实现。
type Clock interface {
	// Now 返回当前业务时间。实现必须返回北京时间语义的时间值。
	Now() time.Time
}

// Beijing 是默认时钟，返回截断到秒的北京时间。
type Beijing struct{}

// Now 返回当前北京时间（截断到秒）。
func (Beijing) Now() time.Time {
	return time.Now().In(Zone()).Truncate(time.Second)
}

// Fixed 是返回固定时间的时钟，用于需要稳定时间戳的场景。
type Fixed struct{ T time.Time }

// Now 返回构造时设定的时间。
func (f Fixed) Now() time.Time { return f.T }

// Step 是每次调用都向前推进一个固定步进的时钟，用于确定性测试。
type Step struct {
	mu   sync.Mutex
	next time.Time
	step time.Duration
}

// NewStep 创建一个从 start 开始、每次前进 step 的时钟。
// step 非正数时按 1 秒处理，避免调用方写出零步进的死循环测试。
func NewStep(start time.Time, step time.Duration) *Step {
	if step <= 0 {
		step = time.Second
	}
	return &Step{next: start, step: step}
}

// Now 返回当前值并把内部时间推进一个步进。
func (s *Step) Now() time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur := s.next
	s.next = s.next.Add(s.step)
	return cur
}

// Peek 返回下一个将发放的时间但不推进状态，便于断言排序。
func (s *Step) Peek() time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.next
}
