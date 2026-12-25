package resp

// BaseResp 基础响应参数
type BaseResp struct {
	Code int32  `json:"code"`           //响应码
	Msg  string `json:"msg"`            //响应消息
	Data any    `json:"data,omitempty"` //数据
}
