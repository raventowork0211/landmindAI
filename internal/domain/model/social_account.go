package model

type SocialAccount struct {
	Id          string `json:"id"`
	UserId      string `json:"user_id"`
	Platform    string `json:"platform"`
	AccessToken string `json:"access_token"`
	PageId      string `json:"page_id"`
}
