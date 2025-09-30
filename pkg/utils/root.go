package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

var (
	projectRoot string
	once        sync.Once
)

// GetProjectRoot 获取项目根目录
// 使用 sync.Once 确保只查找一次，提高性能
func GetProjectRoot() (string, error) {
	var err error
	once.Do(func() {
		projectRoot, err = findProjectRoot()
	})
	return projectRoot, err
}

// MustGetProjectRoot 获取项目根目录，如果失败则 panic
func MustGetProjectRoot() string {
	root, err := GetProjectRoot()
	if err != nil {
		panic(fmt.Sprintf("failed to get project root: %v", err))
	}
	return root
}

// GetProjectPath 获取项目内文件的绝对路径
// 例如: GetProjectPath("config", "config.yaml") -> "/path/to/project/config/config.yaml"
func GetProjectPath(paths ...string) (string, error) {
	root, err := GetProjectRoot()
	if err != nil {
		return "", err
	}

	fullPaths := append([]string{root}, paths...)
	return filepath.Join(fullPaths...), nil
}

// MustGetProjectPath 获取项目内文件的绝对路径，如果失败则 panic
func MustGetProjectPath(paths ...string) string {
	path, err := GetProjectPath(paths...)
	if err != nil {
		panic(fmt.Sprintf("failed to get project path: %v", err))
	}
	return path
}

// findProjectRoot 查找项目根目录的核心实现
func findProjectRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("get current directory: %w", err)
	}

	for {
		// 检查当前目录是否包含 go.mod 文件
		goModPath := filepath.Join(dir, "go.mod")
		if info, err := os.Stat(goModPath); err == nil && !info.IsDir() {
			return dir, nil
		}

		// 向上一级目录
		parent := filepath.Dir(dir)
		if parent == dir {
			// 已到达文件系统根目录
			break
		}
		dir = parent
	}

	return "", fmt.Errorf("go.mod not found")
}

// IsInProject 检查给定路径是否在项目内
func IsInProject(path string) (bool, error) {
	root, err := GetProjectRoot()
	if err != nil {
		return false, err
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return false, err
	}

	rel, err := filepath.Rel(root, absPath)
	if err != nil {
		return false, err
	}

	// 如果相对路径以 "../" 开头，说明不在项目内
	return !filepath.IsAbs(rel) && !(string(rel[0]) == ".."), nil
}
