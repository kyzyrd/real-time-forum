// Package config provides application configuration management,
// dependency injection, database initialization, and route setup.
package config

import (
	"context"
	"database/sql"
	"fmt"
	"forum/internal/admin"
	"forum/internal/audit"
	"forum/internal/auth"
	"forum/internal/categories"
	"forum/internal/comments"
	"forum/internal/moderator"
	"forum/internal/notifications"
	"forum/internal/posts"
	"forum/internal/sessions"
	"forum/internal/utils"
	"forum/internal/websocket"
	"log"
	"net/http"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

//--------------------------------------------------------------------------------------|

const (
	defaultPort       = 8443
	defaultDBPath     = "./assets/database/forum.db"
	defaultSchemaPath = "./assets/database/schema.sql"
	DefaultStaticDir  = "./assets/static/"

	ReadTimeout     = 15 * time.Second
	WriteTimeout    = 15 * time.Second
	IdleTimeout     = 60 * time.Second
	ShutdownTimeout = 5 * time.Second
	DatabaseTimeout = 5 * time.Second
)

//--------------------------------------------------------------------------------------|

type Config struct {
	DB       *sql.DB
	Port     int
	CertFile string
	KeyFile  string
}

//--------------------------------------------------------------------------------------|

// Container holds all application dependencies.
type Container struct {
	Sessions            *sessions.SessionManager
	AuthRepo            auth.Repository
	PostsRepo           posts.Repository
	CategoriesRepo      categories.Repository
	CommentsRepo        comments.Repository
	AdminRepo           admin.Repository
	ModeratorRepo       moderator.Repository
	NotificationsRepo   notifications.Repository
	StaticDir           string
	ForceHTTPS          bool
	AuthCfg             auth.OAuthConfig
	Hub                 *websocket.Hub
	ChatRepo            websocket.ChatRepository
	NotificationService *notifications.Service
	AuditService        *audit.Service
	PostsUseCase        posts.UseCase
	CommentsUseCase     comments.UseCase
	AuthUseCase         auth.UseCase
	AdminUseCase        admin.UseCase
	ModeratorUseCase    moderator.UseCase
}

//--------------------------------------------------------------------------------------|

type appConfig struct {
	Port       int
	DBPath     string
	SchemaPath string
	StaticDir  string
	ForceHTTPS bool
	CertFile   string
	KeyFile    string
}

//--------------------------------------------------------------------------------------|

func Setup(ctx context.Context) (*Config, http.Handler, error) {
	appCfg := loadAppConfig()

	db, err := initDB(appCfg.DBPath, appCfg.SchemaPath)
	if err != nil {
		return nil, nil, err
	}

	container, err := NewContainer(db, appCfg)
	if err != nil {
		db.Close()
		return nil, nil, err
	}

	mux := http.NewServeMux()
	handler := RegisterRoutes(mux, container)

	// Start WebSocket Hub
	go container.Hub.Run(ctx)

	cfg := &Config{
		DB:       db,
		Port:     appCfg.Port,
		CertFile: appCfg.CertFile,
		KeyFile:  appCfg.KeyFile,
	}

	return cfg, handler, nil
}

//--------------------------------------------------------------------------------------|

func loadAppConfig() appConfig {
	_ = utils.LoadEnv(".env")

	return appConfig{
		Port:       utils.GetIntEnv("PORT", defaultPort),
		DBPath:     utils.Getenv("DB_PATH", defaultDBPath),
		SchemaPath: utils.Getenv("SCHEMA_PATH", defaultSchemaPath),
		StaticDir:  utils.Getenv("STATIC_DIR", DefaultStaticDir),
		ForceHTTPS: utils.Getenv("FORCE_HTTPS", "false") == "true",
		CertFile:   utils.Getenv("CERT_FILE", "./certs/cert.pem"),
		KeyFile:    utils.Getenv("KEY_FILE", "./certs/key.pem"),
	}
}

//--------------------------------------------------------------------------------------|

func initDB(dbPath, schemaPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open db: %v", err)
	}

	if err := Migrate(db, schemaPath); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate db: %v", err)
	}
	return db, nil
}

//--------------------------------------------------------------------------------------|

func NewContainer(db *sql.DB, appCfg appConfig) (*Container, error) {
	authCfg := auth.OAuthConfig{
		GoogleClientID:     utils.Getenv("GOOGLE_CLIENT_ID", ""),
		GoogleClientSecret: utils.Getenv("GOOGLE_CLIENT_SECRET", ""),
		GoogleRedirectURI:  utils.Getenv("GOOGLE_REDIRECT_URI", "https://localhost:8443/auth/google/callback"),
		GithubClientID:     utils.Getenv("GITHUB_CLIENT_ID", ""),
		GithubClientSecret: utils.Getenv("GITHUB_CLIENT_SECRET", ""),
		ForceHTTPS:         appCfg.ForceHTTPS,
	}

	chatRepo := websocket.NewChatRepository(db)
	notificationsRepo := notifications.NewRepository(db)
	hasher := auth.NewHasher()
	authRepo := auth.NewRepository(db, hasher)
	hub := websocket.NewHub(chatRepo, notificationsRepo, authRepo)
	auditService := audit.NewService(audit.NewRepository(db))

	return &Container{
		Sessions:            sessions.NewSessionManager(db, sessions.DefaultSessionTTL),
		AuthRepo:            authRepo,
		PostsRepo:           posts.NewRepository(db),
		CategoriesRepo:      categories.NewRepository(db),
		CommentsRepo:        comments.NewRepository(db),
		AdminRepo:           admin.NewRepository(db),
		ModeratorRepo:       moderator.NewRepository(db),
		NotificationsRepo:   notificationsRepo,
		StaticDir:           appCfg.StaticDir,
		ForceHTTPS:          appCfg.ForceHTTPS,
		AuthCfg:             authCfg,
		Hub:                 hub,
		ChatRepo:            chatRepo,
		NotificationService: notifications.NewService(notificationsRepo, hub),
		AuditService:        auditService,
		PostsUseCase:        posts.NewUseCase(posts.NewRepository(db), categories.NewRepository(db), notifications.NewService(notificationsRepo, hub), auditService),
		CommentsUseCase:     comments.NewUseCase(comments.NewRepository(db), posts.NewRepository(db), notifications.NewService(notificationsRepo, hub), auditService),
		AuthUseCase:         auth.NewUseCase(authRepo, sessions.NewSessionManager(db, sessions.DefaultSessionTTL), auditService),
		AdminUseCase:        admin.NewUseCase(admin.NewRepository(db), posts.NewRepository(db), comments.NewRepository(db), auditService),
		ModeratorUseCase:    moderator.NewUseCase(moderator.NewRepository(db), auditService),
	}, nil
}

//--------------------------------------------------------------------------------------|

func (c *Config) Close() {
	if err := c.DB.Close(); err != nil {
		log.Printf("Error closing database: %v", err)
	}
}
