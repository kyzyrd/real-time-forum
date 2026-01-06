package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"forum/internal/models"
	"forum/internal/validator"

	"golang.org/x/crypto/bcrypt"
)

//--------------------------------------------------------------------------------------|

// Hasher defines the interface for password hashing and comparison.
type Hasher interface {
	Hash(password string) (string, error)
	Compare(hash, password string) error
}

type bcryptHasher struct{}

func (bh *bcryptHasher) Hash(password string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(h), err
}

func (bh *bcryptHasher) Compare(hash, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}

func NewHasher() Hasher {
	return &bcryptHasher{}
}

//--------------------------------------------------------------------------------------|

const (
	userFields = "id, username, email, password_hash, COALESCE(age, 0), COALESCE(gender, ''), COALESCE(first_name, ''), COALESCE(last_name, ''), google_id, github_id, created_at, role"
)

//--------------------------------------------------------------------------------------|

type Repository interface {
	Register(ctx context.Context, email, username, password string, age int, gender, firstName, lastName string) (*models.User, error)
	Login(ctx context.Context, email, password string) (*models.User, error)
	GetByOAuthID(ctx context.Context, provider, oauthID string) (*models.User, error)
	GetByEmail(ctx context.Context, email string) (*models.User, error)
	GetByID(ctx context.Context, id int) (*models.User, error)
	LinkOAuth(ctx context.Context, userID int, provider, oauthID string) error
	CreateOAuthUser(ctx context.Context, username, email, provider, oauthID string) (*models.User, error)
	UpdateProfile(ctx context.Context, userID int, req *models.UpdateProfileRequest) (*models.User, error)
}

//--------------------------------------------------------------------------------------|

type sqlRepository struct {
	db     *sql.DB
	hasher Hasher
}

func NewRepository(db *sql.DB, hasher Hasher) Repository {
	return &sqlRepository{db: db, hasher: hasher}
}

//--------------------------------------------------------------------------------------|

func (r *sqlRepository) Register(ctx context.Context, email, username, password string, age int, gender, firstName, lastName string) (*models.User, error) {
	hash, err := r.hasher.Hash(password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	now := time.Now().UTC().Truncate(time.Second)

	result, err := r.db.ExecContext(ctx,
		fmt.Sprintf(`INSERT INTO users (username, email, password_hash, age, gender, first_name, last_name, created_at, role) 
         VALUES (LOWER(?), LOWER(?), ?, ?, ?, ?, ?, ?, '%s')`, models.RoleUser), username, email, hash, age, gender, firstName, lastName, now)

	if err != nil {
		log.Printf("User registration error for email %s: %v", email, err)

		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return nil, validator.ErrUserAlreadyExists
		}
		return nil, fmt.Errorf("database insert error: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve last insert ID: %w", err)
	}

	passHash := string(hash)
	return &models.User{
		ID:           int(id),
		Username:     username,
		Email:        email,
		PasswordHash: &passHash,
		Age:          age,
		Gender:       gender,
		FirstName:    firstName,
		LastName:     lastName,
		CreatedAt:    now,
		Role:         models.RoleUser,
	}, nil
}

//--------------------------------------------------------------------------------------|

func (r *sqlRepository) Login(ctx context.Context, email, password string) (*models.User, error) {
	var user models.User
	var passwordHash, googleID, githubID sql.NullString

	err := r.db.QueryRowContext(ctx,
		fmt.Sprintf(`SELECT %s FROM users WHERE email = LOWER(?)`, userFields), email).Scan(
		&user.ID, &user.Username, &user.Email, &passwordHash, &user.Age, &user.Gender, &user.FirstName, &user.LastName, &googleID, &githubID, &user.CreatedAt, &user.Role)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, validator.ErrInvalidCredentials
	}
	if err != nil {
		return nil, fmt.Errorf("database query error: %w", err)
	}

	if passwordHash.Valid {
		user.PasswordHash = &passwordHash.String
	}
	if googleID.Valid {
		user.GoogleID = &googleID.String
	}
	if githubID.Valid {
		user.GithubID = &githubID.String
	}

	if !passwordHash.Valid {
		return nil, validator.ErrInvalidCredentials
	}

	if err := r.hasher.Compare(passwordHash.String, password); err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return nil, validator.ErrInvalidCredentials
		}
		return nil, fmt.Errorf("password comparison failed: %w", err)
	}

	return &user, nil
}

//--------------------------------------------------------------------------------------|

func (r *sqlRepository) GetByOAuthID(ctx context.Context, provider, oauthID string) (*models.User, error) {
	if !isValidProvider(provider) {
		return nil, fmt.Errorf("invalid oauth provider: %s", provider)
	}
	var user models.User
	var passwordHash, googleID, githubID sql.NullString
	query := fmt.Sprintf("SELECT %s FROM users WHERE %s_id = ?", userFields, provider)

	err := r.db.QueryRowContext(ctx, query, oauthID).Scan(
		&user.ID, &user.Username, &user.Email, &passwordHash, &user.Age, &user.Gender, &user.FirstName, &user.LastName, &googleID, &githubID, &user.CreatedAt, &user.Role)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get user by oauth id failed: %w", err)
	}

	if passwordHash.Valid {
		user.PasswordHash = &passwordHash.String
	}
	if googleID.Valid {
		user.GoogleID = &googleID.String
	}
	if githubID.Valid {
		user.GithubID = &githubID.String
	}

	return &user, nil
}

//--------------------------------------------------------------------------------------|

func (r *sqlRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User
	var passwordHash, googleID, githubID sql.NullString
	query := fmt.Sprintf("SELECT %s FROM users WHERE email = LOWER(?)", userFields)

	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&user.ID, &user.Username, &user.Email, &passwordHash, &user.Age, &user.Gender, &user.FirstName, &user.LastName, &googleID, &githubID, &user.CreatedAt, &user.Role)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, models.ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get user by email failed: %w", err)
	}

	if passwordHash.Valid {
		user.PasswordHash = &passwordHash.String
	}
	if googleID.Valid {
		user.GoogleID = &googleID.String
	}
	if githubID.Valid {
		user.GithubID = &githubID.String
	}
	return &user, nil
}

//--------------------------------------------------------------------------------------|

func (r *sqlRepository) GetByID(ctx context.Context, id int) (*models.User, error) {
	var user models.User
	var passwordHash, googleID, githubID sql.NullString
	query := fmt.Sprintf("SELECT %s FROM users WHERE id = ?", userFields)

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&user.ID, &user.Username, &user.Email, &passwordHash, &user.Age, &user.Gender, &user.FirstName, &user.LastName, &googleID, &githubID, &user.CreatedAt, &user.Role)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, models.ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get user by id failed: %w", err)
	}

	if passwordHash.Valid {
		user.PasswordHash = &passwordHash.String
	}
	if googleID.Valid {
		user.GoogleID = &googleID.String
	}
	if githubID.Valid {
		user.GithubID = &githubID.String
	}
	return &user, nil
}

//--------------------------------------------------------------------------------------|

func (r *sqlRepository) LinkOAuth(ctx context.Context, userID int, provider, oauthID string) error {
	if !isValidProvider(provider) {
		return fmt.Errorf("invalid oauth provider: %s", provider)
	}
	query := fmt.Sprintf("UPDATE users SET %s_id = ? WHERE id = ?", provider)
	_, err := r.db.ExecContext(ctx, query, oauthID, userID)
	if err != nil {
		return fmt.Errorf("link oauth failed: %w", err)
	}
	return nil
}

//--------------------------------------------------------------------------------------|

func (r *sqlRepository) CreateOAuthUser(ctx context.Context, username, email, provider, oauthID string) (*models.User, error) {
	if !isValidProvider(provider) {
		return nil, fmt.Errorf("invalid oauth provider: %s", provider)
	}
	uniqueUsername := r.ensureUniqueUsername(ctx, username)

	now := time.Now().UTC().Truncate(time.Second)
	query := fmt.Sprintf("INSERT INTO users (username, email, %s_id, age, gender, first_name, last_name, created_at, role) VALUES (LOWER(?), LOWER(?), ?, 0, '', '', '', ?, '%s')", provider, models.RoleUser)

	result, err := r.db.ExecContext(ctx, query, uniqueUsername, email, oauthID, now)
	if err != nil {
		return nil, fmt.Errorf("create oauth user failed: %w", err)
	}

	id, _ := result.LastInsertId()
	return &models.User{
		ID:        int(id),
		Username:  uniqueUsername,
		Email:     email,
		CreatedAt: now,
		Role:      models.RoleUser,
	}, nil
}

//--------------------------------------------------------------------------------------|

func (r *sqlRepository) UpdateProfile(ctx context.Context, userID int, req *models.UpdateProfileRequest) (*models.User, error) {
	var query string
	var args []interface{}

	query = "UPDATE users SET email = LOWER(?), first_name = ?, last_name = ?, age = ?, gender = ?"
	args = append(args, req.Email, req.FirstName, req.LastName, req.Age, req.Gender)

	if req.Password != "" {
		hash, err := r.hasher.Hash(req.Password)
		if err != nil {
			return nil, fmt.Errorf("failed to hash password: %w", err)
		}
		query += ", password_hash = ?"
		args = append(args, hash)
	}

	query += " WHERE id = ?"
	args = append(args, userID)

	_, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return nil, validator.ErrUserAlreadyExists
		}
		return nil, fmt.Errorf("update user profile failed: %w", err)
	}

	return r.GetByID(ctx, userID)
}

//--------------------------------------------------------------------------------------|

func (r *sqlRepository) ensureUniqueUsername(ctx context.Context, username string) string {
	var count int
	baseUsername := username
	i := 1
	for {
		err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM users WHERE username = LOWER(?)", username).Scan(&count)
		if err != nil || count == 0 {
			break
		}
		username = fmt.Sprintf("%s%d", baseUsername, i)
		i++
	}
	return username
}

//--------------------------------------------------------------------------------------|

func isValidProvider(provider string) bool {
	return provider == "google" || provider == "github"
}

//--------------------------------------------------------------------------------------|
