-- +goose Up
    CREATE TABLE orders (
        id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
        user_id BIGINT NOT NULL REFERENCES users(id),
        total BIGINT NOT NULL CHECK (total >= 0),
        status TEXT NOT NULL DEFAULT 'paid',
        created_at TIMESTAMPTZ NOT NULL DEFAULT now()
    );

    CREATE TABLE order_items (
        order_id BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
        product_id BIGINT NOT NULL REFERENCES products(id),
        quantity BIGINT NOT NULL CHECK (quantity > 0),
        price BIGINT NOT NULL CHECK (price >= 0),
        PRIMARY KEY (order_id, product_id)
    );

-- +goose Down
DROP TABLE order_items;
DROP TABLE orders;
