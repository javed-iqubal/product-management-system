package server

import (
	"context"

	"github.com/javed-iqubal/product-management-system/internal/models"
	pb "github.com/javed-iqubal/product-management-system/inventorypb"
	"gorm.io/gorm"
)

type InventoryServer struct {
	pb.UnimplementedInventoryServiceServer
	DB *gorm.DB
}

func NewInventoryServer(db *gorm.DB) *InventoryServer {
	return &InventoryServer{DB: db}
}

func (s *InventoryServer) CheckStock(ctx context.Context, req *pb.CheckStockRequest) (*pb.CheckStockResponse, error) {

	var inv models.Inventory

	s.DB.Where("product_id=?", req.ProductId).First(&inv)

	return &pb.CheckStockResponse{
		Available: inv.Quantity > 0,
		Quantity:  int32(inv.Quantity),
	}, nil
}

func (s *InventoryServer) ReserveStock(ctx context.Context, req *pb.ReserveStockRequest) (*pb.ReserveStockResponse, error) {

	var inv models.Inventory

	s.DB.Where("product_id=?", req.ProductId).First(&inv)

	if inv.Quantity < int(req.Quantity) {
		return &pb.ReserveStockResponse{
			Success: false,
			Message: "Insufficient stock",
		}, nil
	}

	inv.Quantity -= int(req.Quantity)
	s.DB.Save(&inv)

	return &pb.ReserveStockResponse{
		Success: true,
		Message: "Stock reserved",
	}, nil
}

func (s *InventoryServer) UpdateStock(ctx context.Context, req *pb.UpdateStockRequest) (*pb.UpdateStockResponse, error) {

	var inv models.Inventory

	s.DB.Where("product_id=?", req.ProductId).First(&inv)

	if inv.ID == 0 {
		inv.ProductID = uint(req.ProductId)
		inv.Quantity = int(req.Quantity)
		s.DB.Create(&inv)
	} else {
		inv.Quantity = int(req.Quantity)
		s.DB.Save(&inv)
	}

	return &pb.UpdateStockResponse{
		Success: true,
	}, nil
}
