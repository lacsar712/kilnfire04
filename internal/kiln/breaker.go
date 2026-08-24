package kiln

import "sync"

type TripBreaker struct {
	mu       sync.Mutex
	failures int
	open     bool
	limit    int
}

func NewTripBreaker(limit int) *TripBreaker {
	if limit <= 0 {
		limit = 2
	}
	return &TripBreaker{limit: limit}
}

func (b *TripBreaker) Fail() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.failures++
	if b.failures >= b.limit {
		b.open = true
	}
}

// ResetStreak 合闸：清零跨班驻留的失败计数并把断路器合回通路状态。
// 末班温区 reconcile 成功后必须调用，否则上一班累积的 failure streak 会驻留，
// 接班后一次 DCS 读超时即可把计数顶过 limit 误开 breaker。
func (b *TripBreaker) ResetStreak() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.failures = 0
	b.open = false
}

// Success 是 RecordOutcome 在无错误时回调的恢复入口。
// 复用 ResetStreak 完成清零与合闸，保证一次成功即复位驻留计数。
func (b *TripBreaker) Success() {
	b.ResetStreak()
}

func (b *TripBreaker) Open() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.open
}

func RecordOutcome(b *TripBreaker, err error) {
	if err != nil {
		b.Fail()
		return
	}
	b.Success()
}
