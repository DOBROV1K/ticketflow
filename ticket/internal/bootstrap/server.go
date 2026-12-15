package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strconv"

	"github.com/DOBROV1K/ticketflow/ticket/config"
	"github.com/DOBROV1K/ticketflow/ticket/internal/pb/ticket_api"
	"github.com/go-chi/chi/v5"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	httpSwagger "github.com/swaggo/http-swagger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func AppRun(ctx context.Context, api ticket_api.TicketServiceServer, cfg config.ServerConfig) error {
	grpcListener, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.GRPCPort))
	if err != nil {
		return err
	}
	defer grpcListener.Close()

	httpListener, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.HTTPPort))
	if err != nil {
		return err
	}
	defer httpListener.Close()

	return serve(ctx, api, grpcListener, httpListener)
}

func serve(ctx context.Context, api ticket_api.TicketServiceServer, grpcListener, httpListener net.Listener) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	grpcServer := grpc.NewServer()
	ticket_api.RegisterTicketServiceServer(grpcServer, api)
	defer grpcServer.Stop()

	endpoint := net.JoinHostPort("127.0.0.1", strconv.Itoa(grpcListener.Addr().(*net.TCPAddr).Port))
	router, err := gateway(ctx, endpoint)
	if err != nil {
		return err
	}

	httpServer := &http.Server{Handler: router}
	defer httpServer.Close()

	errs := make(chan error, 2)

	go func() { errs <- grpcServer.Serve(grpcListener) }()
	go func() { errs <- httpServer.Serve(httpListener) }()
	slog.Info("Ticket запущен", "grpc", grpcListener.Addr(), "http", httpListener.Addr())

	select {
	case <-ctx.Done():
		return nil
	case err := <-errs:
		return err
	}
}

func gateway(ctx context.Context, endpoint string) (http.Handler, error) {
	swaggerPath := os.Getenv("swaggerPath")
	if swaggerPath == "" {
		swaggerPath = "./internal/pb/swagger/ticket_api/ticket.swagger.json"
	}

	if _, err := os.Stat(swaggerPath); err != nil {
		return nil, err
	}

	r := chi.NewRouter()
	r.Get("/swagger.json", func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, swaggerPath) })
	r.Get("/docs/*", httpSwagger.Handler(httpSwagger.URL("/swagger.json")))
	mux := runtime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	if err := ticket_api.RegisterTicketServiceHandlerFromEndpoint(ctx, mux, endpoint, opts); err != nil {
		return nil, err
	}

	r.Mount("/", http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		mux.ServeHTTP(w, req)
	}))
	return r, nil
}
