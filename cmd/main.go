package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
	_ "github.com/go-sql-driver/mysql"
	"github.com/gorilla/mux"
	"github.com/mohammadrezaKariSi/ToDoProject/internal/infrastructure/persistence"
	"github.com/mohammadrezaKariSi/ToDoProject/internal/infrastructure/storage"
	"github.com/mohammadrezaKariSi/ToDoProject/internal/infrastructure/stream"
	"github.com/mohammadrezaKariSi/ToDoProject/internal/interface/http/handler"
	"github.com/mohammadrezaKariSi/ToDoProject/internal/usecase"
	"github.com/redis/go-redis/v9"
)

func main() {
	// Database configuration
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "3306")
	dbUser := getEnv("DB_USER", "root")
	dbPassword := getEnv("DB_PASSWORD", "password")
	dbName := getEnv("DB_NAME", "tododb")

	// Redis configuration
	redisHost := getEnv("REDIS_HOST", "localhost")
	redisPort := getEnv("REDIS_PORT", "6379")

	// S3/LocalStack configuration
	s3Endpoint := getEnv("S3_ENDPOINT", "http://localhost:4566")
	s3Region := getEnv("S3_REGION", "us-east-1")
	s3Bucket := getEnv("S3_BUCKET", "todo-files")

	// Connect to MySQL with retry
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true", dbUser, dbPassword, dbHost, dbPort, dbName)
	db, err := connectWithRetry(dsn, 10, 3*time.Second)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	log.Println("Successfully connected to MySQL")

	// Connect to Redis
	redisClient := redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf("%s:%s", redisHost, redisPort),
	})
	defer redisClient.Close()

	ctx := context.Background()
	if err := redisClient.Ping(ctx).Err(); err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	log.Println("Successfully connected to Redis")

	// Setup S3 client (LocalStack)
	sess, err := session.NewSession(&aws.Config{
		Region:           aws.String(s3Region),
		Endpoint:         aws.String(s3Endpoint),
		S3ForcePathStyle: aws.Bool(true),
		Credentials:      credentials.NewStaticCredentials("test", "test", ""),
	})
	if err != nil {
		log.Fatalf("Failed to create S3 session: %v", err)
	}
	s3Client := s3.New(sess)

	// Create bucket if it doesn't exist
	if err := createBucketIfNotExists(s3Client, s3Bucket); err != nil {
		log.Printf("Warning: Failed to create S3 bucket: %v", err)
	}

	// Initialize infrastructure layer
	todoRepo := persistence.NewMySQLTodoRepository(db)
	fileStorage := storage.NewS3FileStorage(s3Client, s3Bucket)
	eventPublisher := stream.NewRedisEventPublisher(redisClient, "todo-events")

	// Initialize use cases
	fileUploadUseCase := usecase.NewFileUploadUseCase(fileStorage)
	createTodoUseCase := usecase.NewCreateTodoUseCase(todoRepo, eventPublisher)

	// Initialize HTTP handlers
	uploadHandler := handler.NewUploadHandler(fileUploadUseCase)
	todoHandler := handler.NewTodoHandler(createTodoUseCase)

	// Setup HTTP router
	router := mux.NewRouter()
	router.HandleFunc("/upload", uploadHandler.HandleUpload).Methods("POST")
	router.HandleFunc("/todo", todoHandler.HandleCreateTodo).Methods("POST")
	router.HandleFunc("/list", todoHandler.HandleGetListTodos).Methods("GET")

	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}).Methods("GET")

	// Start HTTP server
	port := getEnv("PORT", "8080")
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", port),
		Handler: router,
	}

	// Graceful shutdown
	go func() {
		log.Printf("Starting server on port %s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func connectWithRetry(dsn string, maxRetries int, delay time.Duration) (*sql.DB, error) {
	var db *sql.DB
	var err error

	for i := 0; i < maxRetries; i++ {
		db, err = sql.Open("mysql", dsn)
		if err != nil {
			log.Printf("Failed to open database connection (attempt %d/%d): %v", i+1, maxRetries, err)
			time.Sleep(delay)
			continue
		}

		err = db.Ping()
		if err == nil {
			return db, nil
		}

		log.Printf("Failed to ping database (attempt %d/%d): %v", i+1, maxRetries, err)
		db.Close()
		time.Sleep(delay)
	}

	return nil, fmt.Errorf("failed to connect to database after %d attempts: %v", maxRetries, err)
}

func createBucketIfNotExists(s3Client *s3.S3, bucket string) error {
	_, err := s3Client.HeadBucket(&s3.HeadBucketInput{
		Bucket: aws.String(bucket),
	})
	if err == nil {
		return nil
	}

	_, err = s3Client.CreateBucket(&s3.CreateBucketInput{
		Bucket: aws.String(bucket),
	})
	return err
}
