package service

import (
	"context"
	"errors"
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	user "dragonfieldserver/gen/api/user"
	"dragonfieldserver/pkg/auth"
	"dragonfieldserver/pkg/model"
	"dragonfieldserver/pkg/repository"
)

type UserServer struct {
	user.UnimplementedUserServiceServer
	repo repository.UserRepository
}

func NewUserServer(
	repo repository.UserRepository,
) *UserServer {
	return &UserServer{
		repo: repo,
	}
}

func (s *UserServer) UpdateUser(ctx context.Context, req *user.UpdateUserRequest) (*user.User, error) {
	userID, err := userIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	if req.Name == nil && req.Email == nil && req.Bio == nil {
		u, err := s.repo.GetUser(ctx, userID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return nil, status.Error(codes.NotFound, "user not found")
			}
			return nil, status.Error(codes.Internal, "load user")
		}
		return userToProto(u), nil
	}

	if req.Email != nil && !strings.Contains(req.GetEmail(), "@") {
		return nil, status.Error(codes.InvalidArgument, "invalid email")
	}

	u, err := s.repo.UpdateUser(ctx, userID, req.Name, req.Email, req.Bio)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return nil, status.Error(codes.NotFound, "user not found")
		case errors.Is(err, repository.ErrAlreadyExists):
			return nil, status.Error(codes.AlreadyExists, "email already taken")
		case errors.Is(err, repository.ErrRequired),
			errors.Is(err, repository.ErrReqNil):
			return nil, status.Error(codes.InvalidArgument, err.Error())
		default:
			return nil, status.Error(codes.Internal, "update user")
		}
	}

	return userToProto(u), nil
}

func (s *UserServer) GetUser(ctx context.Context, req *user.GetUserRequest) (*user.PublicUser, error) {
	if req.GetId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}
	u, err := s.repo.GetUser(ctx, int(req.GetId()))
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return nil, status.Error(codes.NotFound, "user not found")
		case errors.Is(err, repository.ErrRequired),
			errors.Is(err, repository.ErrReqNil):
			return nil, status.Error(codes.InvalidArgument, err.Error())
		default:
			return nil, status.Error(codes.Internal, "load user")
		}
	}
	return userToPublicProto(u), nil
}

func (s *UserServer) GetUsers(ctx context.Context, req *user.GetUsersRequest) (*user.GetUsersResponse, error) {
	rows, total, err := s.repo.GetUsers(ctx, req)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrReqNil),
			errors.Is(err, repository.ErrRequired),
			errors.Is(err, repository.ErrInvalidPagination):
			return nil, status.Error(codes.InvalidArgument, err.Error())
		default:
			return nil, status.Error(codes.Internal, "list users")
		}
	}

	out := make([]*user.PublicUser, 0, len(rows))
	for i := range rows {
		out = append(out, userToPublicProto(&rows[i]))
	}

	return &user.GetUsersResponse{
		Users: out,
		Total: int32(total),
	}, nil
}

func userIDFromContext(ctx context.Context) (int, error) {
	v := ctx.Value(auth.UserIdKey)
	if v == nil {
		return 0, status.Error(codes.Unauthenticated, "no user in context")
	}
	id, ok := v.(int)
	if !ok || id == 0 {
		return 0, status.Error(codes.Unauthenticated, "invalid user in context")
	}
	return id, nil
}

func userToProto(m *model.User) *user.User {
	if m == nil {
		return nil
	}
	return &user.User{
		Id:    int32(m.Id),
		Name:  m.Name,
		Email: m.Email,
		Bio:   m.Bio,
	}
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
