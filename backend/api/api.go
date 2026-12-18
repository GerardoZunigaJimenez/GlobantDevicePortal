package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"GlobantDevicePortal/internal/config"
	"GlobantDevicePortal/internal/handler"
	"GlobantDevicePortal/internal/loader"
	"GlobantDevicePortal/internal/service"
	"GlobantDevicePortal/internal/storage"
)

const (
	defaultAddr            = ":8080"
	defaultSeedDir         = "../seed"
	defaultShutdownTimeout = 5 * time.Second
)

type App struct {
	httpHandler     http.Handler
	calendarHandler handler.ParticipantCalendarHandler
}

func NewApp() (*App, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}

	seedData, err := loader.LoadSeed(defaultSeedDir)
	if err != nil {
		return nil, fmt.Errorf("load seed data: %w", err)
	}

	repo := storage.NewSeedStore(seedData)
	calendarSvc := service.NewParticipantCalendar(repo)
	calendarHdl := handler.NewParticipantCalendarHandler(calendarSvc, cfg.AsOf)

	return &App{
		httpHandler:     newRouter(nil, calendarHdl),
		calendarHandler: calendarHdl,
	}, nil
}

func (a *App) Handler() http.Handler {
	return a.httpHandler
}

func (a *App) CalendarHandler() handler.ParticipantCalendarHandler {
	return a.calendarHandler
}

func Serve(addr string) error {
	if addr == "" {
		addr = defaultAddr
	}

	app, err := NewApp()
	if err != nil {
		return fmt.Errorf("init api: %w", err)
	}

	srv := &http.Server{
		Addr:    addr,
		Handler: app.Handler(),
	}

	errCh := make(chan error, 1)
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	fmt.Println("Golang Backend Running, Waiting for Requests on port", addr)
	select {
	case err := <-errCh:
		return err
	case <-quit:
		ctx, cancel := context.WithTimeout(context.Background(), defaultShutdownTimeout)
		defer cancel()
		return srv.Shutdown(ctx)
	}
}
