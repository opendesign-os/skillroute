package schemas

type ErrorModel struct {
	Type     string        `json:"type,omitempty" format:"uri" default:"about:blank" doc:"问题类型的 URI，省略时为 about:blank"`
	Title    string        `json:"title" doc:"状态码的标准短语"`
	Status   int           `json:"status" doc:"HTTP 状态码"`
	Detail   string        `json:"detail" doc:"这次错误的原因"`
	Instance string        `json:"instance,omitempty" format:"uri" doc:"这次错误的 URI"`
	Errors   []ErrorDetail `json:"errors,omitempty" doc:"字段级问题，逐条列出"`
}

type ErrorDetail struct {
	Message  string `json:"message" doc:"问题说明"`
	Location string `json:"location,omitempty" doc:"出问题的字段，如 body.filter.os、query.limit、path.skill"`
	Value    any    `json:"value,omitempty" doc:"收到的值"`
}

func (e *ErrorModel) Error() string {
	return e.Detail
}

func (e *ErrorModel) GetStatus() int {
	return e.Status
}

func (e *ErrorModel) ContentType(contentType string) string {
	if contentType == "application/json" {
		return "application/problem+json"
	}
	return contentType
}
