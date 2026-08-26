package clock

import "time"

// Clock 抽象时间来源，使资格评估、冻结过期与重试逻辑可被确定性测试。
type Clock interface {
	Now() time.Time
}

// RealClock 返回真实系统时间，用于生产运行。
type RealClock struct{}

// Now 返回当前系统时间。
func (RealClock) Now() time.Time {
	return time.Now()
}

// FixedClock 返回固定时间，用于测试与故障演练。
type FixedClock struct {
	Instant time.Time
}

// Now 返回预设的固定时间。
func (c FixedClock) Now() time.Time {
	return c.Instant
}
