// Package auth provides authentication and authorization functionality
// including user registration, login, logout, session management,
// and OAuth integration with Google and GitHub providers.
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

	"golang.org/x/crypto/bcrypt"
)

//--------------------------------------------------------------------------------------|

// Hasher defines the interface for password hashing and comparison.
type Hasher interface {
	// Hash creates a secure hash of the given password.
	Hash(password string) (string, error)
	// Compare verifies the given password against the hash.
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

// NewHasher creates a new instance of the bcrypt hasher.
func NewHasher() Hasher {
	return &bcryptHasher{}
}

//--------------------------------------------------------------------------------------|

const (
	userFields = "id, username, email, password_hash, COALESCE(age, 0), COALESCE(gender, ''), COALESCE(first_name, ''), COALESCE(last_name, ''), google_id, github_id, created_at, role"
)

//--------------------------------------------------------------------------------------|

// Repository defines the interface for persisting and retrieving authentication data.
type Repository interface {
	// Register creates a new user with the given details.
	Register(ctx context.Context, email, username, password string, age int, gender, firstName, lastName string) (*models.User, error)
	// Login validates credentials and returns the user if successful.
	Login(ctx context.Context, email, password string) (*models.User, error)
	// GetByOAuthID finds a user by their provider-specific ID (e.g., Google ID).
	GetByOAuthID(ctx context.Context, provider, oauthID string) (*models.User, error)
	// GetByEmail finds a user by their email address.
	GetByEmail(ctx context.Context, email string) (*models.User, error)
	// GetByID finds a user by their primary ID.
	GetByID(ctx context.Context, id int) (*models.User, error)
	// LinkOAuth associates an external provider ID with an existing user.
	LinkOAuth(ctx context.Context, userID int, provider, oauthID string) error
	// CreateOAuthUser creates a new user sourced from an OAuth provider.
	CreateOAuthUser(ctx context.Context, username, email, provider, oauthID string) (*models.User, error)
	// UpdateProfile modifies user profile fields (and optionally password).
	UpdateProfile(ctx context.Context, userID int, req *models.UpdateProfileRequest) (*models.User, error)
}

//--------------------------------------------------------------------------------------|

type sqlRepository struct {
	db     *sql.DB
	hasher Hasher
}

// NewRepository creates a new instance of the auth repository.
func NewRepository(db *sql.DB, hasher Hasher) Repository {
	return &sqlRepository{db: db, hasher: hasher}
}

//--------------------------------------------------------------------------------------|

// Register creates a new user account with hashed password.
func (r *sqlRepository) Register(ctx context.Context, email, username, password string, age int, gender, firstName, lastName string) (*models.User, error) {
	hash, err := r.hasher.Hash(password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	now := time.Now().UTC().Truncate(time.Second)
	userID, err := r.insertUser(ctx, email, username, hash, age, gender, firstName, lastName, now)
	if err != nil {
		return nil, err
	}

	passHash := string(hash)
	return &models.User{
		ID:           userID,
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

// insertUser performs the database insertion for a new user.
func (r *sqlRepository) insertUser(ctx context.Context, email, username, hash string, age int, gender, firstName, lastName string, createdAt time.Time) (int, error) {
	result, err := r.db.ExecContext(ctx,
		fmt.Sprintf(`INSERT INTO users (username, email, password_hash, age, gender, first_name, last_name, created_at, role) 
         VALUES (LOWER(?), LOWER(?), ?, ?, ?, ?, ?, ?, '%s')`, models.RoleUser), username, email, hash, age, gender, firstName, lastName, createdAt)

	if err != nil {
		log.Printf("User registration error for email %s: %v", email, err)

		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return 0, models.ErrUserAlreadyExists
		}
		return 0, fmt.Errorf("database insert error: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to retrieve last insert ID: %w", err)
	}

	return int(id), nil
}

//--------------------------------------------------------------------------------------|

// Login authenticates a user by email and password.
func (r *sqlRepository) Login(ctx context.Context, email, password string) (*models.User, error) {
	row := r.db.QueryRowContext(ctx, fmt.Sprintf(`SELECT %s FROM users WHERE email = LOWER(?)`, userFields), email)
	user, err := r.scanUser(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, models.ErrInvalidCredentials
	}
	if err != nil {
		return nil, fmt.Errorf("database query error: %w", err)
	}

	if user.PasswordHash == nil {
		return nil, models.ErrInvalidCredentials
	}

	if err := r.hasher.Compare(*user.PasswordHash, password); err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return nil, models.ErrInvalidCredentials
		}
		return nil, fmt.Errorf("password comparison failed: %w", err)
	}

	return user, nil
}

//--------------------------------------------------------------------------------------|

// GetByOAuthID retrieves a user by their OAuth provider and ID.
func (r *sqlRepository) GetByOAuthID(ctx context.Context, provider, oauthID string) (*models.User, error) {
	if !isValidProvider(provider) {
		return nil, fmt.Errorf("invalid oauth provider: %s", provider)
	}
	query := fmt.Sprintf("SELECT %s FROM users WHERE %s_id = ?", userFields, provider)
	row := r.db.QueryRowContext(ctx, query, oauthID)

	user, err := r.scanUser(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get user by oauth id failed: %w", err)
	}

	return user, nil
}

//--------------------------------------------------------------------------------------|

// GetByEmail retrieves a user by their email address.
func (r *sqlRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	query := fmt.Sprintf("SELECT %s FROM users WHERE email = LOWER(?)", userFields)
	row := r.db.QueryRowContext(ctx, query, email)

	user, err := r.scanUser(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, models.ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get user by email failed: %w", err)
	}

	return user, nil
}

//--------------------------------------------------------------------------------------|

// GetByID retrieves a user by their unique ID.
func (r *sqlRepository) GetByID(ctx context.Context, id int) (*models.User, error) {
	query := fmt.Sprintf("SELECT %s FROM users WHERE id = ?", userFields)
	row := r.db.QueryRowContext(ctx, query, id)

	user, err := r.scanUser(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, models.ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get user by id failed: %w", err)
	}

	return user, nil
}

//--------------------------------------------------------------------------------------|

func (r *sqlRepository) scanUser(row *sql.Row) (*models.User, error) {
	var user models.User
	var passwordHash, googleID, githubID sql.NullString

	err := row.Scan(
		&user.ID, &user.Username, &user.Email, &passwordHash, &user.Age, &user.Gender, &user.FirstName, &user.LastName, &googleID, &githubID, &user.CreatedAt, &user.Role)

	if err != nil {
		return nil, err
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

// LinkOAuth associates an OAuth ID with an existing user account.
func (r *sqlRepository) LinkOAuth(ctx context.Context, userID int, provider, oauthID string) error {
	if !isValidProvider(provider) {
		return fmt.Errorf("invalid oauth provider: %s", provider)
	}
	query := fmt.Sprintf("UPDATE users SET %s_id = ? WHERE id = ?", provider)
	res, err := r.db.ExecContext(ctx, query, oauthID, userID)
	if err != nil {
		return fmt.Errorf("link oauth failed: %w", err)
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return models.ErrUserNotFound
	}
	return nil
}

//--------------------------------------------------------------------------------------|

// CreateOAuthUser creates a new user account initialized with OAuth information.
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

// UpdateProfile updates user information, optionally including a new password.
func (r *sqlRepository) UpdateProfile(ctx context.Context, userID int, req *models.UpdateProfileRequest) (*models.User, error) {
	query, args, err := r.buildUpdateProfileQuery(userID, req)
	if err != nil {
		return nil, err
	}

	_, err = r.db.ExecContext(ctx, query, args...)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return nil, models.ErrUserAlreadyExists
		}
		return nil, fmt.Errorf("update user profile failed: %w", err)
	}

	return r.GetByID(ctx, userID)
}

// buildUpdateProfileQuery constructs the SQL query and arguments for profile updates.
func (r *sqlRepository) buildUpdateProfileQuery(userID int, req *models.UpdateProfileRequest) (string, []interface{}, error) {
	query := "UPDATE users SET email = LOWER(?), first_name = ?, last_name = ?, age = ?, gender = ?"
	args := []interface{}{req.Email, req.FirstName, req.LastName, req.Age, req.Gender}

	if req.Password != "" {
		hash, err := r.hasher.Hash(req.Password)
		if err != nil {
			return "", nil, fmt.Errorf("failed to hash password: %w", err)
		}
		query += ", password_hash = ?"
		args = append(args, hash)
	}

	query += " WHERE id = ?"
	args = append(args, userID)

	return query, args, nil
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
