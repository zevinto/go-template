package utils

import (
	"fmt"

	"github.com/gofrs/uuid/v5"
)

func GenerateUUID() (string, error) {
	// 使用 UUIDv7 生成唯一的、时间有序的 JWT ID，对数据库索引更友好
	id, err := uuid.NewV7()
	if err != nil {
		return "", fmt.Errorf("failed to generate JTI: %w", err)
	}
	return id.String(), nil
}
