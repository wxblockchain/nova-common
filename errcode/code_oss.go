package errcode

//全局文件MM:01
var (
	SignUploadError   = ErrCode{Code: 9901001, Msg: "上传签名失败"}
	SignDownloadError = ErrCode{Code: 9901002, Msg: "下载签名失败"}
	InvalidSignature  = ErrCode{Code: 9901003, Msg: "签名错误"}     //签名错误
	UploadError       = ErrCode{Code: 9901004, Msg: "上传错误"}     //上传错误
	SignatureExpired  = ErrCode{Code: 9901005, Msg: "签名过期"}     //签名过期
	DownloadError     = ErrCode{Code: 9901006, Msg: "文件下载失败"} //文件下载失败
)
