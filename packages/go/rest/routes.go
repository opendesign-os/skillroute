package rest

import (
	"github.com/danielgtaylor/huma/v2"
)

var descriptions = map[string]string{
	"200": "成功",
	"201": "已创建",
	"202": "已受理，在后台处理",
	"204": "成功，没有响应体",
	"401": "未认证",
	"403": "没有权限",
	"404": "资源不存在或看不到",
	"409": "状态冲突",
	"413": "请求体过大",
	"415": "不支持的请求体类型",
	"422": "请求校验失败",
	"500": "内部错误",
	"502": "外部系统调用失败",
	"503": "服务不可用",
}

func Operation(id, method, path, summary, tag string, errors ...int) huma.Operation {
	return huma.Operation{OperationID: id, Method: method, Path: path, Summary: summary, Tags: []string{tag}, Errors: errors}
}

func Describe(oapi *huma.OpenAPI) {
	for _, item := range oapi.Paths {
		for _, op := range []*huma.Operation{item.Get, item.Post, item.Put, item.Patch, item.Delete} {
			if op == nil {
				continue
			}
			for code, response := range op.Responses {
				response.Description = descriptions[code]
			}
		}
	}
}
