package domain

import "regexp"

// datasetIDPattern 约束数据集标识符：小写字母开头，仅含小写字母、数字与连字符。
var datasetIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,63}$`)

// ValidDatasetID 判断数据集标识符是否合法。
func ValidDatasetID(id string) bool {
	return datasetIDPattern.MatchString(id)
}

// ValidEntityID 判断通用实体标识符是否非空且不包含空白字符。
func ValidEntityID(id string) bool {
	if id == "" {
		return false
	}
	for _, r := range id {
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' {
			return false
		}
	}
	return true
}
