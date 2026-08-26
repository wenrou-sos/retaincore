package store

import (
	"retaincore/internal/domain"
)

// DatasetFilter 定义数据集列表查询的过滤与分页条件。
type DatasetFilter struct {
	Category string
	Status   domain.DatasetStatus
	Limit    int
	Offset   int
}

// PurgeJobFilter 定义清除任务列表查询的过滤与分页条件。
type PurgeJobFilter struct {
	DatasetID string
	State     domain.PurgeJobState
	Limit     int
	Offset    int
}

// AuditFilter 定义审计轨迹列表查询的过滤与分页条件。
type AuditFilter struct {
	EntityType string
	EntityID   string
	Limit      int
	Offset     int
}
