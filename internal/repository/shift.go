package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/iqbalans/coffee-pos/internal/entity"
)

type ShiftRepository interface {
	FindByID(ctx context.Context, id string) (*entity.Shift, error)
	FindOpenByCashierID(ctx context.Context, cashierID string) (*entity.Shift, error)
	FindAll(ctx context.Context, cashierID string, page, limit int) ([]entity.Shift, int, error)
	Create(ctx context.Context, shift *entity.Shift) error
	UpdateTotalTransactions(ctx context.Context, id string, total int64) error
	Close(ctx context.Context, id string, closingCash int64, notes string) error
	WithTx(tx *sql.Tx) ShiftRepository
}

type shiftRepository struct {
	db sqlDB
}

func NewShiftRepository(db sqlDB) ShiftRepository {
	return &shiftRepository{db: db}
}

func (r *shiftRepository) WithTx(tx *sql.Tx) ShiftRepository {
	return &shiftRepository{db: tx}
}

func (r *shiftRepository) FindByID(ctx context.Context, id string) (*entity.Shift, error) {
	query := `
		SELECT s.id, s.cashier_id, s.opened_at, s.closed_at, s.opening_cash, s.closing_cash,
		       s.total_transactions, s.status, s.notes, s.created_at, s.updated_at,
		       u.id, u.name
		FROM shifts s
		LEFT JOIN users u ON u.id = s.cashier_id
		WHERE s.id = ?
	`

	var s entity.Shift
	var notes sql.NullString
	var closedAt sql.NullTime
	var closingCash sql.NullInt64
	var uID, uName sql.NullString

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&s.ID,
		&s.CashierID,
		&s.OpenedAt,
		&closedAt,
		&s.OpeningCash,
		&closingCash,
		&s.TotalTransactions,
		&s.Status,
		&notes,
		&s.CreatedAt,
		&s.UpdatedAt,
		&uID,
		&uName,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	if closedAt.Valid {
		s.ClosedAt = &closedAt.Time
	}
	if closingCash.Valid {
		s.ClosingCash = &closingCash.Int64
	}
	if notes.Valid {
		s.Notes = notes.String
	}
	if uID.Valid {
		s.Cashier = &entity.User{
			ID:   uID.String,
			Name: uName.String,
		}
	}

	return &s, nil
}

func (r *shiftRepository) FindOpenByCashierID(ctx context.Context, cashierID string) (*entity.Shift, error) {
	query := `
		SELECT s.id, s.cashier_id, s.opened_at, s.closed_at, s.opening_cash, s.closing_cash,
		       s.total_transactions, s.status, s.notes, s.created_at, s.updated_at,
		       u.id, u.name
		FROM shifts s
		LEFT JOIN users u ON u.id = s.cashier_id
		WHERE s.cashier_id = ? AND s.status = 'open'
	`

	var s entity.Shift
	var notes sql.NullString
	var closedAt sql.NullTime
	var closingCash sql.NullInt64
	var uID, uName sql.NullString

	err := r.db.QueryRowContext(ctx, query, cashierID).Scan(
		&s.ID,
		&s.CashierID,
		&s.OpenedAt,
		&closedAt,
		&s.OpeningCash,
		&closingCash,
		&s.TotalTransactions,
		&s.Status,
		&notes,
		&s.CreatedAt,
		&s.UpdatedAt,
		&uID,
		&uName,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	if closedAt.Valid {
		s.ClosedAt = &closedAt.Time
	}
	if closingCash.Valid {
		s.ClosingCash = &closingCash.Int64
	}
	if notes.Valid {
		s.Notes = notes.String
	}
	if uID.Valid {
		s.Cashier = &entity.User{
			ID:   uID.String,
			Name: uName.String,
		}
	}

	return &s, nil
}

func (r *shiftRepository) FindAll(ctx context.Context, cashierID string, page, limit int) ([]entity.Shift, int, error) {
	whereClause := " WHERE 1=1"
	args := []interface{}{}

	if cashierID != "" {
		whereClause += " AND s.cashier_id = ?"
		args = append(args, cashierID)
	}

	countQuery := "SELECT COUNT(*) FROM shifts s" + whereClause
	var total int
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	if limit <= 0 {
		limit = 20
	} else if limit > 100 {
		limit = 100
	}

	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * limit

	query := `
		SELECT s.id, s.cashier_id, s.opened_at, s.closed_at, s.opening_cash, s.closing_cash,
		       s.total_transactions, s.status, s.notes, s.created_at, s.updated_at,
		       u.id, u.name
		FROM shifts s
		LEFT JOIN users u ON u.id = s.cashier_id
	` + whereClause + ` ORDER BY s.opened_at DESC LIMIT ? OFFSET ?`

	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	shifts := []entity.Shift{}
	for rows.Next() {
		var s entity.Shift
		var notes sql.NullString
		var closedAt sql.NullTime
		var closingCash sql.NullInt64
		var uID, uName sql.NullString

		err := rows.Scan(
			&s.ID,
			&s.CashierID,
			&s.OpenedAt,
			&closedAt,
			&s.OpeningCash,
			&closingCash,
			&s.TotalTransactions,
			&s.Status,
			&notes,
			&s.CreatedAt,
			&s.UpdatedAt,
			&uID,
			&uName,
		)
		if err != nil {
			return nil, 0, err
		}

		if closedAt.Valid {
			s.ClosedAt = &closedAt.Time
		}
		if closingCash.Valid {
			s.ClosingCash = &closingCash.Int64
		}
		if notes.Valid {
			s.Notes = notes.String
		}
		if uID.Valid {
			s.Cashier = &entity.User{
				ID:   uID.String,
				Name: uName.String,
			}
		}

		shifts = append(shifts, s)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return shifts, total, nil
}

func (r *shiftRepository) Create(ctx context.Context, shift *entity.Shift) error {
	shift.ID = uuid.New().String()
	now := time.Now()
	shift.CreatedAt = now
	shift.UpdatedAt = now
	shift.OpenedAt = now
	if shift.Status == "" {
		shift.Status = entity.ShiftStatusOpen
	}

	query := `
		INSERT INTO shifts (id, cashier_id, opened_at, opening_cash, total_transactions, status, notes, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		shift.ID,
		shift.CashierID,
		shift.OpenedAt,
		shift.OpeningCash,
		shift.TotalTransactions,
		shift.Status,
		shift.Notes,
		shift.CreatedAt,
		shift.UpdatedAt,
	)

	return err
}

func (r *shiftRepository) Close(ctx context.Context, id string, closingCash int64, notes string) error {
	query := `
		UPDATE shifts SET
		    status = 'closed',
		    closed_at = NOW(),
		    closing_cash = ?,
		    notes = ?,
		    updated_at = NOW()
		WHERE id = ? AND status = 'open'
	`

	_, err := r.db.ExecContext(ctx, query, closingCash, notes, id)
	return err
}

func (r *shiftRepository) UpdateTotalTransactions(ctx context.Context, id string, total int64) error {
	query := `
		UPDATE shifts
		SET total_transactions = ?, updated_at = NOW()
		WHERE id = ?
	`

	_, err := r.db.ExecContext(ctx, query, total, id)
	return err
}
