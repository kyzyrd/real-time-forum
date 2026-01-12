package posts

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"forum/internal/models"
	"forum/internal/utils"
	"strconv"
	"strings"
	"time"
)

//--------------------------------------------------------------------------------------|

// Repository defines the interface for managing posts, comments, and votes in the database.
type Repository interface {
	// GetPosts retrieves a list of posts based on filters like category, user role, and pagination.
	GetPosts(ctx context.Context, userID int, role string, categoryIDs []int, filter string, limit, offset int) ([]models.Post, error)
	// GetPost retrieves a single post by ID.
	GetPost(ctx context.Context, postID, userID int, role string) (*models.Post, error)
	// GetPostComments retrieves all comments associated with a specific post.
	GetPostComments(ctx context.Context, postID, userID int, role string) ([]models.Comment, error)
	// CreatePost inserts a new post into the database.
	CreatePost(ctx context.Context, userID int, isPrivileged bool, title, body string, categoryIDs []int, imageURL string) (*models.Post, error)
	// UpdatePost modifies an existing post.
	UpdatePost(ctx context.Context, postID int, title, body string, categoryIDs []int) error
	// DeletePost removes a post from the database.
	DeletePost(ctx context.Context, id int) error
	// Vote registers a like or dislike for a post or comment.
	Vote(ctx context.Context, userID, targetID int, targetType string, value int) error
	// GetParentPostID retrieves the ID of the post to which a comment belongs.
	GetParentPostID(ctx context.Context, targetID int, targetType string) (int, error)
	// GetTargetAuthor retrieves the user ID of the author of a specific post or comment.
	GetTargetAuthor(ctx context.Context, targetID int, targetType string) (int, error)
	// GetPendingPosts retrieves all posts that are awaiting moderation.
	GetPendingPosts(ctx context.Context) ([]models.Post, error)
	// ApprovePost changes the status of a post to approved.
	ApprovePost(ctx context.Context, postID int) error
	// RejectPost changes the status of a post to rejected.
	RejectPost(ctx context.Context, postID int) error
}

//--------------------------------------------------------------------------------------|

type sqlRepository struct {
	db *sql.DB
}

// NewRepository creates a new instance of the SQL-based posts repository.
func NewRepository(db *sql.DB) Repository {
	return &sqlRepository{db: db}
}

//--------------------------------------------------------------------------------------|

const postSelectFields = `p.id, p.user_id, u.username, p.title, p.body, p.image_url, p.created_at,
		COALESCE(SUM(CASE WHEN l.target_id = p.id AND l.target_type = 'post' AND l.value = 1 THEN 1 ELSE 0 END), 0) AS likes,
		COALESCE(SUM(CASE WHEN l.target_id = p.id AND l.target_type = 'post' AND l.value = -1 THEN 1 ELSE 0 END), 0) AS dislikes,
		COALESCE(SUM(CASE WHEN l.target_id = p.id AND l.target_type = 'post' AND l.user_id = ? THEN l.value ELSE 0 END), 0) AS user_like,
		p.approval_status, p.approved`

const commentSelectFields = `c.id, c.user_id, c.post_id, u.username, c.body, c.created_at, c.parent_id, c.depth,
					COALESCE(SUM(CASE WHEN l.value = 1 THEN 1 ELSE 0 END), 0) AS likes,
					COALESCE(SUM(CASE WHEN l.value = -1 THEN 1 ELSE 0 END), 0) AS dislikes,
					COALESCE(SUM(CASE WHEN l.user_id = ? THEN l.value ELSE 0 END), 0) AS user_like,
					c.approval_status, c.approved`

//--------------------------------------------------------------------------------------|
// GetPosts retrieves a slice of posts based on the provided filters.
//--------------------------------------------------------------------------------------|

func (r *sqlRepository) GetPosts(ctx context.Context, userID int, role string, categoryIDs []int, filter string, limit, offset int) ([]models.Post, error) {
	whereClause, whereArgs := r.buildWhereClause(userID, categoryIDs, filter)
	query := r.buildPostsQuery(userID, whereClause, role)
	args := r.buildQueryArgs(userID, whereArgs, role, limit, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query posts failed: %w", err)
	}
	defer rows.Close()

	posts, err := r.scanPosts(rows)
	if err != nil {
		return nil, err
	}

	if err := r.fetchCategoriesForPosts(ctx, posts); err != nil {
		return nil, err
	}

	return posts, nil
}

//--------------------------------------------------------------------------------------|

// buildWhereClause dynamically constructs the JOIN and WHERE parts of the SQL query based on filters.
// It supports filtering by multiple categories and specific user-related filters (created, liked).
func (r *sqlRepository) buildWhereClause(userID int, categoryIDs []int, filter string) (string, []any) {
	var clause string
	var args []any

	// Filter by categories using an INNER JOIN with post_categories
	if len(categoryIDs) > 0 {
		placeholders := make([]string, len(categoryIDs))
		for i, id := range categoryIDs {
			placeholders[i] = "?"
			args = append(args, id)
		}
		clause += fmt.Sprintf(` JOIN post_categories pc ON pc.post_id = p.id AND pc.category_id IN (%s)`, strings.Join(placeholders, ","))
	}

	// Filter by ownership or liked status if requested and user is authenticated
	if filter == "created" && userID > 0 {
		clause += ` WHERE p.user_id = ?`
		args = append(args, userID)
	} else if filter == "liked" && userID > 0 {
		clause += fmt.Sprintf(` JOIN likes l2 ON l2.target_id = p.id AND l2.target_type = '%s' AND l2.user_id = ? AND l2.value = 1`, models.TargetPost)
		args = append(args, userID)
	}

	return clause, args
}

//--------------------------------------------------------------------------------------|

func (r *sqlRepository) buildQueryArgs(userID int, whereArgs []any, role string, limit, offset int) []any {
	args := []any{userID}
	args = append(args, whereArgs...)
	if role == models.RoleUser || userID == 0 {
		args = append(args, userID)
	}
	args = append(args, limit, offset)
	return args
}

//--------------------------------------------------------------------------------------|

func (r *sqlRepository) scanPosts(rows *sql.Rows) ([]models.Post, error) {
	posts := []models.Post{}
	for rows.Next() {
		p, err := r.scanPost(rows)
		if err != nil {
			return nil, err
		}
		posts = append(posts, *p)
	}
	return posts, nil
}

//--------------------------------------------------------------------------------------|

func (r *sqlRepository) scanPost(scanner interface {
	Scan(dest ...any) error
}) (*models.Post, error) {
	var p models.Post
	p.Categories = []models.Category{}
	var imageURL sql.NullString
	var userLike sql.NullInt64

	err := scanner.Scan(
		&p.ID, &p.UserID, &p.Username, &p.Title, &p.Body, &imageURL, &p.CreatedAt, &p.Likes, &p.Dislikes, &userLike, &p.ApprovalStatus, &p.Approved)
	if err != nil {
		return nil, err
	}

	if imageURL.Valid {
		p.ImageURL = &imageURL.String
	}
	if userLike.Valid {
		val := int(userLike.Int64)
		p.UserLike = &val
	}

	return &p, nil
}

//--------------------------------------------------------------------------------------|

// GetPost retrieves a single post by ID along with its like status and categories.
func (r *sqlRepository) GetPost(ctx context.Context, postID, userID int, role string) (*models.Post, error) {
	query := fmt.Sprintf(`
		SELECT %s
		FROM posts p
		JOIN users u ON p.user_id = u.id
		LEFT JOIN likes l ON l.target_id = p.id AND l.target_type = '%s'
		WHERE p.id = ?
		GROUP BY p.id`, postSelectFields, models.TargetPost)

	if role == models.RoleUser || userID == 0 {
		query = fmt.Sprintf("SELECT * FROM (%s) WHERE approved = 1 OR user_id = ?", query)
		row := r.db.QueryRowContext(ctx, query, userID, postID, userID)
		p, err := r.scanPost(row)
		if err != nil {
			return nil, err
		}
		p.Categories, _ = r.getPostCategories(ctx, p.ID)
		return p, nil
	}

	row := r.db.QueryRowContext(ctx, query, userID, postID)
	p, err := r.scanPost(row)
	if err != nil {
		return nil, err
	}
	p.Categories, _ = r.getPostCategories(ctx, p.ID)
	return p, nil
}

//--------------------------------------------------------------------------------------|

// GetPostComments retrieves all comments for a specific post, including vote counts.
func (r *sqlRepository) GetPostComments(ctx context.Context, postID, userID int, role string) ([]models.Comment, error) {
	query := fmt.Sprintf(`SELECT %s
			 FROM comments c
			 JOIN users u ON c.user_id = u.id
			 LEFT JOIN likes l ON l.target_id = c.id AND l.target_type = '%s'
			 WHERE c.post_id = ?
			 GROUP BY c.id`, commentSelectFields, models.TargetComment)

	if role == models.RoleUser || userID == 0 {
		query = fmt.Sprintf("SELECT * FROM (%s) WHERE approved = 1 OR user_id = ? ORDER BY created_at ASC", query)
		rows, err := r.db.QueryContext(ctx, query, userID, postID, userID)
		if err != nil {
			return nil, fmt.Errorf("query posts comments failed: %w", err)
		}
		defer rows.Close()
		return r.scanComments(rows, userID)
	}

	query += ` ORDER BY c.created_at ASC`
	rows, err := r.db.QueryContext(ctx, query, userID, postID)
	if err != nil {
		return nil, fmt.Errorf("query posts comments failed: %w", err)
	}
	defer rows.Close()
	return r.scanComments(rows, userID)
}

//--------------------------------------------------------------------------------------|

func (r *sqlRepository) scanComments(rows *sql.Rows, userID int) ([]models.Comment, error) {
	comments := []models.Comment{}
	for rows.Next() {
		c, err := r.scanComment(rows)
		if err != nil {
			return nil, err
		}
		c.ViewerID = userID
		comments = append(comments, *c)
	}
	return comments, nil
}

func (r *sqlRepository) scanComment(scanner interface {
	Scan(dest ...any) error
}) (*models.Comment, error) {
	var c models.Comment
	var parentID, userLike sql.NullInt64
	err := scanner.Scan(
		&c.ID, &c.UserID, &c.PostID, &c.Username, &c.Body, &c.CreatedAt, &parentID, &c.Depth,
		&c.Likes, &c.Dislikes, &userLike, &c.ApprovalStatus, &c.Approved)
	if err != nil {
		return nil, err
	}

	if parentID.Valid {
		pID := int(parentID.Int64)
		c.ParentID = &pID
	}
	if userLike.Valid {
		uL := int(userLike.Int64)
		c.UserLike = &uL
	}

	return &c, nil
}

//--------------------------------------------------------------------------------------|

// CreatePost creates a new post and links it to the specified categories within a transaction.
func (r *sqlRepository) CreatePost(ctx context.Context, userID int, isPrivileged bool, title, body string, categoryIDs []int, imageURL string) (*models.Post, error) {
	var post *models.Post
	err := utils.WithTx(ctx, r.db, func(tx *sql.Tx) error {
		var err error
		post, err = r.insertPost(ctx, tx, userID, isPrivileged, title, body, imageURL)
		if err != nil {
			return err
		}

		if err := r.attachCategories(ctx, tx, post.ID, categoryIDs); err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}
	return post, nil
}

//--------------------------------------------------------------------------------------|

// insertPost handles the insertion of the post record into the database.
func (r *sqlRepository) insertPost(ctx context.Context, tx *sql.Tx, userID int, isPrivileged bool, title, body, imageURL string) (*models.Post, error) {
	approvalStatus := models.StatusPending
	approved := 0
	if isPrivileged {
		approvalStatus = models.StatusApproved
		approved = 1
	}

	sqlImageURL := sql.NullString{String: imageURL, Valid: imageURL != ""}
	result, err := tx.ExecContext(ctx, `INSERT INTO posts (user_id, title, body, image_url, created_at, approval_status, approved) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		userID, title, body, sqlImageURL, time.Now(), approvalStatus, approved)
	if err != nil {
		return nil, fmt.Errorf("failed to insert post: %w", err)
	}

	id, _ := result.LastInsertId()
	postID := int(id)

	var pImageURL *string
	if imageURL != "" {
		pImageURL = &imageURL
	}

	return &models.Post{
		ID:             postID,
		UserID:         userID,
		Title:          title,
		Body:           body,
		ImageURL:       pImageURL,
		ApprovalStatus: approvalStatus,
		Approved:       approved == 1,
	}, nil
}

//--------------------------------------------------------------------------------------|

// attachCategories links a post to a set of category IDs.
func (r *sqlRepository) attachCategories(ctx context.Context, tx *sql.Tx, postID int, categoryIDs []int) error {
	for _, catID := range categoryIDs {
		_, err := tx.ExecContext(ctx, `INSERT INTO post_categories (post_id, category_id) VALUES (?, ?)`, postID, catID)
		if err != nil {
			return fmt.Errorf("failed to link category %d: %w", catID, err)
		}
	}
	return nil
}

//--------------------------------------------------------------------------------------|

// UpdatePost updates an existing post's title, body, and categories within a transaction.
func (r *sqlRepository) UpdatePost(ctx context.Context, postID int, title, body string, categoryIDs []int) error {
	return utils.WithTx(ctx, r.db, func(tx *sql.Tx) error {
		if err := r.updatePostRecord(ctx, tx, postID, title, body); err != nil {
			return err
		}

		if err := r.clearPostCategories(ctx, tx, postID); err != nil {
			return err
		}

		return r.attachCategories(ctx, tx, postID, categoryIDs)
	})
}

//--------------------------------------------------------------------------------------|

// updatePostRecord updates the core fields of a post and resets its approval status.
func (r *sqlRepository) updatePostRecord(ctx context.Context, tx *sql.Tx, postID int, title, body string) error {
	_, err := tx.ExecContext(ctx, `UPDATE posts SET title = ?, body = ?, approval_status = ?, approved = 0 WHERE id = ?`,
		title, body, models.StatusPending, postID)
	if err != nil {
		return fmt.Errorf("failed to update post record: %w", err)
	}
	return nil
}

//--------------------------------------------------------------------------------------|

// clearPostCategories removes all category links for a given post.
func (r *sqlRepository) clearPostCategories(ctx context.Context, tx *sql.Tx, postID int) error {
	_, err := tx.ExecContext(ctx, `DELETE FROM post_categories WHERE post_id = ?`, postID)
	if err != nil {
		return fmt.Errorf("failed to clear post categories: %w", err)
	}
	return nil
}

//--------------------------------------------------------------------------------------|

// DeletePost removes a post identified by its ID from the database.
func (r *sqlRepository) DeletePost(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM posts WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete post failed: %w", err)
	}
	return nil
}

//--------------------------------------------------------------------------------------|

func (r *sqlRepository) Vote(ctx context.Context, userID, targetID int, targetType string, value int) error {
	var authorID int
	var query string
	switch targetType {
	case models.TargetPost:
		query = `SELECT user_id FROM posts WHERE id = ?`
	case models.TargetComment:
		query = `SELECT user_id FROM comments WHERE id = ?`
	default:
		return errors.New("invalid target type")
	}

	err := r.db.QueryRowContext(ctx, query, targetID).Scan(&authorID)
	if err != nil {
		return err
	}

	if value == 0 {
		_, err = r.db.ExecContext(ctx,
			`DELETE FROM likes 
             WHERE user_id = ? AND target_id = ? AND target_type = ?`,
			userID, targetID, targetType)
	} else {
		_, err = r.db.ExecContext(ctx,
			`INSERT INTO likes (user_id, target_id, target_type, value)
             VALUES (?, ?, ?, ?)
             ON CONFLICT(user_id, target_id, target_type)
             DO UPDATE SET value = ?`,
			userID, targetID, targetType, value, value)
	}
	return err
}

//--------------------------------------------------------------------------------------|

// GetParentPostID finds the post ID associated with a comment or returns the post ID itself.
func (r *sqlRepository) GetParentPostID(ctx context.Context, targetID int, targetType string) (int, error) {
	if targetType == models.TargetPost {
		return targetID, nil
	}
	var postID int
	err := r.db.QueryRowContext(ctx, `SELECT post_id FROM comments WHERE id = ?`, targetID).Scan(&postID)
	return postID, err
}

//--------------------------------------------------------------------------------------|

// GetTargetAuthor retrieves the ID of the user who created the specified post or comment.
func (r *sqlRepository) GetTargetAuthor(ctx context.Context, targetID int, targetType string) (int, error) {
	var authorID int
	var query string
	switch targetType {
	case models.TargetPost:
		query = `SELECT user_id FROM posts WHERE id = ?`
	case models.TargetComment:
		query = `SELECT user_id FROM comments WHERE id = ?`
	default:
		return 0, errors.New("invalid target type")
	}

	err := r.db.QueryRowContext(ctx, query, targetID).Scan(&authorID)
	return authorID, err
}

//--------------------------------------------------------------------------------------|

// GetPendingPosts returns a list of posts waiting for moderator approval.
func (r *sqlRepository) GetPendingPosts(ctx context.Context) ([]models.Post, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT p.id, p.user_id, u.username, p.title, p.body, p.image_url, p.created_at,
			0 AS likes, 0 AS dislikes, 0 AS user_like,
			p.approval_status, p.approved
		FROM posts p
		JOIN users u ON p.user_id = u.id
		WHERE p.approval_status = ?
		ORDER BY p.created_at ASC`, models.StatusPending)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return r.scanPosts(rows)
}

//--------------------------------------------------------------------------------------|

// ApprovePost marks a post as approved.
func (r *sqlRepository) ApprovePost(ctx context.Context, postID int) error {
	_, err := r.db.ExecContext(ctx, `UPDATE posts SET approval_status = ?, approved = 1 WHERE id = ?`, models.StatusApproved, postID)
	return err
}

// RejectPost marks a post as rejected.
func (r *sqlRepository) RejectPost(ctx context.Context, postID int) error {
	_, err := r.db.ExecContext(ctx, `UPDATE posts SET approval_status = ?, approved = 0 WHERE id = ?`, models.StatusRejected, postID)
	return err
}

//--------------------------------------------------------------------------------------|

func (r *sqlRepository) getPostCategories(ctx context.Context, postID int) ([]models.Category, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT c.id, c.name FROM categories c JOIN post_categories pc ON pc.category_id = c.id WHERE pc.post_id = ?`, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := []models.Category{}
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.ID, &c.Name); err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	return categories, nil
}

//--------------------------------------------------------------------------------------|

func (r *sqlRepository) fetchCategoriesForPosts(ctx context.Context, posts []models.Post) error {
	if len(posts) == 0 {
		return nil
	}

	ids := make([]string, len(posts))
	postMap := make(map[int]*models.Post, len(posts))
	for i := range posts {
		ids[i] = strconv.Itoa(posts[i].ID)
		postMap[posts[i].ID] = &posts[i]
	}

	query := fmt.Sprintf(`
        SELECT pc.post_id, c.id, c.name
        FROM post_categories pc
        JOIN categories c ON pc.category_id = c.id
        WHERE pc.post_id IN (%s)
        ORDER BY pc.post_id, c.name ASC
    `, strings.Join(ids, ","))

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var postID int
		var category models.Category
		if err := rows.Scan(&postID, &category.ID, &category.Name); err != nil {
			return err
		}

		if post, ok := postMap[postID]; ok {
			post.Categories = append(post.Categories, category)
		}
	}
	return nil
}

//--------------------------------------------------------------------------------------|

func (r *sqlRepository) buildPostsQuery(userID int, whereClause, role string) string {
	baseSelect := fmt.Sprintf(`
		SELECT %s
		FROM posts p
		JOIN users u ON p.user_id = u.id
		LEFT JOIN likes l ON l.target_id = p.id AND l.target_type = '%s'
	`, postSelectFields, models.TargetPost)

	query := baseSelect + whereClause + ` GROUP BY p.id`

	if role == models.RoleUser || userID == 0 {
		query = fmt.Sprintf(`
			SELECT * FROM (
				%s
			) WHERE approved = 1 OR user_id = ?`, query)
	} else {
		// Wrap to avoid ambiguity in ORDER BY (both posts and users have created_at)
		query = fmt.Sprintf(`SELECT * FROM (%s)`, query)
	}

	return query + r.getPostsOrderAndLimit(role, userID)
}

//--------------------------------------------------------------------------------------|

func (r *sqlRepository) getPostsOrderAndLimit(role string, userID int) string {
	return ` ORDER BY created_at DESC LIMIT ? OFFSET ?`
}
