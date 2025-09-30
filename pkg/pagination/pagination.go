package pagination

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

type PageInfo struct {
	Page     int `form:"page" binding:"omitempty,min=1"`
	PageSize int `form:"page_size" binding:"omitempty,min=1,max=100"`
}

func GetPageInfo(c *gin.Context) PageInfo {
	pageInfo := PageInfo{Page: 1, PageSize: 10}
	if page := c.Query("page"); page != "" {
		if p, err := strconv.Atoi(page); err == nil && p > 0 {
			pageInfo.Page = p
		}
	}

	if pageSize := c.Query("page_size"); pageSize != "" {
		if ps, err := strconv.Atoi(pageSize); err == nil && ps > 0 && ps <= 100 {
			pageInfo.PageSize = ps
		}
	}
	return pageInfo
}

func (p PageInfo) GetOffset() int {
	return (p.Page - 1) * p.PageSize
}

func (p PageInfo) GetLimit() int {
	return p.PageSize
}
