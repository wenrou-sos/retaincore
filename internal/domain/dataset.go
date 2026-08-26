package domain

import "time"

// DatasetStatus 表示数据集的生命周期状态。
type DatasetStatus string

const (
	DatasetStatusActive   DatasetStatus = "active"
	DatasetStatusArchived DatasetStatus = "archived"
	DatasetStatusPurged   DatasetStatus = "purged"
)

// Dataset 是数据保留治理的最小治理单元，代表一份待管理的数据资产。
type Dataset struct {
	ID             string         `json:"id"`
	Name           string         `json:"name"`
	Category       string         `json:"category"`
	Classification Classification `json:"classification"`
	Owner          string         `json:"owner"`
	CreatedAt      time.Time      `json:"created_at"`
	LastModifiedAt time.Time      `json:"last_modified_at"`
	Status         DatasetStatus  `json:"status"`
}

// NewDataset 校验并构造数据集。LastModifiedAt 默认为创建时间。
func NewDataset(id, name, category string, classification Classification, owner string, now time.Time) (*Dataset, error) {
	if !ValidDatasetID(id) {
		return nil, NewValidationError("id", "数据集标识符必须为小写字母开头、仅含小写字母/数字/连字符")
	}
	if name == "" {
		return nil, NewValidationError("name", "数据集名称不能为空")
	}
	if category == "" {
		return nil, NewValidationError("category", "数据集分类不能为空")
	}
	if !classification.Valid() {
		return nil, NewValidationError("classification", "敏感级别非法")
	}
	if owner == "" {
		return nil, NewValidationError("owner", "数据集负责人不能为空")
	}
	return &Dataset{
		ID:             id,
		Name:           name,
		Category:       category,
		Classification: classification,
		Owner:          owner,
		CreatedAt:      now,
		LastModifiedAt: now,
		Status:         DatasetStatusActive,
	}, nil
}

// Archive 将活动数据集归档，归档可逆。
func (d *Dataset) Archive() error {
	if d.Status != DatasetStatusActive {
		return &InvalidTransitionError{Entity: "数据集", From: string(d.Status), To: string(DatasetStatusArchived)}
	}
	d.Status = DatasetStatusArchived
	return nil
}

// Restore 将归档数据集恢复为活动状态。
func (d *Dataset) Restore() error {
	if d.Status != DatasetStatusArchived {
		return &InvalidTransitionError{Entity: "数据集", From: string(d.Status), To: string(DatasetStatusActive)}
	}
	d.Status = DatasetStatusActive
	return nil
}

// MarkPurged 将数据集标记为已清除，该状态为终态且不可逆。
func (d *Dataset) MarkPurged() error {
	if d.Status == DatasetStatusPurged {
		return nil
	}
	if d.Status != DatasetStatusActive && d.Status != DatasetStatusArchived {
		return &InvalidTransitionError{Entity: "数据集", From: string(d.Status), To: string(DatasetStatusPurged)}
	}
	d.Status = DatasetStatusPurged
	return nil
}
