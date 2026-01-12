// Package config provides application configuration management,
// dependency injection, database initialization, and route setup.
package config

import (
	"forum/internal/admin"
	"forum/internal/auth"
	"forum/internal/categories"
	"forum/internal/comments"
	"forum/internal/middleware"
	"forum/internal/models"
	"forum/internal/moderator"
	"forum/internal/notifications"
	"forum/internal/posts"
	"forum/internal/web"
	"forum/internal/websocket"
	"net/http"
	"strings"
)

//--------------------------------------------------------------------------------------|

// RegisterRoutes sets up all handles for the application's HTTP routes,
// applying common middleware and grouping routes by functionality.
func RegisterRoutes(mux *http.ServeMux, c *Container) http.Handler {
	commonMiddleware := middleware.Chain(
		middleware.RecoverPanic(),
		middleware.SecurityHeaders,
		middleware.NewRateLimiter(300).Limit,
		middleware.Identity(c.Sessions, c.AuthRepo),
	)
	handler := commonMiddleware(mux)

	mux.Handle("/static/", http.StripPrefix("/static/", web.FileServer(c.StaticDir)))

	mux.HandleFunc("/ws", middleware.RequireLogin(func(w http.ResponseWriter, r *http.Request) {
		identity := models.GetIdentity(r.Context())
		websocket.ServeWs(c.Hub, w, r, identity.ID)
	}))

	authH := &auth.Handler{
		UseCase:    c.AuthUseCase,
		ForceHTTPS: c.ForceHTTPS,
		OAuthCfg:   c.AuthCfg,
	}
	postH := &posts.Handler{
		UseCase: c.PostsUseCase,
	}
	commentH := &comments.Handler{
		UseCase: c.CommentsUseCase,
	}
	categoryH := &categories.Handler{
		Repo: c.CategoriesRepo,
	}
	adminH := &admin.Handler{
		UseCase: c.AdminUseCase,
	}
	moderatorH := &moderator.Handler{
		UseCase: c.ModeratorUseCase,
	}
	notificationH := &notifications.Handler{
		Repo: c.NotificationsRepo,
	}
	chatH := &websocket.ChatHandler{
		Repo:     c.ChatRepo,
		Hub:      c.Hub,
		UserRepo: c.AuthRepo,
		Uploader: c.PostsUseCase,
	}

	// Auth routes
	mux.HandleFunc(web.RouteLogin, web.NewAppHandler(web.SPAOrAPI(web.OnlyMethod(http.MethodPost, authH.Login))))
	mux.HandleFunc("/register", web.NewAppHandler(web.SPAOrAPI(web.OnlyMethod(http.MethodPost, authH.Register))))
	mux.HandleFunc("/logout", web.NewAppHandler(web.OnlyMethod(http.MethodPost, authH.Logout)))
	mux.HandleFunc("/api/me", web.NewAppHandler(authH.Me))
	mux.HandleFunc("/api/profile", middleware.RequireLogin(web.NewAppHandler(web.OnlyMethod(http.MethodPut, authH.UpdateProfile))))

	// OAuth routes
	mux.HandleFunc("/auth/google/login", web.NewAppHandler(authH.GoogleLogin))
	mux.HandleFunc("/auth/google/callback", web.NewAppHandler(authH.GoogleCallback))
	mux.HandleFunc("/auth/github/login", web.NewAppHandler(authH.GithubLogin))
	mux.HandleFunc("/auth/github/callback", web.NewAppHandler(authH.GithubCallback))

	// Notification routes
	mux.HandleFunc("/notifications", middleware.RequireLogin(web.NewAppHandler(web.SPAOrAPI(notificationH.List))))
	mux.HandleFunc("/notifications/unread-count", middleware.RequireLogin(web.NewAppHandler(notificationH.GetUnreadCountHandler)))
	mux.HandleFunc("/notifications/mark-read", middleware.RequireLogin(web.NewAppHandler(web.OnlyMethod(http.MethodPost, notificationH.MarkAsRead))))
	mux.HandleFunc("/notifications/mark-all-read", middleware.RequireLogin(web.NewAppHandler(web.OnlyMethod(http.MethodPost, notificationH.MarkAllAsRead))))

	// Post routes
	mux.HandleFunc(web.RoutePosts, web.NewAppHandler(web.SPAOrAPI(postH.GetPosts)))
	mux.HandleFunc("/posts/", web.NewAppHandler(web.SPAOrAPI(postH.GetPost)))
	mux.HandleFunc("/posts/create", middleware.RequireLogin(web.NewAppHandler(web.SPAOrAPI(postH.CreatePost))))
	mux.HandleFunc("/posts/edit/", middleware.RequireLogin(web.NewAppHandler(web.SPAOrAPI(postH.EditPost))))
	mux.HandleFunc("/posts/delete", middleware.RequireLogin(web.NewAppHandler(web.OnlyMethod(http.MethodPost, postH.DeletePost))))

	// Comment routes
	mux.HandleFunc("/comments/create", middleware.RequireLogin(web.NewAppHandler(web.OnlyMethod(http.MethodPost, commentH.Create))))
	mux.HandleFunc("/comments/delete", middleware.RequireLogin(web.NewAppHandler(web.OnlyMethod(http.MethodPost, commentH.Delete))))

	// Category routes
	mux.HandleFunc(web.RouteCategories, web.NewAppHandler(web.SPAOrAPI(categoryH.List)))
	mux.HandleFunc("/categories/create", middleware.RequireAdmin()(web.NewAppHandler(web.SPAOrAPI(categoryH.Create))))

	// Like routes
	mux.HandleFunc("/likes", middleware.RequireLogin(web.NewAppHandler(web.OnlyMethod(http.MethodPost, postH.Like))))

	// Moderator routes
	mux.HandleFunc("/moderator/request", middleware.RequireLogin(web.NewAppHandler(web.SPAOrAPI(moderatorH.RequestModerator))))
	mux.HandleFunc("/report", middleware.RequireLogin(web.NewAppHandler(web.OnlyMethod(http.MethodPost, moderatorH.ReportContent))))

	// Admin routes
	mux.HandleFunc("/admin", middleware.RequireModerator()(web.NewAppHandler(web.SPAOrAPI(adminH.Dashboard))))
	mux.HandleFunc("/admin/users/promote", middleware.RequireAdmin()(web.NewAppHandler(web.OnlyMethod(http.MethodPost, adminH.PromoteUser))))
	mux.HandleFunc("/admin/reports/resolve", middleware.RequireModerator()(web.NewAppHandler(web.OnlyMethod(http.MethodPost, adminH.ResolveReport))))

	mux.HandleFunc("/admin/posts/approve", middleware.RequireModerator()(web.NewAppHandler(web.OnlyMethod(http.MethodPost, adminH.ApprovePost))))
	mux.HandleFunc("/admin/posts/reject", middleware.RequireModerator()(web.NewAppHandler(web.OnlyMethod(http.MethodPost, adminH.RejectPost))))
	mux.HandleFunc("/admin/comments/approve", middleware.RequireModerator()(web.NewAppHandler(web.OnlyMethod(http.MethodPost, adminH.ApproveComment))))
	mux.HandleFunc("/admin/comments/reject", middleware.RequireModerator()(web.NewAppHandler(web.OnlyMethod(http.MethodPost, adminH.RejectComment))))

	// Chat routes
	mux.HandleFunc("/api/messages", middleware.RequireLogin(web.NewAppHandler(chatH.GetMessages)))
	mux.HandleFunc("/api/online-users", middleware.RequireLogin(web.NewAppHandler(chatH.GetOnlineUsers)))
	mux.HandleFunc("/api/chat/upload", middleware.RequireLogin(web.NewAppHandler(chatH.UploadImage)))

	// SPA support: Fallback to index.html for all other routes
	mux.Handle("/", web.NewAppHandler(func(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {
		if strings.HasPrefix(r.URL.Path, "/api/") || strings.HasPrefix(r.URL.Path, "/static/") {
			http.NotFound(w, r)
			return nil
		}
		http.ServeFile(w, r, "assets/static/index.html")
		return nil
	}))

	return handler
}
