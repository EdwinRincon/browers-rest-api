package dto

// SubscribeRequest is the subscription that a browser creates, in its own format.
type SubscribeRequest struct {
	Endpoint string `json:"endpoint" binding:"required,max=1000"`
	Keys     struct {
		P256dh string `json:"p256dh" binding:"required,max=90"`
		Auth   string `json:"auth" binding:"required,max=30"`
	} `json:"keys" binding:"required"`
}

type UnsubscribeRequest struct {
	Endpoint string `json:"endpoint" binding:"required,max=1000"`
}

type NotificationKeyResponse struct {
	PublicKey string `json:"public_key"`
}
