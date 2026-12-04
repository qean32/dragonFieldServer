package main

import (
	"log"
	"net"

	"google.golang.org/grpc"

	"dragonfieldserver/pkg/api/cardv1"
	"dragonfieldserver/pkg/api/categoryv1"
	"dragonfieldserver/pkg/api/tagv1"
	"dragonfieldserver/pkg/api/userv1"
	"dragonfieldserver/pkg/auth"
	"dragonfieldserver/pkg/repository"
	"dragonfieldserver/pkg/service"
)

func main() {
	// 1. База
	db, err := repository.Open()
	if err != nil {
		log.Fatalf("не удалось открыть базу: %v", err)
	}

	// 2. Репозитории
	cardRepo := repository.NewCardRepository(db)
	tagRepo := repository.NewTagRepository(db)
	userRepo := repository.NewUserRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	refreshRepo := repository.NewRefreshTokenRepository(db)

	// 3. gRPC-серверы (по одному на сервис)
	cardSrv := service.NewCardServer(cardRepo)
	categorySrv := service.NewCategoryServer(categoryRepo)
	tagSrv := service.NewTagServer(tagRepo)
	userSrv := service.NewUserServer(userRepo, refreshRepo)

	// 4. gRPC-сервер с интерсептором
	s := grpc.NewServer(
		grpc.UnaryInterceptor(auth.UnaryAuthInterceptor),
	)

	// 5. Регистрация всех сервисов
	cardv1.RegisterCardServiceServer(s, cardSrv)
	tagv1.RegisterTagServiceServer(s, tagSrv)
	userv1.RegisterUserServiceServer(s, userSrv)
	categoryv1.RegisterCategoryServiceServer(s, categorySrv)

	// 6. Запуск
	l, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal(err)
	}

	log.Println("сервер запущен на :8080")
	if err := s.Serve(l); err != nil {
		log.Fatal(err)
	}
}
