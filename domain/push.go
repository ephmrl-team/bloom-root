package domain

type RegisterPushTokenRequest struct {
	Token       string `json:"token"`
	Platform    string `json:"platform"`
	Environment string `json:"environment"`
}

type UnregisterPushTokenRequest struct {
	Token string `json:"token"`
}

type PushTokenResponse struct {
	Success bool `json:"success"`
}
