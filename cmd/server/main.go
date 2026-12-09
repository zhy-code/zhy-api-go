package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"zhy-api/internal/config"
	"zhy-api/internal/httpserver"
	"zhy-api/internal/repository/amap"
	"zhy-api/internal/repository/poetry"
	subdb "zhy-api/internal/repository/subscription"
	usersub "zhy-api/internal/service/subscription"
)

func main() {
	configPath := flag.String("config", "", "path to config.json; default is config.json beside the binary, then in the working directory")
	flag.Parse()

	path, err := config.Resolve(*configPath)
	if err != nil {
		slog.Error("find config", "err", err)
		os.Exit(1)
	}
	cfg, err := config.Load(path)
	if err != nil {
		slog.Error("load config", "err", err, "path", path)
		os.Exit(1)
	}
	log := config.NewLogger(cfg.LogLevel)

	deps := httpserver.Deps{Config: cfg}
	if db := openMySQL(log, "poetry", cfg.PoetryDB); db != nil {
		defer db.Close()
		deps.Words = poetry.NewWords(db)
	}
	subDB := openMySQL(log, "subscription", cfg.SubscriptionDB)
	amapDB := openMySQL(log, "amap", cfg.AmapDB)
	if subDB != nil {
		defer subDB.Close()
	}
	if amapDB != nil {
		defer amapDB.Close()
	}
	if amapDB != nil {
		cities := amap.NewCities(amapDB)
		deps.Areas = cities
		if subDB != nil {
			deps.Subs = &usersub.Service{Store: subdb.NewStore(subDB), Cities: cities}
		}
	} else if subDB != nil {
		deps.Subs = &usersub.Service{Store: subdb.NewStore(subDB), Cities: amap.NewCities(nil)}
	}

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           httpserver.New(log, deps),
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Info("listening", "addr", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("listen", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("shutdown", "err", err)
		os.Exit(1)
	}
	log.Info("stopped")
}

func openMySQL(log *slog.Logger, name string, cfg config.MySQL) *sql.DB {
	if !cfg.Enabled() {
		log.Warn("database is not configured", "name", name)
		return nil
	}
	db, err := poetry.Open(context.Background(), cfg)
	if err != nil {
		log.Error("open database", "name", name, "err", err)
		os.Exit(1)
	}
	return db
}
