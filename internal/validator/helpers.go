package validator

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func NilRequestError() error {
	return status.Error(codes.InvalidArgument, "request is nil")
}

func RequireString(value, fieldName string, err error) error {
	if value == "" {
		return status.Error(codes.InvalidArgument, err.Error())
	}
	return nil
}
