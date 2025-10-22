package main

import (
	"context"
	"echo-app/handlers"
	"log"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/redis/go-redis/v9"
)

func setupRedis() *redis.Client {
	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
	})
	ctx := context.Background()
	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		log.Printf("Redis connection failed: %v", err)
		return nil
	}

	log.Println("Connected to Redis successfully")
	return rdb
}

func main() {
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	redisClient := setupRedis()

	h := handlers.NewHandlers(redisClient)

	e.GET("/health", h.HealthCheck)
	e.POST("/tasks", h.CreateTask)
	e.GET("/tasks/:id", h.GetTask)
	e.GET("/tasks", h.GetAllTasks)
	e.PATCH("/tasks/:id", h.UpdateTask)

	log.Println(" Starting Simple Echo Server on :8080")
	log.Fatal(e.Start(":8080"))
}
