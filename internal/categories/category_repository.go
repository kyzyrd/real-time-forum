package categories

import (
	"context"
	"database/sql"
	"fmt"
	"forum/internal/models"
	"forum/internal/utils"
	"strings"
	"time"
)

//--------------------------------------------------------------------------------------|

type Repository interface {
	GetCategories(ctx context.Context) ([]models.Category, error)
	CreateCategory(ctx context.Context, name string) (*models.Category, error)
}

//--------------------------------------------------------------------------------------|

type sqlRepository struct {
	db    *sql.DB
	cache *utils.Cache
}

const (
	categoriesCacheKey = "all_categories"
	categoriesCacheTTL = 10 * time.Minute
)

func NewRepository(db *sql.DB) Repository {
	return &sqlRepository{
		db:    db,
		cache: utils.NewCache(),
	}
}

//--------------------------------------------------------------------------------------|

func (r *sqlRepository) GetCategories(ctx context.Context) ([]models.Category, error) {
	// Try to get from cache first
	if val, found := r.cache.Get(categoriesCacheKey); found {
		if cats, ok := val.([]models.Category); ok {
			return cats, nil
		}
	}

	rows, err := r.db.QueryContext(ctx, `SELECT id, name FROM categories ORDER BY name ASC`)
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

	// Store in cache
	r.cache.Set(categoriesCacheKey, categories, categoriesCacheTTL)

	return categories, nil
}

//--------------------------------------------------------------------------------------|

func (r *sqlRepository) CreateCategory(ctx context.Context, name string) (*models.Category, error) {
	result, err := r.db.ExecContext(ctx, `INSERT INTO categories (name) VALUES (?)`, name)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return nil, models.ErrUniqueConstraint
		}

		return nil, fmt.Errorf("create category failed: %w", err)
	}

	// Invalidate cache on creation
	r.cache.Delete(categoriesCacheKey)

	id, _ := result.LastInsertId()
	return &models.Category{ID: int(id), Name: name}, nil
}
