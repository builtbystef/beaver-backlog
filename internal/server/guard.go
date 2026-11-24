package server

import (
	"fmt"
	"mime"
	"net/http"
)

// guard rejects requests a web page in the user's browser could forge
// against a loopback server:
//   - Host must be 127.0.0.1:<port> or localhost:<port> (DNS rebinding).
//   - Mutating requests must carry our own Origin (cross-site requests).
//   - Requests with a body must be application/json. A bodyless DELETE
//     is exempt; a cross-site DELETE needs a preflight we never grant.
func guard(port int, next http.Handler) http.Handler {
	hosts := map[string]bool{
		fmt.Sprintf("127.0.0.1:%d", port): true,
		fmt.Sprintf("localhost:%d", port): true,
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !hosts[r.Host] {
			http.Error(w, "forbidden host", http.StatusForbidden)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			if !hosts[trimScheme(r.Header.Get("Origin"))] {
				http.Error(w, "forbidden origin", http.StatusForbidden)
				return
			}
			mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
			if r.ContentLength != 0 && mt != "application/json" {
				http.Error(w, "content type must be application/json", http.StatusForbidden)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func trimScheme(origin string) string {
	const p = "http://"
	if len(origin) > len(p) && origin[:len(p)] == p {
		return origin[len(p):]
	}
	return ""
}
