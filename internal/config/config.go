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

	"forum/internal/infrastructure/storage"

	_ "github.com/mattn/go-sqlite3"
)

//--------------------------------------------------------------------------------------|

const (
	// defaultPort is used if no PORT environment variable is provided.
	defaultPort = 8443
	// defaultDBPath is the default location for the SQLite database file.
	defaultDBPath = "./assets/database/forum.db"
	// defaultSchemaPath is the path to the SQL schema file used for migrations.
	defaultSchemaPath = "./assets/database/schema.sql"
	// DefaultStaticDir is the root directory for serving static assets.
	DefaultStaticDir = "./assets/static/"

	// ReadTimeout is the maximum duration for reading the entire request.
	ReadTimeout = 15 * time.Second
	// WriteTimeout is the maximum duration before timing out writes of the response.
	WriteTimeout = 15 * time.Second
	// IdleTimeout is the maximum amount of time to wait for the next request when keep-alives are enabled.
	IdleTimeout = 60 * time.Second
	// ShutdownTimeout is the duration to wait for the server to gracefully shut down.
	ShutdownTimeout = 5 * time.Second
	// DatabaseTimeout is the maximum duration for a database operation.
	DatabaseTimeout = 5 * time.Second
)

//--------------------------------------------------------------------------------------|

// Config holds the server-level configuration.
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

// Setup initializes the application by loading configuration, connecting to the database,
// setting up dependencies, and configuring routes.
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

// NewContainer assembles and initializes all application dependencies and usecases.
func NewContainer(db *sql.DB, appCfg appConfig) (*Container, error) {
	authCfg := auth.OAuthConfig{
		GoogleClientID:     utils.Getenv("GOOGLE_CLIENT_ID", ""),
		GoogleClientSecret: utils.Getenv("GOOGLE_CLIENT_SECRET", ""),
		GoogleRedirectURI:  utils.Getenv("GOOGLE_REDIRECT_URI", "https://localhost:8443/auth/google/callback"),
		GithubClientID:     utils.Getenv("GITHUB_CLIENT_ID", ""),
		GithubClientSecret: utils.Getenv("GITHUB_CLIENT_SECRET", ""),
		ForceHTTPS:         appCfg.ForceHTTPS,
	}

	// Repositories
	authRepo := auth.NewRepository(db, auth.NewHasher())
	postsRepo := posts.NewRepository(db)
	categoriesRepo := categories.NewRepository(db)
	commentsRepo := comments.NewRepository(db)
	adminRepo := admin.NewRepository(db)
	moderatorRepo := moderator.NewRepository(db)
	notificationsRepo := notifications.NewRepository(db)
	chatRepo := websocket.NewChatRepository(db)
	auditRepo := audit.NewRepository(db)

	// Infrastructure & Shared Services
	sessionMgr := sessions.NewSessionManager(db, sessions.DefaultSessionTTL)
	imgStorage := storage.NewLocalStorage(appCfg.StaticDir+"uploads", "/static/uploads/")
	hub := websocket.NewHub(chatRepo, notificationsRepo, authRepo)
	notificationService := notifications.NewService(notificationsRepo, hub)
	auditService := audit.NewService(auditRepo)

	// UseCases
	postsUseCase := posts.NewUseCase(postsRepo, categoriesRepo, notificationService, auditService, imgStorage)
	commentsUseCase := comments.NewUseCase(commentsRepo, postsRepo, notificationService, auditService)
	authUseCase := auth.NewUseCase(authRepo, sessionMgr, auditService)
	adminUseCase := admin.NewUseCase(adminRepo, postsRepo, commentsRepo, auditService)
	moderatorUseCase := moderator.NewUseCase(moderatorRepo, auditService)

	return &Container{
		Sessions:            sessionMgr,
		AuthRepo:            authRepo,
		PostsRepo:           postsRepo,
		CategoriesRepo:      categoriesRepo,
		CommentsRepo:        commentsRepo,
		AdminRepo:           adminRepo,
		ModeratorRepo:       moderatorRepo,
		NotificationsRepo:   notificationsRepo,
		StaticDir:           appCfg.StaticDir,
		ForceHTTPS:          appCfg.ForceHTTPS,
		AuthCfg:             authCfg,
		Hub:                 hub,
		ChatRepo:            chatRepo,
		NotificationService: notificationService,
		AuditService:        auditService,
		PostsUseCase:        postsUseCase,
		CommentsUseCase:     commentsUseCase,
		AuthUseCase:         authUseCase,
		AdminUseCase:        adminUseCase,
		ModeratorUseCase:    moderatorUseCase,
	}, nil
}

//--------------------------------------------------------------------------------------|

// Close releases all application resources, including the database connection.
func (c *Config) Close() {
	if err := c.DB.Close(); err != nil {
		log.Printf("Error closing database: %v", err)
	}
}
