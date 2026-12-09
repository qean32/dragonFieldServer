package service

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	"dragonfieldserver/gen/api/card"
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
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is nil")
	}

	out, err := s.repo.CreateCard(ctx, req)
	if err != nil {
		return nil, cardError(err)
	}
	if out == nil {
		return nil, status.Error(codes.Internal, "empty card response")
	}
	return out, nil
}

func (s *CardServer) GetCard(ctx context.Context, req *card.GetCardRequest) (*card.Card, error) {
	if req == nil || req.GetId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}

	out, err := s.repo.GetCard(ctx, req)
	if err != nil {
		return nil, cardError(err)
	}
	if out == nil {
		return nil, status.Error(codes.NotFound, "card not found")
	}
	return out, nil
}

func (s *CardServer) GetCards(ctx context.Context, req *card.GetCardsRequest) (*card.GetCardsResponse, error) {
	if req == nil {
		req = &card.GetCardsRequest{}
	}

	out, err := s.repo.GetCards(ctx, req)
	if err != nil {
		return nil, cardError(err)
	}
	if out == nil {
		return nil, status.Error(codes.Internal, "empty cards response")
	}
	return out, nil
}

func (s *CardServer) UpdateCard(ctx context.Context, req *card.UpdateCardRequest) (*card.Card, error) {
	if req == nil || req.GetId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}

	out, err := s.repo.UpdateCard(ctx, req)
	if err != nil {
		return nil, cardError(err)
	}
	if out == nil {
		return nil, status.Error(codes.Internal, "empty card response")
	}
	return out, nil
}

func (s *CardServer) DeleteCard(ctx context.Context, req *card.DeleteCardRequest) (*emptypb.Empty, error) {
	if req == nil || req.GetId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}

	out, err := s.repo.DeleteCard(ctx, req)
	if err != nil {
		return nil, cardError(err)
	}
	if out == nil {
		out = &emptypb.Empty{}
	}
	return out, nil
}

func (s *CardServer) CreateComment(ctx context.Context, req *card.CreateCommentRequest) (*card.Comment, error) {
	if req == nil || req.GetCardId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "card_id required")
	}

	out, err := s.repo.CreateComment(ctx, req)
	if err != nil {
		return nil, cardError(err)
	}
	if out == nil {
		return nil, status.Error(codes.Internal, "empty comment response")
	}
	return out, nil
}

func (s *CardServer) DeleteComment(ctx context.Context, req *card.DeleteCommentRequest) (*emptypb.Empty, error) {
	if req == nil || req.GetId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}

	out, err := s.repo.DeleteComment(ctx, req)
	if err != nil {
		return nil, cardError(err)
	}
	if out == nil {
		out = &emptypb.Empty{}
	}
	return out, nil
}

func cardError(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := status.FromError(err); ok {
		if st, _ := status.FromError(err); st.Code() != codes.Unknown {
			return err
		}
	}

	switch {
	case errors.Is(err, repository.ErrReqNil),
		errors.Is(err, repository.ErrRequired):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, repository.ErrNotFound),
		errors.Is(err, repository.ErrTagsNotFound),
		errors.Is(err, repository.ErrRelatedNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, repository.ErrAlreadyExists):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, repository.ErrSelfRelated):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, repository.ErrUnauthorized):
		return status.Error(codes.Unauthenticated, err.Error())
	case errors.Is(err, repository.ErrFileStorageNotConfigured):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "request canceled")
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "deadline exceeded")
	default:
		return status.Error(codes.Internal, "internal error")
	}
}
