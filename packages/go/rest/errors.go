package rest

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/validation"
)

const (
	invalid     = "请求校验失败"
	missing     = "缺少必填字段"
	unsupported = "不支持的请求体类型"
)

var details = map[string]string{
	"validation failed":          invalid,
	"request body is required":   invalid,
	"request body read timeout":  "读取请求体超时",
	"cannot read request body":   "读取请求体失败",
	"unable to marshal response": "无法按请求的格式返回响应",
}

var messages = map[string]string{
	"invalid integer": "应为整数",
	"invalid float":   "应为数字",
	"invalid boolean": "应为布尔值",
}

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

func init() {
	huma.DefaultArrayNullable = false
	validation.MsgExpectedRequiredProperty = missing + "：%s"
	validation.MsgUnexpectedProperty = "未知字段"
	validation.MsgExpectedString = "应为字符串"
	validation.MsgExpectedInteger = "应为整数"
	validation.MsgExpectedNumber = "应为数字"
	validation.MsgExpectedBoolean = "应为布尔值"
	validation.MsgExpectedArray = "应为数组"
	validation.MsgExpectedObject = "应为对象"
	validation.MsgExpectedOneOf = "应为以下值之一：%s"
	validation.MsgExpectedMinimumNumber = "应大于或等于 %v"
	validation.MsgExpectedExclusiveMinimumNumber = "应大于 %v"
	validation.MsgExpectedMaximumNumber = "应小于或等于 %v"
	validation.MsgExpectedExclusiveMaximumNumber = "应小于 %v"
	validation.MsgExpectedMinLength = "长度应大于或等于 %d"
	validation.MsgExpectedMaxLength = "长度应小于或等于 %d"
	validation.MsgExpectedMinItems = "元素个数应大于或等于 %d"
	validation.MsgExpectedMaxItems = "元素个数应小于或等于 %d"
	huma.NewError = problem
}

func Fail(status int, detail string) *ErrorModel {
	return &ErrorModel{Title: http.StatusText(status), Status: status, Detail: detail}
}

func Refuse(w http.ResponseWriter, status int, detail string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(Fail(status, detail))
}

func problem(status int, detail string, errs ...error) huma.StatusError {
	failure := &ErrorModel{Status: status, Detail: detail}
	for _, err := range errs {
		if err != nil {
			failure.Errors = append(failure.Errors, translate(status, err))
		}
	}
	if detail == "request body is required" {
		failure.Errors = append(failure.Errors, ErrorDetail{Message: missing, Location: "body"})
	}
	if translated, ok := details[detail]; ok {
		failure.Detail = translated
	}
	switch {
	case status == http.StatusUnsupportedMediaType:
		failure.Detail, failure.Errors = unsupported, nil
	case failure.Detail == invalid && status == http.StatusBadRequest:
		failure.Status = http.StatusUnprocessableEntity
	}
	failure.Title = http.StatusText(failure.Status)
	return failure
}

func translate(status int, err error) ErrorDetail {
	original := &huma.ErrorDetail{Message: err.Error()}
	if converted, ok := err.(huma.ErrorDetailer); ok {
		original = converted.ErrorDetail()
	}
	detail := ErrorDetail{Message: original.Message, Location: original.Location, Value: original.Value}
	if name, ok := strings.CutPrefix(detail.Message, missing+"："); ok {
		return ErrorDetail{Message: missing, Location: detail.Location + "." + name}
	}
	switch {
	case strings.HasSuffix(detail.Message, " parameter is missing"):
		detail.Message, detail.Value = missing, nil
	case detail.Message == validation.MsgUnexpectedProperty:
		if parent, ok := detail.Value.(map[string]any); ok {
			detail.Value = parent[detail.Location[strings.LastIndex(detail.Location, ".")+1:]]
		}
	case detail.Location == "body" && status == http.StatusBadRequest:
		detail.Message, detail.Value = "不是有效的 JSON", nil
	case messages[detail.Message] != "":
		detail.Message = messages[detail.Message]
	}
	return detail
}
