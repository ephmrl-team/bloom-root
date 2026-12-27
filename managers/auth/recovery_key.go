package auth

import (
	"context"

	"github.com/ephmrl-team/bloom-root/api/auth"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/slipe-fun/skid-v4/pkg/identity"
)

func (a *AuthManager) BeginRecoveryKeyRotation(ctx context.Context) (*domain.RecoveryKeyRotationBeginResponse, error) {
	return a.authClient.BeginRecoveryKeyRotation(ctx)
}

func (a *AuthManager) RotateRecoveryKey(
	ctx context.Context,
	user *identity.User,
	secretKeys *identity.SecretKeys,
	oldLookupID, newLookupID, challenge string,
	encryptedMasterKey *identity.EncryptedMasterKey,
) (*domain.SuccessResponse, error) {
	req, err := auth.NewRecoveryKeyRotationRequest(
		user,
		secretKeys,
		oldLookupID,
		newLookupID,
		challenge,
		encryptedMasterKey,
	)
	if err != nil {
		return nil, err
	}

	return a.authClient.RotateRecoveryKey(ctx, req)
}
