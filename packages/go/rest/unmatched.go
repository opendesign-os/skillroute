package rest

import (
	"net/http"
)

func unmatched(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler, pattern := mux.Handler(r)
		if pattern != "" {
			mux.ServeHTTP(w, r)
			return
		}
		handler.ServeHTTP(&rewriter{ResponseWriter: w, method: r.Method}, r)
	})
}

type rewriter struct {
	http.ResponseWriter
	method  string
	refused bool
}

func (u *rewriter) WriteHeader(status int) {
	switch status {
	case http.StatusNotFound:
		Refuse(u.ResponseWriter, status, "接口不存在")
	case http.StatusMethodNotAllowed:
		Refuse(u.ResponseWriter, status, "接口不支持 "+u.method+" 方法")
	default:
		u.ResponseWriter.WriteHeader(status)
		return
	}
	u.refused = true
}

func (u *rewriter) Write(data []byte) (int, error) {
	if u.refused {
		return len(data), nil
	}
	return u.ResponseWriter.Write(data)
}
