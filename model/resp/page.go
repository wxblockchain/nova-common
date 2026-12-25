package resp

import "github.com/china-wanxiang-blockchain/nova-common/model/req"

// PageResp 分页响应参数
type PageResp struct {
	Size    int32    `json:"size" form:"size" binding:"default=10"`      // 每页条数 默认10条
	Current int32    `json:"current" form:"current" binding:"default=1"` // 当前页, 默认1
	Total   int64    `json:"total"`                                      // 总数
	Asc     []string `json:"asc" form:"asc" binding:"omitempty"`         // 升序字段
	Desc    []string `json:"desc" form:"desc" binding:"omitempty"`       // 降序字段
	List    any      `json:"list"`                                       // 列表数据
}

// FromReqAndData request转换成response
// 用于在需要分页返回数据时，将请求参数和总数转换成响应参数
// 参数
//   req *req.PageReq - 分页请求参数
//   total int64 - 总数
//   data any - 列表数据
// 返回
//   *PageResp - 分页响应参数
func FromReqAndData(req *req.PageReq, total int64, data any) *PageResp {
	current := req.Current
	if current <= 0 {
		current = 1
	}
	size := req.Size
	if size <= 0 {
		size = 10
	}

	if total > 0 {
		pages := (total-1)/int64(size) + 1
		current = min(current, int32(pages))
	}

	return &PageResp{
		Current: current,
		Size:    size,
		Total:   total,
		List:    data,
		Asc:     req.Asc,
		Desc:    req.Desc,
	}
}
