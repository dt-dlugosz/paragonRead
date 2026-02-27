package processor

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	openai "github.com/sashabaranov/go-openai"
)

const (
	defaultOCRModel        = "gpt-5-mini"
	defaultExtractionModel = "gpt-5-mini"
)

func ProcessImage(ctx context.Context, image []byte) (*ReceiptData, error) {
	if len(image) == 0 {
		return nil, errors.New("image is empty")
	}

	client, err := newClientFromEnv()
	if err != nil {
		return nil, err
	}

	markdownResponse, err := imageToMarkdown(ctx, client, image)
	if err != nil {
		return nil, fmt.Errorf("first LLM call failed: %w", err)
	}

	receipt, err := markdownToReceipt(ctx, client, markdownResponse)
	if err != nil {
		return nil, fmt.Errorf("second LLM call failed: %w", err)
	}

	if err := printFormattedJSON(receipt); err != nil {
		return nil, fmt.Errorf("failed to print output: %w", err)
	}

	return receipt, nil
}

func imageToMarkdown(ctx context.Context, client *openai.Client, image []byte) (string, error) {
	dataURL := toDataURL(image)

	req := openai.ChatCompletionRequest{
		Model: defaultOCRModel,
		Messages: []openai.ChatCompletionMessage{
			{
				Role:    openai.ChatMessageRoleSystem,
				Content: systemPromptOCR,
			},
			{
				Role: openai.ChatMessageRoleUser,
				MultiContent: []openai.ChatMessagePart{
					{
						Type: openai.ChatMessagePartTypeText,
						Text: "",
					},
					{
						Type: openai.ChatMessagePartTypeImageURL,
						ImageURL: &openai.ChatMessageImageURL{
							URL: dataURL,
						},
					},
				},
			},
		},
	}

	resp, err := client.CreateChatCompletion(ctx, req)
	if err != nil {
		return "", err
	}
	if len(resp.Choices) == 0 {
		return "", errors.New("no choices returned in first response")
	}

	// Keep markdown exactly as returned by the model.
	markdown := resp.Choices[0].Message.Content
	if markdown == "" {
		return "", errors.New("empty markdown in first response")
	}

	return markdown, nil
}

func markdownToReceipt(ctx context.Context, client *openai.Client, markdown string) (*ReceiptData, error) {
	req := openai.ChatCompletionRequest{
		Model: defaultExtractionModel,
		ResponseFormat: &openai.ChatCompletionResponseFormat{
			Type: openai.ChatCompletionResponseFormatTypeJSONObject,
		},
		Messages: []openai.ChatCompletionMessage{
			{
				Role:    openai.ChatMessageRoleSystem,
				Content: systemPromptExtraction,
			},
			{
				Role:    openai.ChatMessageRoleUser,
				Content: markdown,
			},
		},
	}

	resp, err := client.CreateChatCompletion(ctx, req)
	if err != nil {
		return nil, err
	}
	if len(resp.Choices) == 0 {
		return nil, errors.New("no choices returned in second response")
	}

	rawJSON := strings.TrimSpace(resp.Choices[0].Message.Content)
	if rawJSON == "" {
		return nil, errors.New("empty JSON in second response")
	}

	var result ReceiptData
	if err := json.Unmarshal([]byte(rawJSON), &result); err != nil {
		return nil, fmt.Errorf("invalid JSON response: %w", err)
	}

	return &result, nil
}

func printFormattedJSON(receipt *ReceiptData) error {
	out, err := json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		return err
	}

	fmt.Println(string(out))
	return nil
}

func toDataURL(image []byte) string {
	contentType := http.DetectContentType(image)
	if !strings.HasPrefix(contentType, "image/") {
		contentType = "image/jpeg"
	}

	encoded := base64.StdEncoding.EncodeToString(image)
	return fmt.Sprintf("data:%s;base64,%s", contentType, encoded)
}
