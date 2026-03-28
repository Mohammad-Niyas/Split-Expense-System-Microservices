package main

import (
	"log"
	"net"

	"split-expense-system/expense-service/internal/db"
	"split-expense-system/expense-service/internal/endpoint"
	"split-expense-system/expense-service/internal/model"
	"split-expense-system/expense-service/internal/service"
	grpcTransport "split-expense-system/expense-service/internal/transport/grpc"
	pb "split-expense-system/proto"

	"google.golang.org/grpc"
)

func main() {
	db.Init()
	db.DB.AutoMigrate(&model.Expense{}, &model.Split{}, &model.Balance{})

	conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()
	groupClient := pb.NewGroupServiceClient(conn)

	svc := service.NewService(groupClient)

	endpoints := endpoint.Endpoints{
		AddExpense: endpoint.MakeAddExpenseEndpoint(svc),
		GetBalance: endpoint.MakeGetBalanceEndpoint(svc),
	}

	grpcServer := grpcTransport.NewGRPCServer(endpoints)

	lis, err := net.Listen("tcp", ":50052")
	if err != nil {
		log.Fatal(err)
	}

	server := grpc.NewServer()
	pb.RegisterExpenseServiceServer(server, grpcServer)

	log.Println("Expense Service running on :50052")
	server.Serve(lis)
}
