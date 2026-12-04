package teledau

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
)

// roundTripFunc lets tests stub the Telegram Bot API without network access.
type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func newTestClient(t *testing.T, status int, body string, check func(*http.Request)) *TelegramClient {
	t.Helper()
	httpClient := http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if check != nil {
			check(r)
		}
		return &http.Response{
			StatusCode: status,
			Body:       io.NopCloser(strings.NewReader(body)),
			Header:     http.Header{HeaderContentType: []string{ApplicationJson}},
		}, nil
	})}
	return NewTelegramClientWithClient(context.Background(), "TEST_TOKEN", httpClient)
}

func TestGetChat(t *testing.T) {
	body, err := os.ReadFile("testdata/get_chat.json")
	if err != nil {
		t.Fatal(err)
	}
	client := newTestClient(t, http.StatusOK, string(body), func(r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if want := "/botTEST_TOKEN/getChat"; r.URL.Path != want {
			t.Errorf("path = %s, want %s", r.URL.Path, want)
		}
		if got := r.URL.Query().Get("chat_id"); got != "@example_channel" {
			t.Errorf("chat_id = %q", got)
		}
	})

	chat, err := client.GetChat("@example_channel")
	if err != nil {
		t.Fatal(err)
	}
	if !chat.Ok || chat.GetChat.Username != "example_channel" || chat.GetChat.Type != "channel" {
		t.Errorf("unexpected chat: %+v", chat.GetChat)
	}
}

func TestGetChatNon200ReturnsError(t *testing.T) {
	client := newTestClient(t, http.StatusBadRequest, `{"ok":false,"description":"Bad Request: chat not found"}`, nil)

	chat, err := client.GetChat("@missing")
	if err == nil {
		t.Fatal("expected error for non-200 response")
	}
	if chat != nil {
		t.Errorf("expected nil chat, got %+v", chat)
	}
}

func TestSendMessage(t *testing.T) {
	client := newTestClient(t, http.StatusOK, `{"ok":true,"result":{"message_id":42,"text":"hello"}}`, func(r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if want := "/botTEST_TOKEN/sendMessage"; r.URL.Path != want {
			t.Errorf("path = %s, want %s", r.URL.Path, want)
		}
		var req MessageRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatal(err)
		}
		if req.ChatId != "123" || req.Text != "hello" || req.ParseMode != TgParseModMarkdownHTML {
			t.Errorf("unexpected request body: %+v", req)
		}
	})

	resp, err := client.SendMessage(MessageRequest{ChatId: "123", Text: "hello", ParseMode: TgParseModMarkdownHTML})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Result.MessageId != 42 {
		t.Errorf("message_id = %d, want 42", resp.Result.MessageId)
	}
}

func TestSendMessageNon200ReturnsError(t *testing.T) {
	client := newTestClient(t, http.StatusUnauthorized, `{"ok":false,"description":"Unauthorized"}`, nil)

	if _, err := client.SendMessage(MessageRequest{ChatId: "123", Text: "hello"}); err == nil {
		t.Fatal("expected error for non-200 response")
	}
}

// TestIntegrationSendMessage talks to the real Bot API. It runs only when
// TELEGRAM_BOT_TOKEN and TELEGRAM_CHAT_ID are set, so secrets never live in the repo.
func TestIntegrationSendMessage(t *testing.T) {
	token, chatID := os.Getenv("TELEGRAM_BOT_TOKEN"), os.Getenv("TELEGRAM_CHAT_ID")
	if token == "" || chatID == "" {
		t.Skip("set TELEGRAM_BOT_TOKEN and TELEGRAM_CHAT_ID to run integration tests")
	}

	client := NewTelegramClient(context.Background(), token)
	if _, err := client.SendMessage(MessageRequest{ChatId: chatID, Text: "<b>teledau integration test</b>", ParseMode: TgParseModMarkdownHTML}); err != nil {
		t.Fatal(err)
	}
}

func TestDeleteMessageUsesConfiguredClient(t *testing.T) {
	called := false
	client := newTestClient(t, http.StatusOK, `{"ok":true,"result":true}`, func(r *http.Request) {
		called = true
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if want := "/botTEST_TOKEN/deleteMessage"; r.URL.Path != want {
			t.Errorf("path = %s, want %s", r.URL.Path, want)
		}
		if got := r.Header.Get(HeaderContentType); got != ApplicationJson {
			t.Errorf("content-type = %q", got)
		}
	})

	if err := client.DeleteMessage(42, 123); err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("request did not go through the configured HttpClient")
	}
}

func TestGetFilePathUsesConfiguredClient(t *testing.T) {
	client := newTestClient(t, http.StatusOK, `{"ok":true,"result":{"file_path":"photos/file_1.jpg"}}`, func(r *http.Request) {
		if r.URL.Query().Get("file_id") != "abc" {
			t.Errorf("file_id = %q", r.URL.Query().Get("file_id"))
		}
	})

	path, err := client.GetFilePath("abc")
	if err != nil {
		t.Fatal(err)
	}
	if path != "photos/file_1.jpg" {
		t.Errorf("path = %q", path)
	}
}

func TestTransportErrorDoesNotLeakToken(t *testing.T) {
	httpClient := http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, io.ErrUnexpectedEOF
	})}
	client := NewTelegramClientWithClient(context.Background(), "SECRET_TOKEN", httpClient)

	_, err := client.SendMessage(MessageRequest{ChatId: "123", Text: "hello"})
	if err == nil {
		t.Fatal("expected error")
	}
	if strings.Contains(err.Error(), "SECRET_TOKEN") {
		t.Errorf("error leaks bot token: %v", err)
	}
}
