package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vanchaooo/go-marketplace/internal/config"
	"github.com/vanchaooo/go-marketplace/internal/handler"
	"github.com/vanchaooo/go-marketplace/internal/repository"
	"github.com/vanchaooo/go-marketplace/internal/service"
	"github.com/vanchaooo/go-marketplace/internal/auth"
)

func main() {
	// Конфиг
	config, err := config.Load()
	if err != nil {
		log.Fatalf("Config: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, config.DatabaseURL)
	if err != nil {
		log.Fatalf("database: не удалось создать пул подключений: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("database: не удалось подключиться к PostgreSQL: %v", err)
	}



	// Маршрутизатор
	userRepository := repository.NewUserRepository(pool)
	userService := service.NewUserService(userRepository)
	userHandler := handler.NewUserHandler(userService)

	productRepository := repository.NewProductRepository(pool)
	productService := service.NewProductService(productRepository)
	productHandler := handler.NewProductHandler(productService)

	walletRepository := repository.NewWalletRepository(pool)
	walletService := service.NewWalletService(walletRepository, userRepository)
	walletHandler := handler.NewWalletHandler(walletService)

	cartRepository := repository.NewCartRepository(pool)
	cartService := service.NewCartService(userRepository, productRepository, cartRepository)
	cartHandler := handler.NewCartHandler(cartService)

	tokenManager := auth.NewTokenManager(config.JWTSecret, 15*time.Minute)
	refreshRepository := repository.NewRefreshTokenRepository(pool)
	authService := service.NewAuthService(userRepository, walletRepository, refreshRepository, tokenManager, 30*24*time.Hour)
	authHandler := handler.NewAuthHandler(authService)

	orderRepository := repository.NewOrderRepository(pool)
	orderService := service.NewOrderService(userRepository, orderRepository)
	orderHandler := handler.NewOrderHandler(orderService)


	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/v1/auth/register", authHandler.Register)
	mux.HandleFunc("POST /api/v1/auth/login", authHandler.Login)
	mux.HandleFunc("POST /api/v1/auth/refresh", authHandler.Refresh)
	mux.HandleFunc("POST /api/v1/auth/logout", authHandler.Logout)

	mux.HandleFunc("GET /api/v1/users/{user_id}", userHandler.GetUser)
	mux.HandleFunc("PATCH /api/v1/users/{user_id}", userHandler.RenameUser)
	mux.HandleFunc("DELETE /api/v1/users/{user_id}", userHandler.DeleteUser)

	mux.HandleFunc("GET /health", handler.Health)
	mux.HandleFunc("POST /api/v1/products", productHandler.CreateProduct)
	mux.HandleFunc("GET /api/v1/products", productHandler.GetAllProducts)
	mux.HandleFunc("GET /api/v1/products/{product_id}", productHandler.GetProduct)
	mux.HandleFunc("PUT /api/v1/products/{product_id}", productHandler.UpdateProduct)
	mux.HandleFunc("DELETE /api/v1/products/{product_id}", productHandler.DeleteProduct)

	mux.HandleFunc("GET /api/v1/wallets/{user_id}", walletHandler.GetWallet)
	mux.HandleFunc("POST /api/v1/wallets/{user_id}/topup", walletHandler.TopUp)
	mux.HandleFunc("POST /api/v1/wallets/{user_id}/withdraw", walletHandler.Withdraw)

	mux.HandleFunc("GET /api/v1/carts/{user_id}", cartHandler.GetCart)
	mux.HandleFunc("POST /api/v1/carts/{user_id}/items", cartHandler.AddItem)
	mux.HandleFunc("PATCH /api/v1/carts/{user_id}/items/{product_id}", cartHandler.ChangeQuantity)
	mux.HandleFunc("DELETE /api/v1/carts/{user_id}/items/{product_id}", cartHandler.DeleteItem)

	mux.HandleFunc("POST /api/v1/orders/{user_id}", orderHandler.OrderAllItems)
	mux.HandleFunc("POST /api/v1/orders/{user_id}/items/{product_id}", orderHandler.OrderItem)
	mux.HandleFunc("GET /api/v1/orders/{user_id}", orderHandler.GetAllOrders)
	mux.HandleFunc("GET /api/v1/orders/{user_id}/{order_id}", orderHandler.GetOrder)
	mux.HandleFunc("POST /api/v1/orders/{user_id}/cancel/{order_id}", orderHandler.CancelOrder)


	// Сервер
	server := &http.Server{
		Addr:    config.HTTPAddr,
		Handler: mux,
	}

	log.Printf("listening on %s", config.HTTPAddr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server: %v", err)
	}
}