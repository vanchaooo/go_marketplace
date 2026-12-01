package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vanchaooo/go-marketplace/internal/model"
)

var ErrOrderNotFound = errors.New("заказ не найден")
var ErrCartIsEmpty = errors.New("корзина пуста")
var ErrOrderNotCancellable = errors.New("заказ нельзя отменить")

type OrderRepository struct {
	pool *pgxpool.Pool
}

func NewOrderRepository(pool *pgxpool.Pool) *OrderRepository {
	return &OrderRepository{pool: pool}
}

func (r *OrderRepository) Order(ctx context.Context, userID, productID int64) (model.Order, error) {
	return r.checkout(ctx, userID, &productID)
}

func (r *OrderRepository) OrderCart(ctx context.Context, userID int64) (model.Order, error) {
	return r.checkout(ctx, userID, nil)
}

func (r *OrderRepository) checkout(ctx context.Context, userID int64, productID *int64) (model.Order, error) {
	transaction, err := r.pool.Begin(ctx)
	if err != nil {
		return model.Order{}, err
	}
	defer transaction.Rollback(ctx)

	rows, err := transaction.Query(ctx, `
		SELECT p.id, p.name, ci.quantity, p.price
		FROM cart_items ci
		JOIN products p ON p.id = ci.product_id
		WHERE ci.user_id = $1 AND ($2::BIGINT IS NULL OR p.id = $2)
		ORDER BY p.id
		FOR UPDATE OF p
	`, userID, productID)
	if err != nil {
		return model.Order{}, err
	}

	items := []model.OrderItem{}
	var total int64
	for rows.Next() {
		var item model.OrderItem
		if err := rows.Scan(&item.ProductID, &item.Name, &item.Quantity, &item.Price); err != nil {
			rows.Close()
			return model.Order{}, err
		}
		total += item.Price*item.Quantity
		items = append(items, item)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return model.Order{}, err
	}

	if len(items) == 0 {
		if productID != nil {
			return model.Order{}, ErrCartItemNotFound
		}
		return model.Order{}, ErrCartIsEmpty
	}

	for _, item := range items {
		response, err := transaction.Exec(ctx, `
			UPDATE products
			SET stock = stock - $2
			WHERE id = $1 AND stock >= $2
		`, item.ProductID, item.Quantity)
		if err != nil {
			return model.Order{}, err
		}
		if response.RowsAffected() == 0 {
			return model.Order{}, ErrNotEnoughStock
		}
	}

	response, err := transaction.Exec(ctx, `
		UPDATE wallets
		SET balance = balance - $2
		WHERE user_id = $1 AND balance >= $2
	`, userID, total)
	if err != nil {
		return model.Order{}, err
	}
	if response.RowsAffected() == 0 {
		return model.Order{}, ErrInsufficientFunds
	}

	order := model.Order{UserID: userID, Total: total, Status: "paid", Items: items}
	if err := transaction.QueryRow(ctx, `
		INSERT into orders (user_id, total, status)
		VALUES ($1, $2, $3)
		RETURNING id, created_at
	`, userID, total, order.Status).Scan(&order.ID, &order.CreatedAt); err != nil {
		return model.Order{}, err
	}

	for _, item := range items {
		if _, err := transaction.Exec(ctx, `
			INSERT INTO order_items (order_id, product_id, quantity, price)
			VALUES ($1, $2, $3, $4)
		`, order.ID, item.ProductID, item.Quantity, item.Price); err != nil {
			return model.Order{} , err
		}
	}

	if _, err := transaction.Exec(ctx, `
		DELETE from cart_items
		WHERE user_id = $1 AND ($2::BIGINT IS NULL OR product_id = $2)
	`, userID, productID); err != nil {
		return model.Order{}, err
	}

	if err := transaction.Commit(ctx); err != nil {
		return model.Order{}, err
	}
	return order, nil
}

func (r *OrderRepository) Get(ctx context.Context, userID, orderID int64) (model.Order, error) {
	var order model.Order
	if err := r.pool.QueryRow(ctx, `
		SELECT id, user_id, total, status, created_at
		FROM orders
		WHERE user_id = $1 AND id = $2
	`, userID, orderID).Scan(&order.ID, &order.UserID, &order.Total, &order.Status, &order.CreatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Order{}, ErrOrderNotFound
		}
		return model.Order{}, err
	}

	rows, err := r.pool.Query(ctx, `
		SELECT oi.product_id, p.name, oi.quantity, oi.price
		FROM order_items oi
		JOIN products p ON p.id = oi.product_id
		WHERE oi.order_id = $1
		ORDER BY oi.product_id
	`, orderID)
	if err != nil {
		return model.Order{}, err
	}
	defer rows.Close()

	order.Items = []model.OrderItem{}
	for rows.Next() {
		var item model.OrderItem
		if err := rows.Scan(&item.ProductID, &item.Name, &item.Quantity, &item.Price); err != nil {
			return model.Order{}, err
		}
		order.Items = append(order.Items, item)
	}
	if err := rows.Err(); err != nil {
		return model.Order{}, err
	}
	return order, nil
}

func (r *OrderRepository) GetAll(ctx context.Context, userID int64) ([]model.Order, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, total, status, created_at
		FROM orders
		WHERE user_id = $1
		ORDER BY id DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders = []model.Order{}
	for rows.Next() {
		var order model.Order
		if err := rows.Scan(&order.ID, &order.UserID, &order.Total, &order.Status, &order.CreatedAt); err != nil {
			return nil, err
		}
		orders = append(orders, order)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return orders, nil
}

func (r *OrderRepository) Cancel(ctx context.Context, userID, orderID int64) (model.Order, error) {
	transaction, err := r.pool.Begin(ctx)
	if err != nil {
		return model.Order{}, err
	}
	defer transaction.Rollback(ctx)

	var order model.Order
	err = transaction.QueryRow(ctx, `
		UPDATE orders
		SET status = 'cancelled'
		WHERE id = $1 AND user_id = $2 AND status = 'paid'
		RETURNING id, user_id, total, status, created_at
	`, orderID, userID).Scan(&order.ID, &order.UserID, &order.Total, &order.Status, &order.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			var status string
			check := transaction.QueryRow(ctx, `
				SELECT status
				FROM orders
				WHERE id = $1 AND user_id = $2			
			`, orderID, userID).Scan(&status)
			if errors.Is(check, pgx.ErrNoRows) {
				return model.Order{}, ErrOrderNotFound
			}
			if check != nil {
				return model.Order{}, check
			}
			return model.Order{}, ErrOrderNotCancellable
		}
		return model.Order{}, err
	}

	if _, err := transaction.Exec(ctx, `
		UPDATE products p
		SET stock = p.stock + oi.quantity
		FROM order_items oi
		WHERE oi.order_id = $1 AND p.id = oi.product_id
	`, orderID); err != nil {
		return model.Order{}, err
	}

	if _, err := transaction.Exec(ctx, `
		UPDATE wallets
		SET balance = balance + $2
		WHERE user_id = $1
	`, userID, order.Total); err != nil {
		return model.Order{}, err
	}

	if err := transaction.Commit(ctx); err != nil {
		return model.Order{}, err
	}
	return order, nil
}