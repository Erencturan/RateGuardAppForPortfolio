package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rateguard/rateguard/internal/config"
	"github.com/rateguard/rateguard/internal/limiter"
	"github.com/rateguard/rateguard/internal/middleware"
)

func main() {
	configPath := getEnv("CONFIG_PATH", "config.yaml")
	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	store := limiter.NewStore(&cfg.Limits, cfg.LimiterType())
	router := setupRouter(cfg, store)

	readTimeout := cfg.Server.ReadTimeout
	writeTimeout := cfg.Server.WriteTimeout
	if readTimeout == 0 {
		readTimeout = 10 * time.Second
	}
	if writeTimeout == 0 {
		writeTimeout = 10 * time.Second
	}
	port := cfg.Port()
	if p := getEnv("PORT", ""); p != "" {
		if n, err := strconv.Atoi(p); err == nil && n > 0 {
			port = n
		}
	}
	srv := &http.Server{
		Addr:         addr(port),
		Handler:      router,
		ReadTimeout:  readTimeout,
		WriteTimeout: writeTimeout,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()

	// Hot reload: watch config and reload on change (simple poll for portability)
	go runConfigReload(cfg, store)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("shutdown: %v", err)
	}
	log.Println("bye")
}

func setupRouter(cfg *config.Config, store *limiter.Store) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())

	// Metrics (no rate limit)
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// Config reload (no rate limit; in production you'd protect this)
	r.POST("/reload", func(c *gin.Context) {
		if err := cfg.Reload(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		cfg.Access(func(cfg *config.Config) {
			store.Reconfigure(&cfg.Limits, cfg.LimiterType())
		})
		c.JSON(http.StatusOK, gin.H{"status": "reloaded"})
	})

	// All other routes go through rate limiter
	api := r.Group("/")
	api.Use(middleware.RateLimit(store))
	{
		api.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "ok"})
		})
		api.GET("/", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"service": "RateGuard", "version": "1.0"})
		})
	}

	return r
}

func runConfigReload(cfg *config.Config, store *limiter.Store) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		if err := cfg.Reload(); err != nil {
			log.Printf("config reload: %v", err)
			continue
		}
		cfg.Access(func(c *config.Config) {
			store.Reconfigure(&c.Limits, c.LimiterType())
		})
		log.Println("config reloaded")
	}
}

func addr(port int) string {
	if port <= 0 {
		port = 8080
	}
	return ":" + strconv.Itoa(port)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
