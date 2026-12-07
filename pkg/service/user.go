package service

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	user "dragonfieldserver/gen/api/user"
	authpkg "dragonfieldserver/pkg/auth"
	"dragonfieldserver/pkg/model"
	"dragonfieldserver/pkg/repository"
)

type UserServer struct {
	user.UnimplementedUserServiceServer
	repo repository.UserRepository
}

func NewUserServer(repo repository.UserRepository) *UserServer {
	return &UserServer{repo: repo}
}

func (s *UserServer) UpdateUser(ctx context.Context, req *user.UpdateUserRequest) (*user.PublicUser, error) {
	userID, err := authpkg.UserIdFromContext(ctx)
	if err != nil {
		return nil, err
	}

	if req == nil {
		req = &user.UpdateUserRequest{}
	}

	if req.Name == nil && req.Bio == nil {
		u, err := s.repo.GetUser(ctx, userID)
		if err != nil {
			return nil, mapUserError(err)
		}
		return userToPublicProto(u), nil
	}

	u, err := s.repo.UpdateUser(ctx, userID, req.Name, req.Bio)
	if err != nil {
		return nil, mapUserError(err)
	}
	return userToPublicProto(u), nil
}

func (s *UserServer) GetUser(ctx context.Context, req *user.GetUserRequest) (*user.PublicUser, error) {
	if req == nil || req.GetId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}

	u, err := s.repo.GetUser(ctx, int(req.GetId()))
	if err != nil {
		return nil, mapUserError(err)
	}
	return userToPublicProto(u), nil
}

func (s *UserServer) GetUsers(ctx context.Context, req *user.GetUsersRequest) (*user.GetUsersResponse, error) {
	if req == nil {
		req = &user.GetUsersRequest{}
	}

	rows, total, err := s.repo.GetUsers(ctx, req)
	if err != nil {
		return nil, mapUserError(err)
	}

	out := make([]*user.PublicUser, 0, len(rows))
	for i := range rows {
		out = append(out, userToPublicProto(&rows[i]))
	}

	return &user.GetUsersResponse{
		Data:  out,
		Total: int32(total),
	}, nil
}

func mapUserError(err error) error {
	if err == nil {
		return nil
	}
	if st, ok := status.FromError(err); ok && st.Code() != codes.Unknown {
		return err
	}

	switch {
	case errors.Is(err, repository.ErrNotFound):
		return status.Error(codes.NotFound, "user not found")
	case errors.Is(err, repository.ErrAlreadyExists):
		return status.Error(codes.AlreadyExists, "email already taken")
	case errors.Is(err, repository.ErrRequired),
		errors.Is(err, repository.ErrReqNil):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, repository.ErrUnauthorized):
		return status.Error(codes.Unauthenticated, err.Error())
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "request canceled")
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "deadline exceeded")
	default:
		return status.Error(codes.Internal, "internal error")
	}
}

func userToProto(m *model.User) *user.User {
	if m == nil {
		return nil
	}
	out := &user.User{
		Id:    int32(m.Id),
		Name:  m.Name,
		Email: m.Email,
		Bio:   m.Bio,
	}
	if m.Role != "" {
		out.Role = m.Role
	}
	return out
}

func userToPublicProto(m *model.User) *user.PublicUser {
	if m == nil {
		return nil
	}
	return &user.PublicUser{
		Id:   int32(m.Id),
		Name: m.Name,
		Bio:  m.Bio,
	}
}
