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

type PageData struct {
	Data       any `json:"data"`
	PageNumber int `json:"pageNumber"` // 当前页码

	Total     int64 `json:"total"`     // 总数据量
	TotalPage int   `json:"totalPage"` // 总页数

	PageSize int `json:"pageSize"` // 每页最大数据量
}

func NewPageData(data any, pageNumber int, total int64, totalPage int, pageSize int) *PageData {
	return &PageData{
		Data:       data,
		PageNumber: pageNumber,

		Total:     total,
		TotalPage: totalPage,

		PageSize: pageSize,
	}
}
