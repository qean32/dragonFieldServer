package service

import (
	"fmt"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func returnError(err error) error {
	return status.Error(codes.Unknown, fmt.Sprintf("%v", err))
}
