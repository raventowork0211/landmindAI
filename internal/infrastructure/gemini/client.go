package gemini

import (
	"context"

	"github.com/raventowork0211/landmindAI/internal/domain/entity"
	"google.golang.org/genai"
)

type GeminiClient struct {
	Client *genai.Client
}

func NewGeminiClient(client *genai.Client) *GeminiClient {
	return &GeminiClient{
		Client: client,
	}
}

func (g *GeminiClient) GenerateMarketingContent(ctx context.Context, req entity.AIPromptRequest) (string, error) {
	// var imageData

	model := client.GenerativeModel("gemini-3.0-flash-preview")
	prompt := []genai.Part{
		genai.Text("Bạn là chuyên gia marketing bất động sản. Hãy xem các bức ảnh này và viết một caption Facebook thật thu hút, nhấn mạnh vào thiết kế nội thất và ánh sáng."),
		genai.ImageData("jpeg", ""), // Ảnh 1
		genai.ImageData("jpeg", ""), // Ảnh 2
	}
	result, err := g.Client.Models.GenerateContent(
		ctx,
		prompt...,
	)
	if err != nil {
		return "", err
	}
	return result.Text(), nil
}
