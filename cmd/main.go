package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/example/gotaskhub/internal/handler"
	"github.com/example/gotaskhub/internal/repository"
	"github.com/example/gotaskhub/internal/service"
)

// @title GoTaskHub API
// @version 1.0
// @description Task management API with JWT, PostgreSQL, Redis, and Swagger docs.
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	app := gin.Default()

	app.GET("/health", handler.Health)

	// Configuração do banco
	dbHost := os.Getenv("DB_HOST")
	if dbHost == "" {
		dbHost = "localhost"
	}
	dbPort := os.Getenv("DB_PORT")
	if dbPort == "" {
		dbPort = "5432"
	}
	dbUser := os.Getenv("DB_USER")
	if dbUser == "" {
		dbUser = "postgres"
	}
	dbPass := os.Getenv("DB_PASSWORD")
	if dbPass == "" {
		dbPass = "postgres"
	}
	dbName := os.Getenv("DB_NAME")
	if dbName == "" {
		dbName = "gotaskhub"
	}
	dbSSL := os.Getenv("DB_SSLMODE")
	if dbSSL == "" {
		dbSSL = "disable"
	}

	dsn := repository.BuildDSN(dbHost, dbPort, dbUser, dbPass, dbName, dbSSL)
	db, err := repository.NewPostgres(dsn)
	if err != nil {
		log.Printf("[warn] DB not available, using memory repo: %v", err)
	}

	// Redis
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}
	redisPass := os.Getenv("REDIS_PASSWORD")
	redisDB := 0
	cache := (*service.TaskCache)(nil)
	redisClient := repository.NewRedisClient(redisAddr, redisPass, redisDB)
	if err := repository.PingRedis(redisClient); err == nil {
		cache = service.NewTaskCache(redisClient)
		log.Printf("[info] Redis cache enabled")
	} else {
		log.Printf("[warn] Redis not available: %v", err)
	}

	// Repositórios
	var userRepo service.UserRepository
	var taskRepo service.TaskRepository
	if err == nil {
		userRepo = repository.NewUserRepoGorm(db)
		taskRepo = repository.NewTaskRepoGorm(db)
		// Auto-migrate
		db.AutoMigrate(&service.User{}, &service.Task{})
	} else {
		userRepo = repository.NewUserRepoMem()
		taskRepo = repository.NewTaskRepoMem()
	}

	// Serviços
	authSvc := service.NewAuthService(userRepo)
	taskSvc := service.NewTaskService(taskRepo, cache)

	v1 := app.Group("/v1")
	{
		auth := handler.NewAuthHandler()
		v1.POST("/auth/signup", func(c *gin.Context) {
			var in map[string]string
			if err := c.ShouldBindJSON(&in); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			err := authSvc.Signup(in["email"], in["password"])
			if err != nil {
				c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
				return
			}
			c.Status(http.StatusCreated)
		})
		v1.POST("/auth/login", func(c *gin.Context) {
			var in map[string]string
			if err := c.ShouldBindJSON(&in); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			token, userID, err := authSvc.Login(in["email"], in["password"])
			if err != nil {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
				return
			}
			c.JSON(http.StatusOK, gin.H{"access_token": token, "user_id": userID})
		})

		// Rotas protegidas por JWT
		secured := v1.Group("/")
		secured.Use(handler.AuthRequired())
		{
			task := handler.NewTaskHandler()
			secured.GET("tasks", func(c *gin.Context) {
				userID := c.GetUint("user_id")
				items, _ := taskSvc.List(userID)
				c.JSON(http.StatusOK, items)
			})
			secured.POST("tasks", func(c *gin.Context) {
				userID := c.GetUint("user_id")
				var in map[string]interface{}
				_ = c.ShouldBindJSON(&in)
				t := &service.Task{UserID: userID, Title: in["title"].(string), Description: in["description"].(string)}
				_ = taskSvc.Create(t)
				c.JSON(http.StatusCreated, t)
			})
			// PUT e DELETE omitidos para foco
		}
	}

	// Swagger docs
	app.GET("/docs/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	log.Printf("listening on :8080")
	if err := http.ListenAndServe(":8080", app); err != nil {
		log.Fatal(err)
	}
}
