package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/iqbalans/coffee-pos/internal/entity"
)

type TableRepository interface {
	FindByID(ctx context.Context, id string) (*entity.Table, error)
	FindByName(ctx context.Context, name string) (*entity.Table, error)
	FindAll(ctx context.Context) ([]entity.Table, error)
	Create(ctx context.Context, table *entity.Table) error
	Update(ctx context.Context, table *entity.Table) error
	Delete(ctx context.Context, id string) error
	UpdateStatus(ctx context.Context, id string, status string) error
	WithTx(tx *sql.Tx) TableRepository
}

type tableRepository struct {
	db sqlDB
}

func NewTableRepository(db sqlDB) TableRepository {
	return &tableRepository{db: db}
}

func (r *tableRepository) WithTx(tx *sql.Tx) TableRepository {
	return &tableRepository{db: tx}
}

func (r *tableRepository) FindByID(ctx context.Context, id string) (*entity.Table, error) {
	query := `
		SELECT id, name, capacity, status, created_at, updated_at, deleted_at
		FROM tables
		WHERE id = ? AND deleted_at IS NULL
	`

	var table entity.Table
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&table.ID,
		&table.Name,
		&table.Capacity,
		&table.Status,
		&table.CreatedAt,
		&table.UpdatedAt,
		&table.DeletedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &table, nil
}

func (r *tableRepository) FindByName(ctx context.Context, name string) (*entity.Table, error) {
	query := `
		SELECT id, name, capacity, status, created_at, updated_at, deleted_at
		FROM tables
		WHERE name = ? AND deleted_at IS NULL
	`

	var table entity.Table
	err := r.db.QueryRowContext(ctx, query, name).Scan(
		&table.ID,
		&table.Name,
		&table.Capacity,
		&table.Status,
		&table.CreatedAt,
		&table.UpdatedAt,
		&table.DeletedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &table, nil
}

func (r *tableRepository) FindAll(ctx context.Context) ([]entity.Table, error) {
	query := `
		SELECT id, name, capacity, status, created_at, updated_at, deleted_at
		FROM tables
		WHERE deleted_at IS NULL
		ORDER BY name ASC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tables := []entity.Table{}
	for rows.Next() {
		var table entity.Table
		err := rows.Scan(
			&table.ID,
			&table.Name,
			&table.Capacity,
			&table.Status,
			&table.CreatedAt,
			&table.UpdatedAt,
			&table.DeletedAt,
		)
		if err != nil {
			return nil, err
		}
		tables = append(tables, table)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tables, nil
}

func (r *tableRepository) Create(ctx context.Context, table *entity.Table) error {
	table.ID = uuid.New().String()
	table.CreatedAt = time.Now()
	table.UpdatedAt = table.CreatedAt
	if table.Status == "" {
		table.Status = entity.TableStatusAvailable
	}

	query := `
		INSERT INTO tables (id, name, capacity, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		table.ID,
		table.Name,
		table.Capacity,
		table.Status,
		table.CreatedAt,
		table.UpdatedAt,
	)

	return err
}

func (r *tableRepository) Update(ctx context.Context, table *entity.Table) error {
	table.UpdatedAt = time.Now()

	query := `
		UPDATE tables
		SET name = ?, capacity = ?, updated_at = ?
		WHERE id = ? AND deleted_at IS NULL
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		table.Name,
		table.Capacity,
		table.UpdatedAt,
		table.ID,
	)

	return err
}

func (r *tableRepository) Delete(ctx context.Context, id string) error {
	query := `
		UPDATE tables
		SET deleted_at = NOW()
		WHERE id = ? AND deleted_at IS NULL
	`

	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

func (r *tableRepository) UpdateStatus(ctx context.Context, id string, status string) error {
	query := `
		UPDATE tables
		SET status = ?, updated_at = NOW()
		WHERE id = ? AND deleted_at IS NULL
	`

	_, err := r.db.ExecContext(ctx, query, status, id)
	return err
}
