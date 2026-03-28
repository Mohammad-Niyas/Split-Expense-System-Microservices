package main

import (
	"log"
	"net"

	"split-expense-system/group-service/internal/db"
	"split-expense-system/group-service/internal/endpoint"
	"split-expense-system/group-service/internal/model"
	"split-expense-system/group-service/internal/service"
	grpcTransport "split-expense-system/group-service/internal/transport/grpc"
	pb "split-expense-system/proto"

	"google.golang.org/grpc"
)

func main() {
	db.Init()
	db.DB.AutoMigrate(&model.Group{}, &model.GroupMember{})

	svc := service.NewService()

	endpoints := endpoint.Endpoints{
		CreateGroup: endpoint.MakeCreateGroupEndpoint(svc),
		AddMember:   endpoint.MakeAddMemberEndpoint(svc),
		ListMembers: endpoint.MakeListMembersEndpoint(svc),
		GetGroup:    endpoint.MakeGetGroupEndpoint(svc),
	}

	grpcServer := grpcTransport.NewGRPCServer(endpoints)

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal(err)
	}

	server := grpc.NewServer()
	pb.RegisterGroupServiceServer(server, grpcServer)

	log.Println("Group Service running on :50051")
	server.Serve(lis)
}
