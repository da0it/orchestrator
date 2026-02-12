// cmd/server/main.go
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"orchestrator/internal/clients"
	"orchestrator/internal/handlers"
	"orchestrator/internal/services"
	"orchestrator/pkg/config"
)

func main() {
	// Загрузка конфигурации
	cfg := config.Load()

	// Инициализация клиентов
	transcriptionClient := clients.NewTranscriptionClient(cfg.TranscriptionServiceURL)
	routingClient := clients.NewRoutingClient(cfg.RoutingServiceURL)
	entityClient := clients.NewEntityClient(cfg.EntityServiceURL)
	ticketClient := clients.NewTicketClient(cfg.TicketServiceURL)

	log.Println("✓ All clients initialized")

	// Инициализация оркестратора
	orchestrator := services.NewOrchestratorService(
		transcriptionClient,
		routingClient,
		entityClient,
		ticketClient,
	)

	log.Println("✓ Orchestrator service initialized")

	// Инициализация handler
	processHandler := handlers.NewProcessHandler(orchestrator)

	// Настройка роутера
	router := setupRouter(processHandler)

	// Запуск сервера
	addr := ":" + cfg.ServerPort
	log.Printf("Starting Orchestrator on http://0.0.0.0%s", addr)
	log.Printf("Ready to process calls!")

	// Graceful shutdown
	srv := &http.Server{
		Addr:    addr,
		Handler: router,
	}

	// Запуск сервера в горутине
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Ожидание сигнала завершения
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exited")
}

func setupRouter(h *handlers.ProcessHandler) *gin.Engine {
	// Production mode
	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.DebugMode)
	}

	router := gin.Default()

	// Middleware
	router.Use(gin.Recovery())
	router.Use(corsMiddleware())
	router.Use(requestIDMiddleware())

	// Limit upload size (500 MB)
	router.MaxMultipartMemory = 500 << 20

	// Routes
	router.GET("/", h.Root)
	router.GET("/health", h.Health)

	api := router.Group("/api/v1")
	{
		api.POST("/process-call", h.ProcessCall)
	}

	return router
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

func requestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = generateRequestID()
		}

		c.Set("request_id", requestID)
		c.Writer.Header().Set("X-Request-ID", requestID)
		c.Next()
	}
}

func generateRequestID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}