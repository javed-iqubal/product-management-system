package client

import (
	"context"
	"time"

	pb "github.com/javed-iqubal/product-management-system/inventorypb"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type InventoryClient struct {
	Client pb.InventoryServiceClient
}

func NewInventoryClient() *InventoryClient {

	conn, _ := grpc.NewClient(
		"localhost:50051",
		grpc.WithTransportCredentials(
			insecure.NewCredentials(),
		),
	)

	client := pb.NewInventoryServiceClient(conn)

	return &InventoryClient{
		Client: client,
	}
}

func (i *InventoryClient) Check(productID uint) (bool, int32) {

	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	res, _ := i.Client.CheckStock(ctx,
		&pb.CheckStockRequest{
			ProductId: uint32(productID),
		},
	)

	return res.Available, res.Quantity
}
