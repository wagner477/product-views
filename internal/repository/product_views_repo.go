package repository

import (
	"context"
	"database/sql"

	"github.com/wagner477/product-views/internal/domain"
)

type ProductViewsRepository struct {
	db *sql.DB
}

func NewProductViewsRepository(db *sql.DB) *ProductViewsRepository {
	return &ProductViewsRepository{db: db}
}

func (r *ProductViewsRepository) Insert(ctx context.Context, v domain.ProductView) error {

	const query = `
		INSERT INTO product_views (product_id, viewed_at)
		VALUES ($1, $2)
	`

	_, err := r.db.ExecContext(ctx, query, v.ProductID, v.ViewedAt)

	return err
}
