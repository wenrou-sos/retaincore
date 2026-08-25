package domain

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// ParseRetentionDuration 解析保留时长。支持标准 Go 时长（如 720h、48h30m）
// 以及以 "d" 结尾的天数写法（如 30d 表示 30 天）。
func ParseRetentionDuration(input string) (time.Duration, error) {
	value := strings.TrimSpace(input)
	if value == "" {
		return 0, NewValidationError("retention_duration", "保留时长不能为空")
	}
	if strings.HasSuffix(value, "d") {
		daysPart := strings.TrimSuffix(value, "d")
		days, err := strconv.Atoi(daysPart)
		if err != nil || days <= 0 {
			return 0, NewValidationError("retention_duration", "天数必须是正整数，例如 30d")
		}
		return time.Duration(days) * 24 * time.Hour, nil
	}
	duration, err := time.ParseDuration(value)
	if err != nil {
		return 0, NewValidationError("retention_duration", "无法解析时长，请使用 30d 或 720h 这样的格式")
	}
	if duration <= 0 {
		return 0, NewValidationError("retention_duration", "保留时长必须大于 0")
	}
	return duration, nil
}

// FormatRetentionDuration 将时长格式化为可读字符串，便于界面展示与回读。
func FormatRetentionDuration(duration time.Duration) string {
	days := duration.Hours() / 24
	if days >= 1 && float64(int(days)) == days {
		return fmt.Sprintf("%dd", int(days))
	}
	return duration.String()
}
