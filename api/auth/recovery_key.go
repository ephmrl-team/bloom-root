package auth

import (
	"context"

	"github.com/ephmrl-team/bloom-root/api"
	"github.com/ephmrl-team/bloom-root/domain"
)

func (a *AuthClient) BeginRecoveryKeyRotation(ctx context.Context) (*domain.RecoveryKeyRotationBeginResponse, error) {
	return api.Send[struct{}, domain.RecoveryKeyRotationBeginResponse](
		ctx,
		a.client,
		"POST",
		"/auth/recovery-key/begin",
		nil,
	)
}

func (a *AuthClient) RotateRecoveryKey(ctx context.Context, req *domain.RecoveryKeyRotationRequest) (*domain.SuccessResponse, error) {
	return api.Send[domain.RecoveryKeyRotationRequest, domain.SuccessResponse](
		ctx,
		a.client,
		"POST",
		"/auth/recovery-key/rotate",
		req,
	)
}
