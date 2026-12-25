package resp

type PageResp struct {
	Size    int32    `json:"size" form:"size" binding:"default=10"`      // 每页条数 默认10条
	Current int32    `json:"current" form:"current" binding:"default=1"` // 当前页, 默认1
	Total   int64    `json:"total"`                                      // 总数
	Asc     []string `json:"asc" form:"asc" binding:"omitempty"`         // 升序字段
	Desc    []string `json:"desc" form:"desc" binding:"omitempty"`       // 降序字段
	List    any      `json:"list"`                                       // 列表数据
}
