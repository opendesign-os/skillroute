package middlewares

import (
	"net"
	"net/http"
	"net/url"
	"strings"
)

func Local(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		switch {
		case !loopback(r.Host):
			refuse(w, http.StatusForbidden, "个人模式只接受发往本机地址的请求")
		case origin != "" && !loopbackOrigin(origin):
			refuse(w, http.StatusForbidden, "个人模式不接受来自其他网页的请求")
		default:
			next.ServeHTTP(w, r)
		}
	})
}

func loopback(address string) bool {
	host := address
	if h, _, err := net.SplitHostPort(address); err == nil {
		host = h
	}
	host = strings.Trim(host, "[]")
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func loopbackOrigin(origin string) bool {
	u, err := url.Parse(origin)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && loopback(u.Host)
}
