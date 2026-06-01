package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	_ "github.com/sudankdk/rider/cmd/docs"
	"github.com/sudankdk/rider/services/auth"
	"github.com/sudankdk/rider/services/driver"
	"github.com/sudankdk/rider/services/ride"
	"github.com/sudankdk/rider/services/rider"
	"github.com/sudankdk/rider/services/vehicle"
	"github.com/sudankdk/rider/shared/db"
	"github.com/sudankdk/rider/shared/middleware"
	httpSwagger "github.com/swaggo/http-swagger"
)

// @title Rider Backend API
// @version 1.0
// @description This is the backend API for the Rider app, providing endpoints for drivers, riders, rides, and vehicles.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @version 1.0
// @description This is a sample server for a ride-sharing application.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html
func main() {

	ctx := context.Background()
	connStr := os.Getenv("DB_URL")
	if connStr == "" {
		connStr = "postgres://localhost:5432/rider?sslmode=disable"
	}

	pool, err := pgxpool.New(ctx, connStr)
	if err != nil {
		log.Fatalf("failed to connect to db: %v", err)
	}
	defer pool.Close()

	// Initialize Redis client
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}

	// Support full redis:// or rediss:// URLs from env
	opts := &redis.Options{Addr: redisAddr}

	redisClient := redis.NewClient(opts)
	defer redisClient.Close()

	// Test Redis connection
	if err := redisClient.Ping(ctx).Err(); err != nil {
		log.Fatalf("failed to connect to redis: %v", err)
	}

	queries := db.New(pool)

	// Initialize services
	authService := auth.NewAuthService(queries)
	authHandler := auth.NewAuthHandler(authService)

	driverService := driver.NewDriverService(queries, redisClient, pool)
	driverHandler := driver.NewDriverHandler(driverService)

	rideService := ride.NewRideService(queries, redisClient)
	rideHandler := ride.NewRideHandler(rideService)

	riderService := rider.NewRiderService(queries, redisClient, rideService)
	riderHandler := rider.NewRiderHandler(riderService)

	vehicleService := vehicle.NewVehicleService(queries)
	vehicleHandler := vehicle.NewVehicleHandler(vehicleService)

	r := chi.NewRouter()
	r.Get("/swagger/*", httpSwagger.WrapHandler)

	// Public routes
	auth.RegisterAuthRoutes(r, authHandler)
	ride.RegisterRideRoutes(r, rideHandler)

	// Protected routes (require valid JWT)
	r.Group(func(r chi.Router) {
		r.Use(middleware.AuthMiddleware())
		driver.RegisterDriverRoutes(r, driverHandler)
		rider.RegisterRiderRoutes(r, riderHandler)
		vehicle.RegisterVehicleRoutes(r, vehicleHandler)
	})

	srv := &http.Server{
		Addr:         ":8080",
		Handler:      r,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  2 * time.Minute,
	}

	fmt.Println("Rider is running on :8080")
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}
