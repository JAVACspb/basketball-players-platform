package app

import (
	"log"
	"net"
	"net/http"

	"backend/api/gen"
	"backend/config"
	v1 "backend/internal/controller/http/v1"
	"backend/internal/metrics"
	"backend/internal/usecase"
	"backend/internal/usecase/repo"
	"backend/pkg/postgres"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	oapi_middleware "github.com/oapi-codegen/nethttp-middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func Run() {
	config, err := config.NewConfig()
	if err != nil {
		log.Fatal(err)
	}

	swagger, err := gen.GetSwagger()
	if err != nil {
		log.Fatalf("Error loading swagger spec: %s", err)
	}
	swagger.Servers = nil

	pg, err := postgres.New(config.PostgresURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pg.Close()
	r := chi.NewRouter()
	repo := repo.NewPlayerRepo(pg)
	player := usecase.NewPlayerUsecase(repo)
	serversImpl := v1.NewPlayersServerImpl(player)

	server := gen.NewStrictHandler(serversImpl, []gen.StrictMiddlewareFunc{})

	corsHandler := cors.Handler(cors.Options{
		AllowedOrigins:   []string{"https://*", "http://*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300,
	})
	r.Use(corsHandler)
	r.Use(oapi_middleware.OapiRequestValidator(swagger))
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(metrics.HTTPMetricsMiddleware())

	gen.HandlerFromMux(server, r)
	s := &http.Server{
		Handler: r,
		Addr:    net.JoinHostPort(config.HTTP.Host, config.HTTP.Port),
	}

	go func() {
		mr := chi.NewMux()
		mr.Use(corsHandler)
		mr.Use(middleware.Logger)
		mr.Handle("/metrics", promhttp.Handler())

		ms := &http.Server{
			Handler: mr,
			Addr:    net.JoinHostPort(config.Metrics.Host, config.Metrics.Port),
		}
		log.Printf("Metrics server started on port %s", config.Metrics.Port)
		log.Fatal(ms.ListenAndServe())
	}()

	log.Printf("Server started on port %s", config.HTTP.Port)

	log.Fatal(s.ListenAndServe())
}
