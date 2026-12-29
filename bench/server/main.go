// The pretend Secret Manager that every program calls: it says always the same, as fast
// as it can. Prints its port.
package main

import (
	"fmt"
	"net"
	"net/http"
	"strings"
)

func main() {
	var list strings.Builder
	list.WriteString(`{"secrets":[`)
	for i := 0; i < 1000; i++ {
		if i > 0 {
			list.WriteByte(',')
		}
		fmt.Fprintf(&list, `{"name":"projects/montreal-shop/secrets/café-%d","replication":{"automatic":{}},"createTime":"2026-11-0%dT12:30:15.123456Z","labels":{"city":"montreal","shop":"n%d"},"etag":"\"16a%dc\""}`, i, i%9+1, i%40, i)
	}
	list.WriteString(`],"totalSize":1000}`)
	all := []byte(list.String())
	one := []byte(`{"name":"projects/montreal-shop/secrets/db/versions/3","payload":{"data":"Y2Fmw6kgYXUgbGFpdA==","dataCrc32c":"1412390216"}}`)
	missing := []byte(`{"error":{"code":404,"message":"Secret [projects/1/secrets/gone] not found.","status":"NOT_FOUND","details":[{"@type":"type.googleapis.com/google.rpc.ErrorInfo","reason":"RESOURCE_NOT_FOUND","domain":"secretmanager.googleapis.com","metadata":{"service":"secretmanager.googleapis.com"}}]}}`)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
			http.Error(w, "who are you?", 401)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=UTF-8")
		switch {
		case strings.Contains(r.URL.Path, "/gone"):
			w.WriteHeader(404)
			w.Write(missing)
		case strings.HasSuffix(r.URL.Path, "/secrets"):
			w.Write(all)
		default:
			w.Write(one)
		}
	})
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	fmt.Println(l.Addr().(*net.TCPAddr).Port)
	http.Serve(l, nil)
}
