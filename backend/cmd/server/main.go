package main

import (
	"context"
	"log"
	"net"
	"net/http"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "tempconv-grpc/backend/proto"
)

// Implementación del servicio gRPC
type server struct {
	pb.UnimplementedTempConvServer
}

func (s *server) C2F(ctx context.Context, req *pb.C2FRequest) (*pb.C2FResponse, error) {
	f := req.Celsius*9.0/5.0 + 32.0
	return &pb.C2FResponse{Fahrenheit: f}, nil
}

func (s *server) F2C(ctx context.Context, req *pb.F2CRequest) (*pb.F2CResponse, error) {
	c := (req.Fahrenheit - 32.0) * 5.0 / 9.0
	return &pb.F2CResponse{Celsius: c}, nil
}

// Middleware CORS (permite llamadas desde el frontend)
func withCORS(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		// Responder preflight
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		h.ServeHTTP(w, r)
	})
}

func startGRPC() {
	lis, err := net.Listen("tcp", ":9090")
	if err != nil {
		log.Fatalf("no se pudo escuchar :9090: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterTempConvServer(grpcServer, &server{})

	log.Println("gRPC server escuchando en :9090")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("error sirviendo gRPC: %v", err)
	}
}

func startHTTPGateway() {
	ctx := context.Background()
	mux := runtime.NewServeMux()

	// El gateway se conecta al servidor gRPC local
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	err := pb.RegisterTempConvHandlerFromEndpoint(ctx, mux, "localhost:9090", opts)
	if err != nil {
		log.Fatalf("no se pudo registrar gateway: %v", err)
	}

	log.Println("HTTP gateway escuchando en :8080")
	if err := http.ListenAndServe(":8080", withCORS(mux)); err != nil {
		log.Fatalf("error sirviendo HTTP: %v", err)
	}
}

func main() {
	// Arrancar gRPC en una goroutine
	go startGRPC()

	// Arrancar HTTP gateway (bloquea aquí)
	startHTTPGateway()
}
