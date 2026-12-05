package service

import (
	"context"

	"google.golang.org/protobuf/types/known/emptypb"

	card "dragonfieldserver/pkg/api/card"
	"dragonfieldserver/pkg/repository"
)

type CardServer struct {
	card.UnimplementedCardServiceServer
	repo repository.CardRepository
}

func NewCardServer(repo repository.CardRepository) *CardServer {
	return &CardServer{repo: repo}
}

func (s *CardServer) CreateCard(ctx context.Context, req *card.CreateCardRequest) (*card.Card, error) {
	return s.repo.CreateCard(ctx, req)
}

func (s *CardServer) GetCard(ctx context.Context, req *card.GetCardRequest) (*card.Card, error) {
	return s.repo.GetCard(ctx, req)
}

func (s *CardServer) GetCards(ctx context.Context, req *card.GetCardsRequest) (*card.GetCardsResponse, error) {
	return s.repo.GetCards(ctx, req)
}

func (s *CardServer) UpdateCard(ctx context.Context, req *card.UpdateCardRequest) (*card.Card, error) {
	return s.repo.UpdateCard(ctx, req)
}

func (s *CardServer) DeleteCard(ctx context.Context, req *card.DeleteCardRequest) (*emptypb.Empty, error) {
	return s.repo.DeleteCard(ctx, req)
}
