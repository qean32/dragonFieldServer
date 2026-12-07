package repository

import (
	"errors"
	"fmt"
)

var (
	// Общие
	ErrReqNil            = errors.New("request is nil")
	ErrNotFound          = errors.New("not found")
	ErrAlreadyExists     = errors.New("already exists")
	ErrForbidden         = errors.New("forbidden")
	ErrUnauthorized      = errors.New("unauthorized")
	ErrInvalidPagination = errors.New("invalid pagination")
	ErrRequired          = errors.New("required")

	// Card
	ErrNoAttr               = errors.New("attributes are required")
	ErrTagsNotFound         = errors.New("some tags not found")
	ErrRelatedNotFound      = errors.New("some related cards not found")
	ErrSelfRelated          = errors.New("card cannot be related to itself")
	ErrAttributesConvert    = errors.New("failed to convert attributes")
	ErrRelatedDepthExceeded = errors.New("related depth exceeded")
	ErrTotalOverflow        = errors.New("total exceeds int32")

	// Category / SubCategory
	ErrCategoryHasChildren = errors.New("category has subcategories")
	ErrSubCategoryInUse    = errors.New("subcategory is in use")

	// RefreshToken
	ErrRefreshTokenAlreadyRevoked = errors.New("refresh token already revoked")
	ErrRefreshTokenRevokeFailed   = errors.New("refresh token revoke failed")
	ErrRefreshTokenCreateFailed   = errors.New("refresh token create failed")
	ErrFileStorageNotConfigured   = errors.New("file storage is not configured")
)

func Requiredf(field string) error {
	return fmt.Errorf("%s is required", field)
}

func NotFoundf(format string, args ...any) error {
	return fmt.Errorf(format+": %w", append(args, ErrNotFound)...)
}

func AlreadyExistsf(format string, args ...any) error {
	return fmt.Errorf(format+": %w", append(args, ErrAlreadyExists)...)
}

func Forbiddenf(format string, args ...any) error {
	return fmt.Errorf(format+": %w", append(args, ErrForbidden)...)
}

func Unauthorizedf(format string, args ...any) error {
	return fmt.Errorf(format+": %w", append(args, ErrUnauthorized)...)
}

func Wrap(err error, format string, args ...any) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf(format+": %w", append(args, err)...)
}
