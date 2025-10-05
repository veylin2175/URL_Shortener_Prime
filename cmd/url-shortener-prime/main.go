package main

import (
	"URL_Shortener_Prime/internal/config"
	"URL_Shortener_Prime/internal/http-server/handlers/analytics"
	"URL_Shortener_Prime/internal/http-server/handlers/redirect"
	"URL_Shortener_Prime/internal/http-server/handlers/url/save"
	"URL_Shortener_Prime/internal/http-server/middleware/mwlogger"
	"URL_Shortener_Prime/internal/lib/logger/sl"
	"URL_Shortener_Prime/internal/metrics"
	"URL_Shortener_Prime/internal/storage/postgres"
	"URL_Shortener_Prime/internal/storage/redisClient"
	"errors"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	_ "net/http/pprof"
)

const (
	envLocal = "local"
	envDev   = "dev"
	envProd  = "prod"
)

func main() {
	cfg := config.MustLoad()

	log := setupLogger(cfg.Env)

	log.Info("Starting url-shortener prime", slog.String("env", cfg.Env))
	log.Debug("debug messages are enabled")

	storage, err := postgres.InitDB(&cfg.Database)
	if err != nil {
		log.Error("failed to init storage", sl.Err(err))
		os.Exit(1)
	}

	redis, err := redisClient.InitRedis(&cfg.Redis)
	if err != nil {
		log.Error("failed to init redis", sl.Err(err))
		os.Exit(1)
	}

	m := metrics.New()

	router := chi.NewRouter()

	router.Use(middleware.RequestID)
	router.Use(middleware.Logger)
	router.Use(mwlogger.New(log))
	router.Use(middleware.Recoverer)
	router.Use(middleware.URLFormat)
	router.Use(m.Middleware)

	router.Handle("/*", http.FileServer(http.Dir("./static")))

	router.Handle("/metrics", metrics.Handler())

	router.Post("/shorten", save.New(log, storage, redis))
	router.Get("/s/{short_url}", redirect.New(log, storage, redis))
	router.Get("/analytics/{short_url}", analytics.New(log, storage))

	log.Info("starting server", slog.String("address", cfg.HTTPServer.Address))

	srv := &http.Server{
		Addr:         cfg.HTTPServer.Address,
		Handler:      router,
		ReadTimeout:  cfg.HTTPServer.Timeout,
		WriteTimeout: cfg.HTTPServer.Timeout,
		IdleTimeout:  cfg.HTTPServer.IdleTimeout,
	}

	go func() {
		if err = srv.ListenAndServe(); err != nil && !errors.Is(http.ErrServerClosed, err) {
			log.Error("failed to start server", sl.Err(err))
		}
	}()

	go func() {
		log.Info("starting pprof server", slog.String("address", "0.0.0.0:6060"))
		if err = http.ListenAndServe("0.0.0.0:6060", nil); err != nil {
			log.Error("pprof server error", sl.Err(err))
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)

	sign := <-stop

	log.Info("server stopped", slog.String("signal", sign.String()))

	if err = storage.Close(); err != nil {
		log.Error("failed to close database", slog.String("error", err.Error()))
	}

	log.Info("postgres connection closed")

	if err = redis.Close(); err != nil {
		log.Error("failed to close redis", sl.Err(err))
	}

	log.Info("redis connection closed")
}

func setupLogger(env string) *slog.Logger {
	var log *slog.Logger

	switch env {
	case envLocal:
		log = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	case envDev:
		log = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	case envProd:
		log = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	}

	return log
}
