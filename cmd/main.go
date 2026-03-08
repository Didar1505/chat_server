package main

import (
	"fmt"
	"log"
	"net"

	chat "github.com/Didar1505/chat_server/pkg/chat_v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

const grpcPort = 50051

type Server struct{
	chat.UnimplementedChatV1Server
}

func main() {
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", grpcPort))
	if err != nil {
		log.Fatal("Failed to start server:",err)
	}
	
	s := grpc.NewServer()
	reflection.Register(s)
	chat.RegisterChatV1Server(s, &Server{})

	log.Printf("Server started listening")

	if err = s.Serve(lis); err != nil {
		log.Fatal("Failed to serve:", err)
	}
}
