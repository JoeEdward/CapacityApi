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

	rdb := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", os.Getenv("REDIS_HOST"), os.Getenv("REDIS_PORT")),
		Password: os.Getenv("REDIS_PASSWORD"), // no password
		DB:       db,                          // use default DB
		Protocol: 2,
	})

	// Build Token Index
	indexes, err := rdb.Do(context.Background(), "FT._LIST").StringSlice()
	if err != nil {
		panic(fmt.Errorf("failed to list redis indexes: %w", err))
	}

	// Check if our index is in the slice
	exists := false
	for _, idx := range indexes {
		if idx == "idx:tokens" {
			exists = true
			break
		}
	}

	// Only create it if it doesn't exist
	if !exists {
		_, err := rdb.FTCreate(
			context.Background(),
			"idx:tokens",
			&redis.FTCreateOptions{
				OnJSON: true,
				Prefix: []interface{}{"token:"},
			},
			&redis.FieldSchema{
				FieldName: "$.token",
				As:        "token",
				FieldType: redis.SearchFieldTypeText,
			},
			&redis.FieldSchema{
				FieldName: "$.expiry",
				As:        "expiry",
				FieldType: redis.SearchFieldTypeText,
			},
		).Result()

		if err != nil {
			panic(err)
		}
	}

	return rdb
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
