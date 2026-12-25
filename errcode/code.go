package errcode

//错误码定义说明
//[SS][MM][EEE]
//SS-服务编号, 2位
//MM-模块编号, 2位
//EEE-错误编号, 3位

//全局通用MM  :00
//全局文件MM  :01
//全局验证码MM:02
//

var (
	//SystemError 全局MM:00
	SystemError      = ErrCode{9999999, "系统内部错误"}
	InvalidParams    = ErrCode{9900000, "请求参数错误"}
	Unauthorized     = ErrCode{9900001, "无权访问资源"}
	PermissionDenied = ErrCode{9900002, "权限拒绝"}
	InvalidSource    = ErrCode{9900003, "无效的源"}
	SystemBusy       = ErrCode{9900004, "系统繁忙，请稍后重试"}

	//SignUploadError 全局文件MM:01
	SignUploadError   = ErrCode{Code: 9901001, Msg: "上传签名失败"}
	SignDownloadError = ErrCode{Code: 9901002, Msg: "下载签名失败"}

	//InvalidCaptchaTypeErr 验证码错误 全局验证码MM:02
	InvalidCaptchaTypeErr = ErrCode{Code: 9902001, Msg: "不支持的验证码类型"}
	GenerateCaptchaErr    = ErrCode{Code: 9902002, Msg: "验证码生成失败"}
	ValidateCaptchaErr    = ErrCode{Code: 9902003, Msg: "验证码验证失败"}
	InvalidCaptchaErr     = ErrCode{Code: 9902004, Msg: "验证码错误"}
	CaptchaExpiredErr     = ErrCode{Code: 9902005, Msg: "验证码已过期"}
)
