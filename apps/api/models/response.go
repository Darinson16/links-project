package models

import (
	"context"
)

type SuccessResponse struct {
	Message string         `json:"message"`
	Success bool           `json:"success"`
	Error   *ErrorResponse `json:"error,omitempty"`
	Data    any            `json:"data,omitempty"`
}

type ErrorResponse struct {
	Code    int    `json:"code"`
	Details string `json:"details"`
}

func SendSuccessResponse(ctx context.Context, message string, data any) *SuccessResponse {
	return &SuccessResponse{
		Success: true,
		Message: message,
		Data:    data,
	}
}

func SendErrorResponse(ctx context.Context, status int, message, details string) *SuccessResponse {
	return &SuccessResponse{
		Success: false,
		Message: message,
		Error: &ErrorResponse{
			Code:    status,
			Details: details,
		},
	}
}
