package auth

import "github.com/ephmrl-team/bloom-root/client/core"

type AuthClient struct {
	runtime *core.Runtime
}

func NewAuthClient(runtime *core.Runtime) *AuthClient {
	return &AuthClient{runtime: runtime}
}
