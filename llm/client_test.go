package llm

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/cajoy/hap-sdk-go/config"
)

func TestNewDefaults(t *testing.T) {
	c := New()
	if c.baseURL != "http://localhost:4000" {
		t.Errorf("baseURL = %q, want http://localhost:4000", c.baseURL)
	}
	if c.model != "claude-sonnet" {
		t.Errorf("model = %q, want claude-sonnet", c.model)
	}
	if c.apiKey != "" {
		t.Errorf("apiKey = %q, want empty", c.apiKey)
	}
	if c.client.Timeout != 120*time.Second {
		t.Errorf("timeout = %v, want 120s", c.client.Timeout)
	}
}

func TestNewWithOptions(t *testing.T) {
	c := New(
		WithBaseURL("http://example.com"),
		WithModel("gpt-4"),
		WithAPIKey("sk-test"),
		WithTimeout(30*time.Second),
	)
	if c.baseURL != "http://example.com" {
		t.Errorf("baseURL = %q, want http://example.com", c.baseURL)
	}
	if c.model != "gpt-4" {
		t.Errorf("model = %q, want gpt-4", c.model)
	}
	if c.apiKey != "sk-test" {
		t.Errorf("apiKey = %q, want sk-test", c.apiKey)
	}
	if c.client.Timeout != 30*time.Second {
		t.Errorf("timeout = %v, want 30s", c.client.Timeout)
	}
}

func makeOpenAIResponse(content, model, finishReason string) openAIResponse {
	return openAIResponse{
		Model: model,
		Choices: []openAIChoice{
			{
				Message:      Message{Role: "assistant", Content: content},
				FinishReason: finishReason,
			},
		},
		Usage: Usage{
			PromptTokens:     10,
			CompletionTokens: 20,
			TotalTokens:      30,
		},
	}
}

func TestComplete(t *testing.T) {
	var gotReq openAIRequest
	var gotAuth string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		body, _ := io.ReadAll(r.Body)
		json.Unmarshal(body, &gotReq)

		resp := makeOpenAIResponse("Hello!", "claude-sonnet", "stop")
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	c := New(WithBaseURL(srv.URL), WithAPIKey("sk-test"))
	resp, err := c.Complete(context.Background(), Request{
		Messages: []Message{
			{Role: "system", Content: "You are helpful."},
			{Role: "user", Content: "Hi"},
		},
		MaxTokens:   100,
		Temperature: 0.5,
	})
	if err != nil {
		t.Fatalf("Complete() error: %v", err)
	}

	// Verify request
	if gotReq.Model != "claude-sonnet" {
		t.Errorf("request model = %q, want claude-sonnet", gotReq.Model)
	}
	if len(gotReq.Messages) != 2 {
		t.Errorf("request messages count = %d, want 2", len(gotReq.Messages))
	}
	if gotReq.MaxTokens != 100 {
		t.Errorf("request max_tokens = %d, want 100", gotReq.MaxTokens)
	}
	if gotReq.Temperature != 0.5 {
		t.Errorf("request temperature = %f, want 0.5", gotReq.Temperature)
	}
	if gotAuth != "Bearer sk-test" {
		t.Errorf("authorization = %q, want Bearer sk-test", gotAuth)
	}

	// Verify response
	if resp.Content != "Hello!" {
		t.Errorf("Content = %q, want Hello!", resp.Content)
	}
	if resp.Model != "claude-sonnet" {
		t.Errorf("Model = %q, want claude-sonnet", resp.Model)
	}
	if resp.FinishReason != "stop" {
		t.Errorf("FinishReason = %q, want stop", resp.FinishReason)
	}
	if resp.Usage.TotalTokens != 30 {
		t.Errorf("TotalTokens = %d, want 30", resp.Usage.TotalTokens)
	}
}

func TestCompleteUsesDefaults(t *testing.T) {
	var gotReq openAIRequest

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		json.Unmarshal(body, &gotReq)
		resp := makeOpenAIResponse("ok", "claude-sonnet", "stop")
		json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	c := New(WithBaseURL(srv.URL))
	_, err := c.Complete(context.Background(), Request{
		Messages: []Message{{Role: "user", Content: "hi"}},
	})
	if err != nil {
		t.Fatalf("Complete() error: %v", err)
	}
	if gotReq.MaxTokens != 4096 {
		t.Errorf("default max_tokens = %d, want 4096", gotReq.MaxTokens)
	}
	if gotReq.Temperature != 0.7 {
		t.Errorf("default temperature = %f, want 0.7", gotReq.Temperature)
	}
}

func TestCompleteRequestModel(t *testing.T) {
	var gotReq openAIRequest

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		json.Unmarshal(body, &gotReq)
		resp := makeOpenAIResponse("ok", "gpt-4", "stop")
		json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	c := New(WithBaseURL(srv.URL))
	_, err := c.Complete(context.Background(), Request{
		Model:    "gpt-4",
		Messages: []Message{{Role: "user", Content: "hi"}},
	})
	if err != nil {
		t.Fatalf("Complete() error: %v", err)
	}
	if gotReq.Model != "gpt-4" {
		t.Errorf("request model = %q, want gpt-4", gotReq.Model)
	}
}

func TestSimpleComplete(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req openAIRequest
		body, _ := io.ReadAll(r.Body)
		json.Unmarshal(body, &req)

		if len(req.Messages) != 2 {
			t.Errorf("SimpleComplete messages = %d, want 2", len(req.Messages))
		}
		if req.Messages[0].Role != "system" {
			t.Errorf("first message role = %q, want system", req.Messages[0].Role)
		}
		if req.Messages[1].Role != "user" {
			t.Errorf("second message role = %q, want user", req.Messages[1].Role)
		}

		resp := makeOpenAIResponse("World!", "claude-sonnet", "stop")
		json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	c := New(WithBaseURL(srv.URL))
	content, err := c.SimpleComplete(context.Background(), "Be concise.", "Hello")
	if err != nil {
		t.Fatalf("SimpleComplete() error: %v", err)
	}
	if content != "World!" {
		t.Errorf("content = %q, want World!", content)
	}
}

func TestSimpleCompleteNoSystem(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req openAIRequest
		body, _ := io.ReadAll(r.Body)
		json.Unmarshal(body, &req)

		if len(req.Messages) != 1 {
			t.Errorf("messages count = %d, want 1", len(req.Messages))
		}
		if req.Messages[0].Role != "user" {
			t.Errorf("message role = %q, want user", req.Messages[0].Role)
		}

		resp := makeOpenAIResponse("ok", "claude-sonnet", "stop")
		json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	c := New(WithBaseURL(srv.URL))
	_, err := c.SimpleComplete(context.Background(), "", "Hello")
	if err != nil {
		t.Fatalf("SimpleComplete() error: %v", err)
	}
}

func TestCompleteErrorStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error": "server error"}`))
	}))
	defer srv.Close()

	c := New(WithBaseURL(srv.URL))
	_, err := c.Complete(context.Background(), Request{
		Messages: []Message{{Role: "user", Content: "hi"}},
	})
	if err == nil {
		t.Fatal("expected error for 500 response")
	}
	want := "llm: API error (500)"
	if len(err.Error()) < len(want) || err.Error()[:len(want)] != want {
		t.Errorf("error = %q, want prefix %q", err.Error(), want)
	}
}

func TestCompleteMalformedJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`not json`))
	}))
	defer srv.Close()

	c := New(WithBaseURL(srv.URL))
	_, err := c.Complete(context.Background(), Request{
		Messages: []Message{{Role: "user", Content: "hi"}},
	})
	if err == nil {
		t.Fatal("expected error for malformed JSON")
	}
}

func TestCompleteNoChoices(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(openAIResponse{Model: "test", Choices: []openAIChoice{}})
	}))
	defer srv.Close()

	c := New(WithBaseURL(srv.URL))
	_, err := c.Complete(context.Background(), Request{
		Messages: []Message{{Role: "user", Content: "hi"}},
	})
	if err == nil {
		t.Fatal("expected error for no choices")
	}
}

func TestFromConfig(t *testing.T) {
	endpoint := "http://my-proxy:8080"
	c := FromConfig(&config.LLMConfig{
		Provider: "litellm",
		Model:    "my-model",
		Endpoint: &endpoint,
	})
	if c.baseURL != "http://my-proxy:8080" {
		t.Errorf("baseURL = %q, want http://my-proxy:8080", c.baseURL)
	}
	if c.model != "my-model" {
		t.Errorf("model = %q, want my-model", c.model)
	}
}

func TestFromConfigDefaults(t *testing.T) {
	c := FromConfig(&config.LLMConfig{})
	if c.baseURL != "http://localhost:4000" {
		t.Errorf("baseURL = %q, want http://localhost:4000", c.baseURL)
	}
	if c.model != "claude-sonnet" {
		t.Errorf("model = %q, want claude-sonnet", c.model)
	}
}

func TestFromConfigAnthropicAPIKey(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "sk-ant-test")
	c := FromConfig(&config.LLMConfig{Provider: "anthropic"})
	if c.apiKey != "sk-ant-test" {
		t.Errorf("apiKey = %q, want sk-ant-test", c.apiKey)
	}
}
