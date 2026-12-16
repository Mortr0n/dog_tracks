package main

import (
	"context"
	"dog_tracks/handler"
	"dog_tracks/repository"
	"dog_tracks/route"
	"dog_tracks/service"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		fmt.Println("Error loading .env:", err)
		return
	}

	port := os.Getenv("PORT")

	connString := os.Getenv("CONNECTION_STRING")

	ctx := context.Background()
	pool, err := InitPool(ctx, connString)
	if err != nil {
		fmt.Printf("error initializing the db pool: %v", err)
		return
	}
	defer pool.Close()

	dogRepository := repository.NewDogPostgreSQLPGXRepository(pool)
	// dogRepository := repository.NewDogRepositoryFake()
	dogService := service.NewDogService(dogRepository)
	dogHandler := handler.NewDogHandler(dogService)

	trainingSessionRepository := repository.NewTrainingSessionPostgreSQLPGXRepository(pool)
	// trainingRepository := repository.NewTrainingSessionRepositoryFake()
	trainingService := service.NewTrainingSessionService(trainingSessionRepository)
	th := handler.NewTrainingSessionHandler(trainingService)

	trainingTypeRepository := repository.NewTrainingTypePGXRepository(pool)
	// trainingTypeRepository := repository.NewTrainingTypeRepositoryFake()
	trainingTypeService := service.NewTrainingTypeService(trainingTypeRepository)
	trainingTypeHandler := handler.NewTrainingTypeHandler(trainingTypeService)

	routes := route.NewRoute(dogHandler, th, trainingTypeHandler)
	routes.RegisterRoutes()

	server := &http.Server{Addr: port}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	defer signal.Stop(stop)

	serverErr := make(chan error, 1)
	go func() {
		serverErr <- server.ListenAndServe()
	}()

	fmt.Println("Server starting on port " + port)

	select {
	case <-stop:
		fmt.Println("shutting down...")
	case err := <-serverErr:
		fmt.Println("server stopped: ", err)
		return
	}

	if err := server.Shutdown(context.Background()); err != nil {
		fmt.Println("Error shutting down server:", err)
	}
}

func InitPool(ctx context.Context, connString string) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, err
	}

	config.MaxConns = 5
	config.MinConns = 0
	config.MaxConnIdleTime = 30 * time.Minute
	config.MaxConnLifetime = 1 * time.Hour
	config.HealthCheckPeriod = 1 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}

	return pool, nil
}
