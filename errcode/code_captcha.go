package errcode

//错误码MM:02
var (
	//InvalidCaptchaTypeErr 验证码错误 全局验证码MM:02
	InvalidCaptchaTypeErr = ErrCode{Code: 9902001, Msg: "不支持的验证码类型"}
	GenerateCaptchaErr    = ErrCode{Code: 9902002, Msg: "验证码生成失败"}
	ValidateCaptchaErr    = ErrCode{Code: 9902003, Msg: "验证码验证失败"}
	InvalidCaptchaErr     = ErrCode{Code: 9902004, Msg: "验证码错误"}
	CaptchaExpiredErr     = ErrCode{Code: 9902005, Msg: "验证码已过期"}
)
