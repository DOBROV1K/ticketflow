package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"

	"github.com/DOBROV1K/ticketflow/catalog/config"
	server "github.com/DOBROV1K/ticketflow/catalog/internal/api/catalog_service_api"

	"github.com/DOBROV1K/ticketflow/catalog/internal/pb/catalog_api"
	"github.com/go-chi/chi/v5"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	httpSwagger "github.com/swaggo/http-swagger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func AppRun(api server.CatalogServiceAPI, cfg config.ServerConfig) {
	grpcAddr := fmt.Sprintf(":%d", cfg.GRPCPort)
	httpAddr := fmt.Sprintf(":%d", cfg.HTTPPort)
	endpoint := fmt.Sprintf("127.0.0.1:%d", cfg.GRPCPort)

	go func() {
		if err := runGRPCServer(api, grpcAddr); err != nil {
			panic(fmt.Errorf("failed to run gRPC server: %v", err))
		}
	}()

	if err := runGatewayServer(httpAddr, endpoint); err != nil {
		panic(fmt.Errorf("failed to run gateway server: %v", err))
	}
}

func runGRPCServer(api server.CatalogServiceAPI, addr string) error {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}

	s := grpc.NewServer()
	catalog_api.RegisterCatalogServiceServer(s, &api)

	slog.Info("gRPC server listening", "addr", addr)
	return s.Serve(lis)
}

func runGatewayServer(addr, grpcEndpoint string) error {
	ctx := context.Background()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	swaggerPath := os.Getenv("swaggerPath")
	if _, err := os.Stat(swaggerPath); os.IsNotExist(err) {
		panic(fmt.Errorf("swagger file not found: %s", swaggerPath))
	}

	r := chi.NewRouter()
	r.Get("/swagger.json", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, swaggerPath)
	})

	r.Get("/docs/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger.json"),
	))

	mux := runtime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}

	err := catalog_api.RegisterCatalogServiceHandlerFromEndpoint(ctx, mux, grpcEndpoint, opts)
	if err != nil {
		panic(err)
	}

	r.Mount("/", mux)

	slog.Info("gRPC-Gateway server listening", "addr", addr)
	return http.ListenAndServe(addr, r)
}
