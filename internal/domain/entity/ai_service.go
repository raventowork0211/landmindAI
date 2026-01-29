package entity

import "context"

type AIPromptRequest struct {
	Images [][]byte
	Text   string
}

// Interface định nghĩa hành động, không định nghĩa cách làm
type AIService interface {
	GenerateMarketingContent(ctx context.Context, req AIPromptRequest) (string, error)
}
