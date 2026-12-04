package main

import (
	api "dragonfieldserver/pkg/api"
	"dragonfieldserver/pkg/service"
	"log"
	"net"

	"google.golang.org/grpc"
)

func main() {
	s := grpc.NewServer()
	srv := &service.GRPCServer{}
	api.RegisterItemServiceServer(s, srv)

	l, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal(err)
	}

	if err := s.Serve(l); err != nil {
		log.Fatal(err)
	}
}
