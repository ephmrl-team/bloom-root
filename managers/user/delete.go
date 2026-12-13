package user

import "context"

func (u *UserManager) Delete(ctx context.Context) error {
	_, err := u.userClient.Delete(ctx)
	return err
}
