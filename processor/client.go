package processor

import (
	"errors"
	"os"

	openai "github.com/sashabaranov/go-openai"
)

func newClientFromEnv() (*openai.Client, error) {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		return nil, errors.New("OPENAI_API_KEY is not set")
	}

	return openai.NewClient(apiKey), nil
}
