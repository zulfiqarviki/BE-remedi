package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zulfiqarviki/BE-remedi/internal/model"
)

type StoreRepository struct {
	pool *pgxpool.Pool
}

func NewStoreRepository(pool *pgxpool.Pool) *StoreRepository {
	return &StoreRepository{pool: pool}
}

func (r *StoreRepository) GetAllProducts(ctx context.Context) ([]model.Product, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, name, price, stock, created_at FROM products ORDER BY id`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products := make([]model.Product, 0)
	for rows.Next() {
		var p model.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Price, &p.Stock, &p.CreatedAt); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, rows.Err()
}

func (r *StoreRepository) GetOrderByID(ctx context.Context, id int) (model.Order, error) {
	var o model.Order
	err := r.pool.QueryRow(ctx,
		`SELECT id, product_id, quantity, total_price, created_at FROM orders WHERE id = $1`,
		id,
	).Scan(&o.ID, &o.ProductID, &o.Quantity, &o.TotalPrice, &o.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Order{}, model.ErrNotFound
		}
		return model.Order{}, err
	}
	return o, nil
}

func (r *StoreRepository) CreateOrder(ctx context.Context, productID, quantity int) (model.Order, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return model.Order{}, err
	}
	defer tx.Rollback(ctx)

	var price, stock int
	err = tx.QueryRow(ctx,
		`SELECT price, stock FROM products WHERE id = $1 FOR UPDATE`,
		productID,
	).Scan(&price, &stock)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Order{}, model.ErrNotFound
		}
		return model.Order{}, err
	}

	if stock < quantity {
		return model.Order{}, model.ErrInsufficientStock
	}

	_, err = tx.Exec(ctx,
		`UPDATE products SET stock = stock - $1 WHERE id = $2`,
		quantity, productID,
	)
	if err != nil {
		return model.Order{}, err
	}

	totalPrice := price * quantity
	var order model.Order
	err = tx.QueryRow(ctx,
		`INSERT INTO orders (product_id, quantity, total_price) VALUES ($1, $2, $3) RETURNING id, product_id, quantity, total_price, created_at`,
		productID, quantity, totalPrice,
	).Scan(&order.ID, &order.ProductID, &order.Quantity, &order.TotalPrice, &order.CreatedAt)
	if err != nil {
		return model.Order{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return model.Order{}, err
	}
	return order, nil
}
