// Package middleware provides HTTP middleware functions for authentication,
// authorization, rate limiting, security headers, and request validation.
package middleware

import "net/http"

//--------------------------------------------------------------------------------------|

// Middleware represents a function that wraps an http.Handler.
type Middleware func(http.Handler) http.Handler

//--------------------------------------------------------------------------------------|

// Chain combines multiple middlewares into a single middleware.
// Middlewares are executed in the order they are provided.
func Chain(middlewares ...Middleware) Middleware {
	return func(final http.Handler) http.Handler {
		for i := len(middlewares) - 1; i >= 0; i-- {
			final = middlewares[i](final)
		}
		return final
	}
}
