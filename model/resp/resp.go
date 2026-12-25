package resp

import (
	"net/http"

	"github.com/china-wanxiang-blockchain/nova-common/errcode"
	"github.com/gin-gonic/gin"
)

// Success 请求成功
// 参数
//   c - rest上下文
//   data - 响应数据
func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, BaseResp{
		Code: 0,
		Msg:  "success",
		Data: data,
	})
}

// Fail 请求失败
// 参数
//   c - rest上下文
//   err - 业务错误
func Fail(c *gin.Context, err *errcode.BizErr) {
	c.JSON(http.StatusOK, BaseResp{
		Code: err.Code,
		Msg:  err.Msg,
	})
}

// BadRequest 请求错误
func BadRequest(c *gin.Context, err error) {
	c.JSON(http.StatusOK, BaseResp{
		Code: errcode.InvalidParams.Code,
		Msg:  err.Error(),
	})
}

// Unauthorized 未授权的访问
func Unauthorized(c *gin.Context, err error) {
	c.JSON(http.StatusOK, BaseResp{
		Code: errcode.Unauthorized.Code,
		Msg:  err.Error(),
	})
}

// FailWithData 请求失败并携带数据
// 参数
//   c - rest上下文
//   err - 业务错误
//   data - 业务数据
func FailWithData(c *gin.Context, err *errcode.BizErr, data interface{}) {
	c.JSON(http.StatusOK, BaseResp{
		Code: err.Code,
		Msg:  err.Msg,
		Data: data,
	})
}
