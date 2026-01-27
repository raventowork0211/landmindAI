package model

import "time"

type PostOutput struct {
	Id              string    `json:"id"`
	PropertyId      string    `json:"property_id"`
	SocialAccountId string    `json:"social_account_id"`
	ContentText     string    `json:"context_text"`
	Status          string    `json:"status"`
	PlatformPostId  string    `json:"platorm_post_id"`
	ScheduledAt     time.Time `json:"scheduled_at"`
}
