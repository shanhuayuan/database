package database

type PageOption struct {
	Page int `json:"page" form:"page"`
	Size int `json:"size" form:"size"`
}

func (p PageOption) Offset() int {
	return (p.Page - 1) * p.Size
}

func (p PageOption) TotalPage(total int64) int {
	if total <= 0 {
		return 0
	}

	return int((total + int64(p.Size) - 1) / int64(p.Size))
}

func NewPageOption(page, size int) PageOption {
	if page <= 0 {
		page = 1
	}

	switch {
	case size <= 0:
		size = 10
	case size >= 100:
		size = 100
	}

	return PageOption{Page: page, Size: size}
}

type PageData[T any] struct {
	Data  []T   `json:"data"`
	Total int64 `json:"total"`

	PageNumber int `json:"pageNumber"` // 当前页码

	PageSize  int `json:"pageSize"`  // 每页条数
	TotalPage int `json:"totalPage"` // 总页数
}
