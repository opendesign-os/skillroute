package middlewares

import "net/http"

func Unmatched(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler, pattern := mux.Handler(r)
		if pattern != "" {
			mux.ServeHTTP(w, r)
			return
		}
		handler.ServeHTTP(&unmatched{ResponseWriter: w, method: r.Method}, r)
	})
}

type unmatched struct {
	http.ResponseWriter
	method  string
	refused bool
}

func (u *unmatched) WriteHeader(status int) {
	switch status {
	case http.StatusNotFound:
		refuse(u.ResponseWriter, status, "接口不存在")
	case http.StatusMethodNotAllowed:
		refuse(u.ResponseWriter, status, "接口不支持 "+u.method+" 方法")
	default:
		u.ResponseWriter.WriteHeader(status)
		return
	}
	u.refused = true
}

func (u *unmatched) Write(data []byte) (int, error) {
	if u.refused {
		return len(data), nil
	}
	return u.ResponseWriter.Write(data)
}
