package main

import (
	api "dragonfieldserver/pkg/api"
	"dragonfieldserver/pkg/repository"
	"dragonfieldserver/pkg/service"
	"log"
	"net"

	"google.golang.org/grpc"
)

func main() {
	// 1. Открываем соединение с базой
	db, err := repository.Open()
	if err != nil {
		log.Fatalf("не удалось открыть базу: %v", err)
	}

	// 2. Создаём репозиторий
	itemRepo := repository.NewItemRepository(db)

	// 3. Создаём сервис, передавая ему репозиторий
	srv := service.NewGRPCServer(itemRepo)

	// 4. Регистрируем и запускаем gRPC-сервер
	s := grpc.NewServer()
	api.RegisterItemServiceServer(s, srv)

	l, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal(err)
	}

	log.Println("сервер запущен на :8080")
	if err := s.Serve(l); err != nil {
		log.Fatal(err)
	}
}
