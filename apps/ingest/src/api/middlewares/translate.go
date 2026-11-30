package middlewares

import "github.com/danielgtaylor/huma/v2"

var details = map[string]string{
	"validation failed":          "请求校验失败",
	"request body is required":   "缺少请求体",
	"request body read timeout":  "读取请求体超时",
	"cannot read request body":   "读取请求体失败",
	"unable to marshal response": "无法按请求的格式返回响应",
}

func Translate(_ huma.Context, _ string, v any) (any, error) {
	if failure, ok := v.(*huma.ErrorModel); ok {
		if detail, found := details[failure.Detail]; found {
			failure.Detail = detail
		}
	}
	return v, nil
}
