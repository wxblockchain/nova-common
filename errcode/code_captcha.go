package errcode

//错误码MM:02
var (
	//InvalidCaptchaTypeErr 验证码错误 全局验证码MM:02
	InvalidCaptchaTypeErr = ErrCode{Code: 9902001, Msg: "不支持的验证码类型"}
	GenerateCaptchaErr    = ErrCode{Code: 9902002, Msg: "验证码生成失败"}
	ValidateCaptchaErr    = ErrCode{Code: 9902003, Msg: "验证码验证失败"}
	InvalidCaptchaErr     = ErrCode{Code: 9902004, Msg: "验证码错误"}
	CaptchaExpiredErr     = ErrCode{Code: 9902005, Msg: "验证码已过期"}
	RequiredErr           = ErrCode{Code: 9902006, Msg: "前置验证码必填"}
	MismatchErr           = ErrCode{Code: 9902007, Msg: "验证码token不匹配"}
	InvalidRequestErr     = ErrCode{Code: 9902008, Msg: "非法的验证码请求"}
	UnsupportedTypeErr    = ErrCode{Code: 9902009, Msg: "不支持的验证码类型"}
	RequestLimitErr       = ErrCode{Code: 9902010, Msg: "请求次数超限"}
	TokenAlreadyUsedErr   = ErrCode{Code: 9902011, Msg: "token已使用"}
)
