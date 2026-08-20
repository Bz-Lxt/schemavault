// 隐藏判据：断言并发登记与兼容检查不会互相卡死。
//
// 运行命令（工作目录为仓库根）：
//   go test -race -count=20 -run='^TestConcurrentCompatRegisterProgress$' ./engine/
//
// 基线（缺陷存在）期望 20/20 红；正解（缺陷修复）期望 20/20 绿。
package engine_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/Bz-Lxt/schemavault/clock"
	"github.com/Bz-Lxt/schemavault/engine"
)

// newTestRegistry 打开一个临时目录的引擎，注入步进时钟便于断言时间戳。
// 用非阻塞 Close 做 cleanup：当存在锁序反转死锁时，阻塞的 Close 会卡住整轮 cleanup，
// 用 goroutine 发起 Close 可让测试在判定死锁后立刻返回，不拖累后续 -count 轮次。
func newTestRegistry(t *testing.T) *engine.Registry {
	t.Helper()
	clk := clock.NewStep(time.Date(2026, 1, 1, 0, 0, 0, 0, clock.Zone()), time.Second)
	r, err := engine.Open(t.TempDir(), engine.WithClock(clk))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { go r.Close() })
	return r
}

// fireConcurrentRegisterCompat 在同一主题上并发发起若干对「登记 + 兼容检查」。
// 每对在同一个 start 通道释放后同时开始，最大化并发窗口。
// 返回 true 表示全部在超时内完成；false 表示发生死锁。
func fireConcurrentRegisterCompat(t *testing.T, r *engine.Registry, subject, body string, pairs int, perCallTimeout time.Duration) bool {
	t.Helper()
	ctx := context.Background()
	var wg sync.WaitGroup
	start := make(chan struct{})
	wg.Add(pairs * 2)
	for i := 0; i < pairs; i++ {
		go func() {
			defer wg.Done()
			<-start
			_, _ = r.Register(ctx, subject, body)
		}()
		go func() {
			defer wg.Done()
			<-start
			_, _ = r.Compat(ctx, subject, body)
		}()
	}
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	close(start)
	select {
	case <-done:
		return true
	case <-time.After(perCallTimeout):
		return false
	}
}

// TestConcurrentCompatRegisterProgress 断言并发登记与兼容检查能正常推进。
//
// 在缺陷存在时，登记路径与兼容检查路径以相反顺序获取两把互斥锁，锁竞争使两者
// 互相持有对方需要的锁、永久等待，导致请求不再推进。锁竞争本身会放大死锁窗口
// （每个操作在等待唯一数据库连接时持有自己的锁更久），使得并发压力下稳定复现。
//
// 在缺陷修复后，两条路径以一致顺序获取锁，并发请求相互串行推进、不死锁。
func TestConcurrentCompatRegisterProgress(t *testing.T) {
	r := newTestRegistry(t)
	ctx := context.Background()

	// 预登记一个主题，使其最新模式体进入内存缓存，兼容检查会走命中路径触达后续取锁。
	if _, err := r.Register(ctx, "compat.subject", "field id int required"); err != nil {
		t.Fatalf("seed register: %v", err)
	}
	candidate := "field id long required\nfield name string optional"

	// 两轮并发压测：任一轮卡死即判定缺陷复现。
	// 每轮 40 对并发（登记 + 兼容检查），超时 2s。
	const pairs = 40
	const perRound = 2000 * time.Millisecond
	for round := 1; round <= 2; round++ {
		if !fireConcurrentRegisterCompat(t, r, "compat.subject", candidate, pairs, perRound) {
			t.Fatalf("round %d: concurrent register and compat deadlocked (no progress within %s)", round, perRound)
		}
	}
}
