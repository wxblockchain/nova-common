package errcode

//错误码定义说明
//[SS][MM][EEE]
//SS-服务编号, 2位
//MM-模块编号, 2位
//EEE-错误编号, 3位

//全局通用MM  :00
//全局文件MM  :01
//全局验证码MM:02

var (
	//SystemError 全局MM:00
	SystemError      = ErrCode{9999999, "系统内部错误"}
	InvalidParams    = ErrCode{9900000, "请求参数错误"}
	Unauthorized     = ErrCode{9900001, "无权访问资源"}
	PermissionDenied = ErrCode{9900002, "权限拒绝"}
	InvalidSource    = ErrCode{9900003, "无效的源"}
	SystemBusy       = ErrCode{9900004, "系统繁忙，请稍后重试"}
)
