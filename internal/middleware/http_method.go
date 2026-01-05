package middleware

import (
	"net/http"
)

//--------------------------------------------------------------------------------------|

func RequireMethod(method string) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.Method != method {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusMethodNotAllowed)
				w.Write([]byte(`{"error": "Method not allowed"}`))
				return
			}
			next(w, r)
		}
	}
}

//--------------------------------------------------------------------------------------|

func RequirePOST(next http.HandlerFunc) http.HandlerFunc {
	return RequireMethod(http.MethodPost)(next)
}

//--------------------------------------------------------------------------------------|

func RequireGET(next http.HandlerFunc) http.HandlerFunc {
	return RequireMethod(http.MethodGet)(next)
}
