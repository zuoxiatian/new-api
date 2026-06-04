package common

import (
	"testing"

	commonutil "github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/dto"
)

func TestExtractUserInputLogContentStoresFullOpenAIRequest(t *testing.T) {
	maxTokens := uint(0)
	stream := false
	req := &dto.GeneralOpenAIRequest{
		Model: "gpt-test",
		Messages: []dto.Message{
			{
				Role:    "system",
				Content: "system prompt",
			},
			{
				Role: "user",
				Content: []dto.MediaContent{
					{Type: dto.ContentTypeText, Text: "hello"},
					{Type: dto.ContentTypeImageURL, ImageUrl: map[string]any{"url": "https://example.com/a.png", "detail": "low"}},
				},
				Name: commonutil.GetPointer("alice"),
			},
		},
		Stream:    &stream,
		MaxTokens: &maxTokens,
		User:      []byte(`"client-user-1"`),
	}

	got := ExtractUserInputLogContent(req)
	if got == "" {
		t.Fatal("expected non-empty serialized request")
	}

	var stored map[string]any
	if err := commonutil.Unmarshal([]byte(got), &stored); err != nil {
		t.Fatalf("expected valid JSON, got %q: %v", got, err)
	}

	if stored["model"] != "gpt-test" {
		t.Fatalf("expected model to be preserved, got %#v", stored["model"])
	}
	if stored["max_tokens"] != float64(0) {
		t.Fatalf("expected explicit max_tokens=0 to be preserved, got %#v", stored["max_tokens"])
	}
	if stored["stream"] != false {
		t.Fatalf("expected explicit stream=false to be preserved, got %#v", stored["stream"])
	}

	messages, ok := stored["messages"].([]any)
	if !ok || len(messages) != 2 {
		t.Fatalf("expected two full messages, got %#v", stored["messages"])
	}
	systemMessage, ok := messages[0].(map[string]any)
	if !ok || systemMessage["role"] != "system" || systemMessage["content"] != "system prompt" {
		t.Fatalf("expected system message to be preserved, got %#v", messages[0])
	}
	userMessage, ok := messages[1].(map[string]any)
	if !ok || userMessage["role"] != "user" || userMessage["name"] != "alice" {
		t.Fatalf("expected user message metadata to be preserved, got %#v", messages[1])
	}
	content, ok := userMessage["content"].([]any)
	if !ok || len(content) != 2 {
		t.Fatalf("expected structured user content array to be preserved, got %#v", userMessage["content"])
	}
}
