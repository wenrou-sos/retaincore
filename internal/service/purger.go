package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"retaincore/internal/domain"
)

// LocalPurger 是清除适配器的本地实现：不触碰真实外部存储，而是依据
// 数据集与清除方式计算确定性证据摘要，用于本地开发与离线验证。
type LocalPurger struct{}

// Purge 模拟一次清除并返回证据摘要；尊重上下文的取消。
func (LocalPurger) Purge(ctx context.Context, datasetID string, method domain.PurgeMethod, timeout time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	select {
	case <-ctx.Done():
		return "", fmt.Errorf("清除超时或已取消: %w", ctx.Err())
	case <-time.After(50 * time.Millisecond):
	}

	payload := fmt.Sprintf("%s|%s|%d", datasetID, string(method), time.Now().UnixNano())
	sum := sha256.Sum256([]byte(payload))
	return hex.EncodeToString(sum[:]), nil
}
