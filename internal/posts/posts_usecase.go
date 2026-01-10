package posts

import (
	"context"
	"errors"
	"fmt"
	"forum/internal/audit"
	"forum/internal/auth"
	"forum/internal/categories"
	"forum/internal/infrastructure/storage"
	"forum/internal/models"
	"forum/internal/notifications"
	"io"
	"net/http"
	"path/filepath"

	"github.com/google/uuid"
)

//--------------------------------------------------------------------------------------|

// UseCase defines the business logic for the posts module.
type UseCase interface {
	// GetPosts retrieves a list of posts with filtering options and category information.
	GetPosts(ctx context.Context, userID int, role string, categoryIDs []int, filter string, limit, offset int) ([]models.Post, []models.Category, map[int]bool, error)
	// GetPost retrieves a single post and its organized comments.
	GetPost(ctx context.Context, postID, userID int, role string) (*models.Post, []models.Comment, error)
	// CreatePost handles the creation of a new post, including image upload and audit logging.
	CreatePost(ctx context.Context, userID int, role string, title, body string, categoryIDs []int, imageURL string, r *http.Request) (*models.Post, error)
	// UpdatePost ensures user ownership and updates post content.
	UpdatePost(ctx context.Context, postID, userID int, title, body string, categoryIDs []int) error
	// DeletePost ensures proper permissions and removes a post.
	DeletePost(ctx context.Context, postID, userID int, role string, username string, r *http.Request) error
	// Vote casts a vote on a post or comment and triggers notifications.
	Vote(ctx context.Context, userID int, username string, targetID int, targetType string, value int, r *http.Request) error
	// UploadImage handles image file storage and returns the image URL.
	UploadImage(ctx context.Context, userID int, filename string, content io.Reader) (string, error)
}

//--------------------------------------------------------------------------------------|

type service struct {
	repo                Repository
	categoriesRepo      categories.Repository
	notificationService *notifications.Service
	audit               *audit.Service
	storage             storage.Storage
}

// NewUseCase creates a new instance of the posts business logic handler.
func NewUseCase(repo Repository, catRepo categories.Repository, notif *notifications.Service, audit *audit.Service, storage storage.Storage) UseCase {
	return &service{
		repo:                repo,
		categoriesRepo:      catRepo,
		notificationService: notif,
		audit:               audit,
		storage:             storage,
	}
}

//--------------------------------------------------------------------------------------|

// GetPosts retrieves posts matching constraints and also returns available categories for UI rendering.
func (s *service) GetPosts(ctx context.Context, userID int, role string, categoryIDs []int, filter string, limit, offset int) ([]models.Post, []models.Category, map[int]bool, error) {
	posts, err := s.repo.GetPosts(ctx, userID, role, categoryIDs, filter, limit, offset)
	if err != nil {
		return nil, nil, nil, err
	}

	categoriesList, err := s.categoriesRepo.GetCategories(ctx)
	if err != nil {
		return nil, nil, nil, err
	}

	selectedCatsMap := make(map[int]bool)
	for _, id := range categoryIDs {
		selectedCatsMap[id] = true
	}

	return posts, categoriesList, selectedCatsMap, nil
}

//--------------------------------------------------------------------------------------|

// GetPost fetches a specific post and its comments hierarchy.
func (s *service) GetPost(ctx context.Context, postID, userID int, role string) (*models.Post, []models.Comment, error) {
	post, err := s.repo.GetPost(ctx, postID, userID, role)
	if err != nil {
		return nil, nil, err
	}

	commentsList, err := s.repo.GetPostComments(ctx, postID, userID, role)
	if err != nil {
		return nil, nil, err
	}

	organizedComments := models.OrganizeComments(commentsList, models.MaxCommentDepth)
	return post, organizedComments, nil
}

//--------------------------------------------------------------------------------------|

// CreatePost validates, saves, and logs the creation of a new post.
func (s *service) CreatePost(ctx context.Context, userID int, role string, title, body string, categoryIDs []int, imageURL string, r *http.Request) (*models.Post, error) {
	isPrivileged := role == models.RoleModerator || role == models.RoleAdmin
	post, err := s.repo.CreatePost(ctx, userID, isPrivileged, title, body, categoryIDs, imageURL)
	if err != nil {
		return nil, err
	}

	s.audit.Log(ctx, r, userID, "create_post", "post", post.ID, "Post created: "+post.Title)
	return post, nil
}

//--------------------------------------------------------------------------------------|

// UpdatePost modifies an existing post if the invoking user is the owner.
func (s *service) UpdatePost(ctx context.Context, postID, userID int, title, body string, categoryIDs []int) error {
	post, err := s.repo.GetPost(ctx, postID, userID, "")
	if err != nil {
		return err
	}

	if post.UserID != userID {
		return errors.New("forbidden: you do not own this post")
	}

	return s.repo.UpdatePost(ctx, post.ID, title, body, categoryIDs)
}

//--------------------------------------------------------------------------------------|

// DeletePost removes a post if the user has appropriate permissions (owner or moderator/admin).
func (s *service) DeletePost(ctx context.Context, postID, userID int, role string, username string, r *http.Request) error {
	post, err := s.repo.GetPost(ctx, postID, 0, "")
	if err != nil {
		return err
	}

	identity := &models.UserIdentity{ID: userID, Role: role, Username: username}
	if !auth.CanManageContent(identity, post.UserID) {
		return errors.New("forbidden")
	}

	if err := s.repo.DeletePost(ctx, postID); err != nil {
		return err
	}

	s.audit.Log(ctx, r, userID, "delete_post", "post", postID, "Post deleted: "+post.Title)
	return nil
}

//--------------------------------------------------------------------------------------|

// Vote handles adding or removing likes/dislikes and sending notifications to content authors.
func (s *service) Vote(ctx context.Context, userID int, username string, targetID int, targetType string, value int, r *http.Request) error {
	if err := s.repo.Vote(ctx, userID, targetID, targetType, value); err != nil {
		return err
	}

	if value != 0 {
		authorID, err := s.repo.GetTargetAuthor(ctx, targetID, targetType)
		if err == nil && authorID > 0 {
			notifType := models.NotificationTypeLike
			if value == -1 {
				notifType = models.NotificationTypeDislike
			}
			s.notificationService.Notify(ctx, authorID, userID, username, targetType, targetID, notifType)
		}
	}

	return nil
}

//--------------------------------------------------------------------------------------|

// UploadImage saves an image file to the configured storage backend.
func (s *service) UploadImage(ctx context.Context, userID int, filename string, content io.Reader) (string, error) {
	if s.storage == nil {
		return "", errors.New("storage not configured")
	}

	// Dynamic filename to prevent collisions
	newFilename := fmt.Sprintf("%d_%s%s", userID, uuid.New().String(), filepath.Ext(filename))
	return s.storage.Save(ctx, newFilename, content)
}
