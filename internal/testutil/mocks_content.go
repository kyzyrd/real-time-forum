// Package testutil provides helper functions and data for testing the forum application,
// including database setup, mocks, and common constants.
package testutil

import (
	"context"
	"forum/internal/models"
)

//--------------------------------------------------------------------------------------|

// MockPostsRepo provides a mock implementation of the posts repository for testing.
type MockPostsRepo struct {
	GetPostsFunc        func(ctx context.Context, userID int, role string, catIDs []int, filter string, limit, offset int) ([]models.Post, error)
	GetPostFunc         func(ctx context.Context, postID, userID int, role string) (*models.Post, error)
	GetPostCommentsFunc func(ctx context.Context, postID, userID int, role string) ([]models.Comment, error)
	CreatePostFunc      func(ctx context.Context, userID int, isPrivileged bool, title, body string, catIDs []int, img string) (*models.Post, error)
	UpdatePostFunc      func(ctx context.Context, id int, title, body string, catIDs []int) error
	DeletePostFunc      func(ctx context.Context, id int) error
	VoteFunc            func(ctx context.Context, userID, targetID int, targetType string, val int) error
	GetParentPostIDFunc func(ctx context.Context, targetID int, targetType string) (int, error)
	GetTargetAuthorFunc func(ctx context.Context, targetID int, targetType string) (int, error)
	GetPendingPostsFunc func(ctx context.Context) ([]models.Post, error)
	ApprovePostFunc     func(ctx context.Context, postID int) error
	RejectPostFunc      func(ctx context.Context, postID int) error
}

// GetPosts mocks the retrieval of posts.
func (m *MockPostsRepo) GetPosts(ctx context.Context, userID int, role string, catIDs []int, filter string, limit, offset int) ([]models.Post, error) {
	if m.GetPostsFunc != nil {
		return m.GetPostsFunc(ctx, userID, role, catIDs, filter, limit, offset)
	}
	return nil, nil
}

// GetPost mocks the retrieval of a single post.
func (m *MockPostsRepo) GetPost(ctx context.Context, postID, userID int, role string) (*models.Post, error) {
	if m.GetPostFunc != nil {
		return m.GetPostFunc(ctx, postID, userID, role)
	}
	return &models.Post{ID: postID, UserID: userID, Approved: true}, nil
}

// GetPostComments mocks the retrieval of comments for a post.
func (m *MockPostsRepo) GetPostComments(ctx context.Context, postID, userID int, role string) ([]models.Comment, error) {
	if m.GetPostCommentsFunc != nil {
		return m.GetPostCommentsFunc(ctx, postID, userID, role)
	}
	return nil, nil
}

// CreatePost mocks the creation of a new post.
func (m *MockPostsRepo) CreatePost(ctx context.Context, userID int, isPrivileged bool, title, body string, catIDs []int, img string) (*models.Post, error) {
	if m.CreatePostFunc != nil {
		return m.CreatePostFunc(ctx, userID, isPrivileged, title, body, catIDs, img)
	}
	return &models.Post{ID: 1, Title: title}, nil
}

// UpdatePost mocks the update of an existing post.
func (m *MockPostsRepo) UpdatePost(ctx context.Context, id int, title, body string, catIDs []int) error {
	if m.UpdatePostFunc != nil {
		return m.UpdatePostFunc(ctx, id, title, body, catIDs)
	}
	return nil
}

// DeletePost mocks the deletion of a post.
func (m *MockPostsRepo) DeletePost(ctx context.Context, id int) error {
	if m.DeletePostFunc != nil {
		return m.DeletePostFunc(ctx, id)
	}
	return nil
}

// Vote mocks the voting mechanism for a post.
func (m *MockPostsRepo) Vote(ctx context.Context, userID, targetID int, targetType string, val int) error {
	if m.VoteFunc != nil {
		return m.VoteFunc(ctx, userID, targetID, targetType, val)
	}
	return nil
}

// GetParentPostID mocks the retrieval of the parent post ID.
func (m *MockPostsRepo) GetParentPostID(ctx context.Context, targetID int, targetType string) (int, error) {
	if m.GetParentPostIDFunc != nil {
		return m.GetParentPostIDFunc(ctx, targetID, targetType)
	}
	return 1, nil
}

// GetTargetAuthor mocks the retrieval of the author ID for a target.
func (m *MockPostsRepo) GetTargetAuthor(ctx context.Context, targetID int, targetType string) (int, error) {
	if m.GetTargetAuthorFunc != nil {
		return m.GetTargetAuthorFunc(ctx, targetID, targetType)
	}
	return 1, nil
}

// GetPendingPosts mocks the retrieval of posts awaiting approval.
func (m *MockPostsRepo) GetPendingPosts(ctx context.Context) ([]models.Post, error) {
	if m.GetPendingPostsFunc != nil {
		return m.GetPendingPostsFunc(ctx)
	}
	return nil, nil
}

// ApprovePost mocks the approval of a post.
func (m *MockPostsRepo) ApprovePost(ctx context.Context, postID int) error {
	if m.ApprovePostFunc != nil {
		return m.ApprovePostFunc(ctx, postID)
	}
	return nil
}

// RejectPost mocks the rejection of a post.
func (m *MockPostsRepo) RejectPost(ctx context.Context, postID int) error {
	if m.RejectPostFunc != nil {
		return m.RejectPostFunc(ctx, postID)
	}
	return nil
}

//--------------------------------------------------------------------------------------|

// MockCommentsRepo provides a mock implementation of the comments repository for testing.
type MockCommentsRepo struct {
	CreateCommentFunc      func(ctx context.Context, userID, postID int, isPrivileged bool, body string, parentID *int) error
	DeleteCommentFunc      func(ctx context.Context, commentID int) (int, error)
	GetCommentFunc         func(ctx context.Context, commentID int) (*models.Comment, error)
	GetPendingCommentsFunc func(ctx context.Context) ([]models.Comment, error)
	ApproveCommentFunc     func(ctx context.Context, commentID int) error
	RejectCommentFunc      func(ctx context.Context, commentID int) error
}

// CreateComment mocks the creation of a comment.
func (m *MockCommentsRepo) CreateComment(ctx context.Context, userID, postID int, isPrivileged bool, body string, parentID *int) error {
	if m.CreateCommentFunc != nil {
		return m.CreateCommentFunc(ctx, userID, postID, isPrivileged, body, parentID)
	}
	return nil
}

// DeleteComment mocks the deletion of a comment.
func (m *MockCommentsRepo) DeleteComment(ctx context.Context, commentID int) (int, error) {
	if m.DeleteCommentFunc != nil {
		return m.DeleteCommentFunc(ctx, commentID)
	}
	return 1, nil
}

// GetComment mocks the retrieval of a comment.
func (m *MockCommentsRepo) GetComment(ctx context.Context, commentID int) (*models.Comment, error) {
	if m.GetCommentFunc != nil {
		return m.GetCommentFunc(ctx, commentID)
	}
	return &models.Comment{ID: commentID, PostID: 1}, nil
}

// GetPendingComments mocks the retrieval of comments awaiting approval.
func (m *MockCommentsRepo) GetPendingComments(ctx context.Context) ([]models.Comment, error) {
	if m.GetPendingCommentsFunc != nil {
		return m.GetPendingCommentsFunc(ctx)
	}
	return nil, nil
}

// ApproveComment mocks the approval of a comment.
func (m *MockCommentsRepo) ApproveComment(ctx context.Context, commentID int) error {
	if m.ApproveCommentFunc != nil {
		return m.ApproveCommentFunc(ctx, commentID)
	}
	return nil
}

// RejectComment mocks the rejection of a comment.
func (m *MockCommentsRepo) RejectComment(ctx context.Context, commentID int) error {
	if m.RejectCommentFunc != nil {
		return m.RejectCommentFunc(ctx, commentID)
	}
	return nil
}

//--------------------------------------------------------------------------------------|

// MockCategoriesRepo provides a mock implementation of the categories repository for testing.
type MockCategoriesRepo struct {
	GetCategoriesFunc  func(ctx context.Context) ([]models.Category, error)
	CreateCategoryFunc func(ctx context.Context, name string) (*models.Category, error)
}

// GetCategories mocks the retrieval of all categories.
func (m *MockCategoriesRepo) GetCategories(ctx context.Context) ([]models.Category, error) {
	if m.GetCategoriesFunc != nil {
		return m.GetCategoriesFunc(ctx)
	}
	return []models.Category{{ID: 1, Name: "General"}}, nil
}

// CreateCategory mocks the creation of a new category.
func (m *MockCategoriesRepo) CreateCategory(ctx context.Context, name string) (*models.Category, error) {
	if m.CreateCategoryFunc != nil {
		return m.CreateCategoryFunc(ctx, name)
	}
	return &models.Category{ID: 1, Name: name}, nil
}

//--------------------------------------------------------------------------------------|

// MockChatRepo provides a mock implementation of the chat repository for testing.
type MockChatRepo struct {
	SaveMessageFunc func(ctx context.Context, senderID, receiverID int, body string, imageURL *string) (*models.Message, error)
	GetMessagesFunc func(ctx context.Context, user1ID, user2ID, limit, offset int) ([]models.Message, error)
}

// SaveMessage mocks the saving of a chat message.
func (m *MockChatRepo) SaveMessage(ctx context.Context, senderID, receiverID int, body string, imageURL *string) (*models.Message, error) {
	if m.SaveMessageFunc != nil {
		return m.SaveMessageFunc(ctx, senderID, receiverID, body, imageURL)
	}
	return &models.Message{ID: 1, SenderID: senderID, ReceiverID: receiverID, Body: body, ImageURL: imageURL, Username: "test"}, nil
}

// GetMessages mocks the retrieval of chat messages.
func (m *MockChatRepo) GetMessages(ctx context.Context, user1ID, user2ID, limit, offset int) ([]models.Message, error) {
	if m.GetMessagesFunc != nil {
		return m.GetMessagesFunc(ctx, user1ID, user2ID, limit, offset)
	}
	return nil, nil
}
