package errcode

type ErrCode struct {
	Code int32
	Msg  string
}

type BizErr struct {
	ErrCode
	Original error
}

func (e *BizErr) Error() string {
	return e.Msg
}

func New(err ErrCode) *BizErr {
	return &BizErr{
		ErrCode: err,
	}
}

func NewWithErr(errCode ErrCode, err error) *BizErr {
	return &BizErr{
		ErrCode:  errCode,
		Original: err,
	}
}

func NewWithMsg(errCode ErrCode, msg string) *BizErr {
	return &BizErr{
		ErrCode: ErrCode{
			errCode.Code,
			msg,
		},
	}
}

func NewInternalError(err error) *BizErr {
	return &BizErr{
		ErrCode:  SystemError,
		Original: err,
	}
}
