package service

import (
	"context"
	"dragonfieldserver/pkg/repository"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func returnError(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := status.FromError(err); ok {
		if s, _ := status.FromError(err); s.Code() != codes.Unknown {
			return err
		}
	}
	switch {
	case errors.Is(err, repository.ErrReqNil),
		errors.Is(err, repository.ErrRequired):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, repository.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, repository.ErrAlreadyExists):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, repository.ErrUnauthorized):
		return status.Error(codes.Unauthenticated, err.Error())
	case errors.Is(err, repository.ErrForbidden):
		return status.Error(codes.PermissionDenied, err.Error())
	case errors.Is(err, repository.ErrRefreshTokenAlreadyRevoked):
		return status.Error(codes.Unauthenticated, err.Error())
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "request canceled")
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "deadline exceeded")
	default:
		return status.Error(codes.Internal, "internal error")
	}
}
