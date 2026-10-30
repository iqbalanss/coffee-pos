package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/iqbalans/coffee-pos/internal/entity"
)

type OrderFilter struct {
	ShiftID   string
	CashierID string
	Status    string
	Page      int
	Limit     int
}

type OrderRepository interface {
	FindByID(ctx context.Context, id string) (*entity.Order, error)
	CountPaidByShiftID(ctx context.Context, shiftID string) (int64, error)
	FindAll(ctx context.Context, filter OrderFilter) ([]entity.Order, int, error)
	Create(ctx context.Context, order *entity.Order) error
	Update(ctx context.Context, order *entity.Order) error
	AddItem(ctx context.Context, item *entity.OrderItem) error
	UpdateItem(ctx context.Context, item *entity.OrderItem) error
	DeleteItem(ctx context.Context, itemID string) error
	FindItemByID(ctx context.Context, itemID string) (*entity.OrderItem, error)
	RecalculateTotal(ctx context.Context, orderID string) error
	WithTx(tx *sql.Tx) OrderRepository
}

type orderRepository struct {
	db sqlDB
}

func NewOrderRepository(db sqlDB) OrderRepository {
	return &orderRepository{db: db}
}

func (r *orderRepository) WithTx(tx *sql.Tx) OrderRepository {
	return &orderRepository{db: tx}
}

func (r *orderRepository) CountPaidByShiftID(ctx context.Context, shiftID string) (int64, error) {
	query := `
		SELECT COUNT(*)
		FROM orders
		WHERE shift_id = ? AND status = 'paid'
	`

	var count int64
	if err := r.db.QueryRowContext(ctx, query, shiftID).Scan(&count); err != nil {
		return 0, err
	}

	return count, nil
}

func (r *orderRepository) FindByID(ctx context.Context, id string) (*entity.Order, error) {
	query := `
		SELECT o.id, o.shift_id, o.cashier_id, o.table_id, o.promo_id, o.status,
		       o.subtotal, o.discount_amount, o.total, o.notes, o.created_at, o.updated_at,
		       u.id, u.name,
		       t.id, t.name, t.capacity, t.status,
		       pr.id, pr.name, pr.code, pr.type, pr.value
		FROM orders o
		LEFT JOIN users u ON u.id = o.cashier_id
		LEFT JOIN tables t ON t.id = o.table_id AND t.deleted_at IS NULL
		LEFT JOIN promos pr ON pr.id = o.promo_id AND pr.deleted_at IS NULL
		WHERE o.id = ?
	`

	var order entity.Order
	var notes sql.NullString
	var uID, uName sql.NullString
	var tID, tName, tStatus sql.NullString
	var tCapacity sql.NullInt64
	var prID, prName, prCode, prType sql.NullString
	var prValue sql.NullInt64

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&order.ID,
		&order.ShiftID,
		&order.CashierID,
		&order.TableID,
		&order.PromoID,
		&order.Status,
		&order.Subtotal,
		&order.DiscountAmount,
		&order.Total,
		&notes,
		&order.CreatedAt,
		&order.UpdatedAt,
		&uID,
		&uName,
		&tID,
		&tName,
		&tCapacity,
		&tStatus,
		&prID,
		&prName,
		&prCode,
		&prType,
		&prValue,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	if notes.Valid {
		order.Notes = notes.String
	}

	if uID.Valid {
		order.Cashier = &entity.User{
			ID:   uID.String,
			Name: uName.String,
		}
	}

	if tID.Valid {
		order.Table = &entity.Table{
			ID:       tID.String,
			Name:     tName.String,
			Capacity: int(tCapacity.Int64),
			Status:   tStatus.String,
		}
	}

	if prID.Valid {
		order.Promo = &entity.Promo{
			ID:    prID.String,
			Name:  prName.String,
			Code:  prCode.String,
			Type:  prType.String,
			Value: prValue.Int64,
		}
	}

	itemQuery := `
		SELECT oi.id, oi.order_id, oi.product_id, oi.quantity, oi.price, oi.subtotal,
		       oi.notes, oi.created_at, oi.updated_at,
		       p.id, p.name, p.price as product_price
		FROM order_items oi
		JOIN products p ON p.id = oi.product_id
		WHERE oi.order_id = ?
	`

	rows, err := r.db.QueryContext(ctx, itemQuery, order.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	order.Items = []entity.OrderItem{}
	for rows.Next() {
		var item entity.OrderItem
		var itemNotes sql.NullString
		var pID, pName string
		var pPrice int64

		err := rows.Scan(
			&item.ID,
			&item.OrderID,
			&item.ProductID,
			&item.Quantity,
			&item.Price,
			&item.Subtotal,
			&itemNotes,
			&item.CreatedAt,
			&item.UpdatedAt,
			&pID,
			&pName,
			&pPrice,
		)
		if err != nil {
			return nil, err
		}

		if itemNotes.Valid {
			item.Notes = itemNotes.String
		}

		item.Product = &entity.Product{
			ID:    pID,
			Name:  pName,
			Price: pPrice,
		}

		order.Items = append(order.Items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &order, nil
}

func (r *orderRepository) FindAll(ctx context.Context, filter OrderFilter) ([]entity.Order, int, error) {
	whereClause := " WHERE 1=1"
	args := []interface{}{}

	if filter.ShiftID != "" {
		whereClause += " AND o.shift_id = ?"
		args = append(args, filter.ShiftID)
	}

	if filter.CashierID != "" {
		whereClause += " AND o.cashier_id = ?"
		args = append(args, filter.CashierID)
	}

	if filter.Status != "" {
		whereClause += " AND o.status = ?"
		args = append(args, filter.Status)
	}

	countQuery := "SELECT COUNT(*) FROM orders o" + whereClause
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
		SELECT o.id, o.shift_id, o.cashier_id, o.table_id, o.promo_id, o.status,
		       o.subtotal, o.discount_amount, o.total, o.notes, o.created_at, o.updated_at,
		       u.id, u.name
		FROM orders o
		LEFT JOIN users u ON u.id = o.cashier_id
	` + whereClause + ` ORDER BY o.created_at DESC LIMIT ? OFFSET ?`

	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	orders := []entity.Order{}
	for rows.Next() {
		var order entity.Order
		var notes sql.NullString
		var uID, uName sql.NullString

		err := rows.Scan(
			&order.ID,
			&order.ShiftID,
			&order.CashierID,
			&order.TableID,
			&order.PromoID,
			&order.Status,
			&order.Subtotal,
			&order.DiscountAmount,
			&order.Total,
			&notes,
			&order.CreatedAt,
			&order.UpdatedAt,
			&uID,
			&uName,
		)
		if err != nil {
			return nil, 0, err
		}

		if notes.Valid {
			order.Notes = notes.String
		}

		if uID.Valid {
			order.Cashier = &entity.User{
				ID:   uID.String,
				Name: uName.String,
			}
		}

		orders = append(orders, order)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return orders, total, nil
}

func (r *orderRepository) Create(ctx context.Context, order *entity.Order) error {
	order.ID = uuid.New().String()
	order.CreatedAt = time.Now()
	order.UpdatedAt = order.CreatedAt

	query := `
		INSERT INTO orders (id, shift_id, cashier_id, table_id, promo_id, status, subtotal, discount_amount, total, notes, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		order.ID,
		order.ShiftID,
		order.CashierID,
		order.TableID,
		order.PromoID,
		order.Status,
		order.Subtotal,
		order.DiscountAmount,
		order.Total,
		order.Notes,
		order.CreatedAt,
		order.UpdatedAt,
	)

	return err
}

func (r *orderRepository) Update(ctx context.Context, order *entity.Order) error {
	order.UpdatedAt = time.Now()

	query := `
		UPDATE orders
		SET table_id = ?, promo_id = ?, status = ?, subtotal = ?, discount_amount = ?, total = ?, notes = ?, updated_at = ?
		WHERE id = ?
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		order.TableID,
		order.PromoID,
		order.Status,
		order.Subtotal,
		order.DiscountAmount,
		order.Total,
		order.Notes,
		order.UpdatedAt,
		order.ID,
	)

	return err
}

func (r *orderRepository) AddItem(ctx context.Context, item *entity.OrderItem) error {
	item.ID = uuid.New().String()
	item.CreatedAt = time.Now()
	item.UpdatedAt = item.CreatedAt
	item.Subtotal = item.Price * int64(item.Quantity)

	query := `
		INSERT INTO order_items (id, order_id, product_id, quantity, price, subtotal, notes, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		item.ID,
		item.OrderID,
		item.ProductID,
		item.Quantity,
		item.Price,
		item.Subtotal,
		item.Notes,
		item.CreatedAt,
		item.UpdatedAt,
	)

	return err
}

func (r *orderRepository) UpdateItem(ctx context.Context, item *entity.OrderItem) error {
	item.UpdatedAt = time.Now()

	query := `
		UPDATE order_items
		SET quantity = ?, notes = ?, subtotal = ?, updated_at = ?
		WHERE id = ?
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		item.Quantity,
		item.Notes,
		item.Subtotal,
		item.UpdatedAt,
		item.ID,
	)

	return err
}

func (r *orderRepository) DeleteItem(ctx context.Context, itemID string) error {
	query := `DELETE FROM order_items WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, itemID)
	return err
}

func (r *orderRepository) FindItemByID(ctx context.Context, itemID string) (*entity.OrderItem, error) {
	query := `
		SELECT id, order_id, product_id, quantity, price, subtotal, notes, created_at, updated_at
		FROM order_items
		WHERE id = ?
	`

	var item entity.OrderItem
	var notes sql.NullString

	err := r.db.QueryRowContext(ctx, query, itemID).Scan(
		&item.ID,
		&item.OrderID,
		&item.ProductID,
		&item.Quantity,
		&item.Price,
		&item.Subtotal,
		&notes,
		&item.CreatedAt,
		&item.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	if notes.Valid {
		item.Notes = notes.String
	}

	return &item, nil
}

func (r *orderRepository) RecalculateTotal(ctx context.Context, orderID string) error {
	query := `
		UPDATE orders SET
			subtotal   = (SELECT COALESCE(SUM(subtotal), 0) FROM order_items WHERE order_id = ?),
			total      = (SELECT COALESCE(SUM(subtotal), 0) FROM order_items WHERE order_id = ?) - discount_amount,
			updated_at = NOW()
		WHERE id = ?
	`

	_, err := r.db.ExecContext(ctx, query, orderID, orderID, orderID)
	return err
}
