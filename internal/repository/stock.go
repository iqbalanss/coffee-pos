package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/iqbalans/coffee-pos/internal/entity"
)

type StockFilter struct {
	ProductID string
	UserID    string
	Type      string
	Page      int
	Limit     int
}

type StockRepository interface {
	Create(ctx context.Context, movement *entity.StockMovement) error
	FindByProductID(ctx context.Context, productID string, filter StockFilter) ([]entity.StockMovement, int, error)
	FindAll(ctx context.Context, filter StockFilter) ([]entity.StockMovement, int, error)
	WithTx(tx *sql.Tx) StockRepository
}

type stockRepository struct {
	db sqlDB
}

func NewStockRepository(db sqlDB) StockRepository {
	return &stockRepository{db: db}
}

func (r *stockRepository) WithTx(tx *sql.Tx) StockRepository {
	return &stockRepository{db: tx}
}

func (r *stockRepository) Create(ctx context.Context, movement *entity.StockMovement) error {
	movement.ID = uuid.New().String()
	movement.CreatedAt = time.Now()
	movement.UpdatedAt = movement.CreatedAt

	query := `
		INSERT INTO stock_movements (id, product_id, user_id, type, quantity, stock_before, stock_after, notes, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		movement.ID,
		movement.ProductID,
		movement.UserID,
		movement.Type,
		movement.Quantity,
		movement.StockBefore,
		movement.StockAfter,
		movement.Notes,
		movement.CreatedAt,
		movement.UpdatedAt,
	)

	return err
}

func (r *stockRepository) FindByProductID(ctx context.Context, productID string, filter StockFilter) ([]entity.StockMovement, int, error) {
	whereClause := " WHERE sm.product_id = ?"
	args := []interface{}{productID}

	if filter.UserID != "" {
		whereClause += " AND sm.user_id = ?"
		args = append(args, filter.UserID)
	}

	if filter.Type != "" {
		whereClause += " AND sm.type = ?"
		args = append(args, filter.Type)
	}

	countQuery := "SELECT COUNT(*) FROM stock_movements sm" + whereClause
	var total int
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 20
	} else if limit > 100 {
		limit = 100
	}

	page := filter.Page
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * limit

	query := `
		SELECT sm.id, sm.product_id, sm.user_id, sm.type, sm.quantity,
		       sm.stock_before, sm.stock_after, sm.notes, sm.created_at, sm.updated_at,
		       p.id, p.name,
		       u.id, u.name
		FROM stock_movements sm
		JOIN products p ON p.id = sm.product_id
		JOIN users u ON u.id = sm.user_id
	` + whereClause + ` ORDER BY sm.created_at DESC LIMIT ? OFFSET ?`

	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	movements := []entity.StockMovement{}
	for rows.Next() {
		var sm entity.StockMovement
		var pID, pName, uID, uName string
		var notes sql.NullString

		err := rows.Scan(
			&sm.ID,
			&sm.ProductID,
			&sm.UserID,
			&sm.Type,
			&sm.Quantity,
			&sm.StockBefore,
			&sm.StockAfter,
			&notes,
			&sm.CreatedAt,
			&sm.UpdatedAt,
			&pID,
			&pName,
			&uID,
			&uName,
		)
		if err != nil {
			return nil, 0, err
		}

		if notes.Valid {
			sm.Notes = notes.String
		}

		sm.Product = &entity.Product{
			ID:   pID,
			Name: pName,
		}

		sm.User = &entity.User{
			ID:   uID,
			Name: uName,
		}

		movements = append(movements, sm)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return movements, total, nil
}

func (r *stockRepository) FindAll(ctx context.Context, filter StockFilter) ([]entity.StockMovement, int, error) {
	whereClause := " WHERE 1=1"
	args := []interface{}{}

	if filter.ProductID != "" {
		whereClause += " AND sm.product_id = ?"
		args = append(args, filter.ProductID)
	}

	if filter.UserID != "" {
		whereClause += " AND sm.user_id = ?"
		args = append(args, filter.UserID)
	}

	if filter.Type != "" {
		whereClause += " AND sm.type = ?"
		args = append(args, filter.Type)
	}

	countQuery := "SELECT COUNT(*) FROM stock_movements sm" + whereClause
	var total int
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 20
	} else if limit > 100 {
		limit = 100
	}

	page := filter.Page
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * limit

	query := `
		SELECT sm.id, sm.product_id, sm.user_id, sm.type, sm.quantity,
		       sm.stock_before, sm.stock_after, sm.notes, sm.created_at, sm.updated_at,
		       p.id, p.name,
		       u.id, u.name
		FROM stock_movements sm
		JOIN products p ON p.id = sm.product_id
		JOIN users u ON u.id = sm.user_id
	` + whereClause + ` ORDER BY sm.created_at DESC LIMIT ? OFFSET ?`

	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	movements := []entity.StockMovement{}
	for rows.Next() {
		var sm entity.StockMovement
		var pID, pName, uID, uName string
		var notes sql.NullString

		err := rows.Scan(
			&sm.ID,
			&sm.ProductID,
			&sm.UserID,
			&sm.Type,
			&sm.Quantity,
			&sm.StockBefore,
			&sm.StockAfter,
			&notes,
			&sm.CreatedAt,
			&sm.UpdatedAt,
			&pID,
			&pName,
			&uID,
			&uName,
		)
		if err != nil {
			return nil, 0, err
		}

		if notes.Valid {
			sm.Notes = notes.String
		}

		sm.Product = &entity.Product{
			ID:   pID,
			Name: pName,
		}

		sm.User = &entity.User{
			ID:   uID,
			Name: uName,
		}

		movements = append(movements, sm)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return movements, total, nil
}
