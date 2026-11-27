package app

import (
	"net/http"
	"net/http/pprof"
	"time"
)

func newPprofServer() *http.Server {
	mux := http.NewServeMux()

	// Главная страница профилирования.
	mux.HandleFunc("GET /debug/pprof/", pprof.Index)

	// Профиль CPU.
	mux.HandleFunc("GET /debug/pprof/profile", pprof.Profile)

	// Информация о запущенной программе.
	mux.HandleFunc("GET /debug/pprof/cmdline", pprof.Cmdline)

	// Поиск функций.
	mux.HandleFunc("GET /debug/pprof/symbol", pprof.Symbol)

	// Трассировка выполнения.
	mux.HandleFunc("GET /debug/pprof/trace", pprof.Trace)

	return &http.Server{
		Addr:              "127.0.0.1:6060",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
}
