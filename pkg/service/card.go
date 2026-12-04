package service

import (
	"context"

	"google.golang.org/protobuf/types/known/emptypb"

	cardv1 "dragonfieldserver/pkg/api/cardv1"
	"dragonfieldserver/pkg/repository"
)

type CardServer struct {
	cardv1.UnimplementedCardServiceServer
	repo repository.CardRepository
}

func NewCardServer(repo repository.CardRepository) *CardServer {
	return &CardServer{repo: repo}
}

func (s *CardServer) CreateCard(ctx context.Context, req *cardv1.CreateCardRequest) (*cardv1.Card, error) {
	return s.repo.CreateCard(ctx, req)
}

func (s *CardServer) GetCard(ctx context.Context, req *cardv1.GetCardRequest) (*cardv1.Card, error) {
	return s.repo.GetCard(ctx, req)
}

func (s *CardServer) GetCards(ctx context.Context, req *cardv1.GetCardsRequest) (*cardv1.GetCardsResponse, error) {
	return s.repo.GetCards(ctx, req)
}

func (s *CardServer) UpdateCard(ctx context.Context, req *cardv1.UpdateCardRequest) (*cardv1.Card, error) {
	return s.repo.UpdateCard(ctx, req)
}

func (s *CardServer) DeleteCard(ctx context.Context, req *cardv1.DeleteCardRequest) (*emptypb.Empty, error) {
	return s.repo.DeleteCard(ctx, req)
}
