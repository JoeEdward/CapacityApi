package transport

import (
	"CapacityApp/ent"
	"context"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

type Server struct {
	Router *mux.Router
	DB     *ent.Client
	Port   string
	Redis  *redis.Client
}

func setupRouter() *mux.Router {
	return mux.NewRouter()
}

func setupRedis() *redis.Client {
	db, _ := strconv.Atoi(os.Getenv("REDIS_DB"))

	return redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", os.Getenv("REDIS_HOST"), os.Getenv("REDIS_PORT")),
		Password: os.Getenv("REDIS_PASSWORD"), // no password
		DB:       db,                          // use default DB
		Protocol: 2,
	})
}

func MakeServer() *Server {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file:", err)
	}
	dbUser := os.Getenv("DB_USER")
	dbPass := os.Getenv("DB_PASS")
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbName := os.Getenv("DB_NAME")

	connectionString := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=True", dbUser, dbPass, dbHost, dbPort, dbName)
	client, err := ent.Open("mysql", connectionString)
	if err != nil {
		log.Fatalf("failed opening connection to mysql: %v", err)
	}
	// Can ignore close error as application would die anyway
	defer func(client *ent.Client) {
		_ = client.Close()
	}(client)

	if err := client.Schema.Create(context.Background()); err != nil {
		log.Fatalf("failed creating schema resources: %v", err)
	}

	r := setupRedis()

	port := os.Getenv("PORT")
	if port == "" {
		port = "80"
	}

	return &Server{
		Router: setupRouter(),
		DB:     client,
		Port:   port,
		Redis:  r,
	}
}
