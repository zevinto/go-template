package utils

// Contains 判断切片中是否包含某个元素（字符串版）
func Contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
