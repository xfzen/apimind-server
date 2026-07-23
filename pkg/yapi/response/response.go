package response

const SuccessMessage = "成功！"

type Envelope struct {
	ErrCode int64  `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
	Data    any    `json:"data"`
}

func Success(data any) Envelope {
	return Envelope{ErrCode: 0, ErrMsg: SuccessMessage, Data: data}
}

func Error(code int64, msg string) Envelope {
	return Envelope{ErrCode: code, ErrMsg: msg, Data: nil}
}
