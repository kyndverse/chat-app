package auth

import (
	"context"

	"github.com/kyndverse/chat-api/internal/model"
)

type authContextKey string

const authenticatedUserKey authContextKey = "authenticated_user"

func WithAuthenticatedUser(
	ctx context.Context,
	user *model.UserResponse,
) context.Context {
	return context.WithValue(
		ctx,
		authenticatedUserKey,
		user,
	)
}

func GetAuthenticatedUser(
	ctx context.Context,
) (*model.UserResponse, bool) {
	user, ok := ctx.Value(
		authenticatedUserKey,
	).(*model.UserResponse)

	return user, ok
}
