package main

import (
	"log"
	"net"

	"github.com/javed-iqubal/product-management-system/internal/grpc/server"
	"github.com/javed-iqubal/product-management-system/internal/models"
	"github.com/javed-iqubal/product-management-system/pkg/config"
	"github.com/javed-iqubal/product-management-system/pkg/database"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	pb "github.com/javed-iqubal/product-management-system/inventorypb"
)

func main() {

	cfg := config.Load()

	db := database.Connect(cfg)

	db.AutoMigrate(&models.Inventory{})

	lis, err := net.Listen("tcp", ":"+cfg.GrpcPort)
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()

	pb.RegisterInventoryServiceServer(
		grpcServer,
		server.NewInventoryServer(db),
	)

	// ENABLE REFLECTION
	reflection.Register(grpcServer)
	// Reflection should be enable only in Dev/Test env
	/* if cfg.Env != "prod" {
		reflection.Register(grpcServer)
	} */

	log.Println("gRPC server running on :" + cfg.GrpcPort)

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatal(err)
	}
}
