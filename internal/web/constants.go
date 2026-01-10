// Package web provides HTTP utilities including template rendering,
// error handling, image upload processing, and request parsing.
package web

//--------------------------------------------------------------------------------------|

// Cookie and route constants used throughout the web package.
const (
	CookieSessionID = "session_id"

	// Routes
	RoutePosts         = "/posts"
	RouteCategories    = "/categories"
	RouteNotifications = "/notifications"
	RouteAdmin         = "/admin"
	RouteLogin         = "/login"
	RouteRegister      = "/register"
)
