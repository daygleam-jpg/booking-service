package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	httpadapter "applicationDesignTest/internal/adapter/http"
	"applicationDesignTest/internal/repository/postgres"
	"applicationDesignTest/internal/usecase"
)

type App struct {
	db     *sql.DB
	router http.Handler
}

func New() (*App, error) {
	db, err := postgres.NewDB()
	if err != nil {
		return nil, fmt.Errorf("database connection failed: %w", err)
	}

	// JWT
	jwtSecret := os.Getenv("JWT_SECRET")

	tokenService, err := httpadapter.NewTokenService(jwtSecret)
	if err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("JWT configuration failed: %w", err)
	}

	// Hotels
	hotelRepo := postgres.NewHotelRepository(db)
	hotelUC := usecase.NewHotelUseCase(hotelRepo)
	hotelHandler := httpadapter.NewHotelHandler(hotelUC)

	// Rooms
	roomRepo := postgres.NewRoomRepository(db)
	roomUC := usecase.NewRoomUseCase(roomRepo)
	roomHandler := httpadapter.NewRoomHandler(roomUC)

	// Bookings
	bookingRepo := postgres.NewBookingRepository(db)
	bookingUC := usecase.NewBookingUseCase(roomRepo, bookingRepo)
	bookingHandler := httpadapter.NewBookingHandler(bookingUC)

	// Users
	userRepo := postgres.NewUserRepository(db)
	userUC := usecase.NewUserUseCase(userRepo)
	userHandler := httpadapter.NewUserHandler(userUC, tokenService)

	// Admin
	adminUserUC := usecase.NewAdminUserUseCase(userRepo)
	adminUserHandler := httpadapter.NewAdminUserHandler(adminUserUC)

	// Middleware
	authMiddleware := httpadapter.NewAuthMiddleware(
		tokenService,
		userUC,
	)

	// Router
	router := httpadapter.NewRouter(
		hotelHandler,
		roomHandler,
		bookingHandler,
		userHandler,
		adminUserHandler,
		authMiddleware,
	)

	return &App{
		db:     db,
		router: router,
	}, nil
}

func (a *App) Run() error {
	defer a.db.Close()

	// Основной API
	apiServer := &http.Server{
		Addr:              ":8080",
		Handler:           a.router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Отдельный сервер профилирования
	pprofServer := newPprofServer()

	// Обработка Ctrl+C и SIGTERM
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	type serverResult struct {
		name string
		err  error
	}

	serverErrors := make(chan serverResult, 2)

	// Запускаем основной API
	go func() {
		log.Println("API server starting on :8080")

		serverErrors <- serverResult{
			name: "API",
			err:  apiServer.ListenAndServe(),
		}
	}()

	// Запускаем pprof
	go func() {
		log.Println("pprof server starting on 127.0.0.1:6060")

		serverErrors <- serverResult{
			name: "pprof",
			err:  pprofServer.ListenAndServe(),
		}
	}()

	var runErr error

	// Ждём сигнала остановки или ошибки сервера
	select {
	case result := <-serverErrors:
		if !errors.Is(result.err, http.ErrServerClosed) {
			runErr = fmt.Errorf(
				"%s server failed: %w",
				result.name,
				result.err,
			)
		}

	case <-ctx.Done():
		log.Println("Shutdown signal received")
	}

	// Даём серверам до 10 секунд на завершение
	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := apiServer.Shutdown(shutdownCtx); err != nil {
		_ = apiServer.Close()

		if runErr == nil {
			runErr = fmt.Errorf("API shutdown failed: %w", err)
		}
	}

	if err := pprofServer.Shutdown(shutdownCtx); err != nil {
		_ = pprofServer.Close()

		if runErr == nil {
			runErr = fmt.Errorf("pprof shutdown failed: %w", err)
		}
	}

	log.Println("Servers stopped")

	return runErr
}
