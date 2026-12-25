package req

type PageReq struct {
	Size    int32    `json:"size" form:"size" binding:"default=10"`      // 每页条数 默认10条
	Current int32    `json:"current" form:"current" binding:"default=1"` // 当前页, 默认1
	Asc     []string `json:"asc" form:"asc" binding:"omitempty"`         // 升序字段
	Desc    []string `json:"desc" form:"desc" binding:"omitempty"`       // 降序字段
}

// Pagination 返回分页信息
// 返回
//   int - limit 每页条数
//   int - offset 分页offset
func (p *PageReq) Pagination() (size int, offset int) {
	size = int(p.Size)
	current := int(p.Current)
	if size <= 0 {
		size = 10
	}
	if current <= 0 {
		current = 1
	}
	offset = (current - 1) * size
	return
}
