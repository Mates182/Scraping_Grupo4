package requests

type Request struct {
	Username     string `json:"username"`
	MaxFollowers int    `json:"max_followers"`
}
