package main

import (
	"log"
	"net"

	"split-expense-system/auth-service/internal/db"
	"split-expense-system/auth-service/internal/endpoint"
	"split-expense-system/auth-service/internal/model"
	"split-expense-system/auth-service/internal/service"
	grpcTransport "split-expense-system/auth-service/internal/transport/grpc"
	pb "split-expense-system/proto"

	"google.golang.org/grpc"
)

func main() {
	db.Init()
	db.DB.AutoMigrate(&model.User{})

	svc := service.NewService()

	endpoints := endpoint.Endpoints{
		Signup: endpoint.MakeSignupEndpoint(svc),
		Login:  endpoint.MakeLoginEndpoint(svc),
	}

	grpcServer := grpcTransport.NewGRPCServer(endpoints)

	lis, err := net.Listen("tcp", ":50050")
	if err != nil {
		log.Fatal(err)
	}

	server := grpc.NewServer()
	pb.RegisterAuthServiceServer(server, grpcServer)

	log.Println("Auth Service running on :50050")
	server.Serve(lis)
}
