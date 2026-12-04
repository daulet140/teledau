# teledau

[![CI](https://github.com/daulet140/teledau/actions/workflows/ci.yml/badge.svg)](https://github.com/daulet140/teledau/actions/workflows/ci.yml) [![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE) [![Go Reference](https://pkg.go.dev/badge/github.com/daulet140/teledau.svg)](https://pkg.go.dev/github.com/daulet140/teledau)

A small, dependency-free Go client for the [Telegram Bot API](https://core.telegram.org/bots/api).
It covers the calls a typical notification or channel bot needs: text and formatted messages,
photos and albums, polls, stickers, invite links, message editing/deleting and file downloads.

Used in my own Telegram bot projects.

## Install

```shell
go get github.com/daulet140/teledau@latest
```

## Quick start

```go
package main

import (
	"context"
	"log"
	"os"

	"github.com/daulet140/teledau"
)

func main() {
	bot := teledau.NewTelegramClient(context.Background(), os.Getenv("TELEGRAM_BOT_TOKEN"))

	resp, err := bot.SendMessage(teledau.MessageRequest{
		ChatId:    "@my_channel",
		Text:      "<b>Hello</b> from teledau",
		ParseMode: teledau.TgParseModMarkdownHTML,
	})
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("sent message %d", resp.Result.MessageId)
}
```

Need a custom timeout, proxy or transport? Pass your own `http.Client`:

```go
bot := teledau.NewTelegramClientWithClient(ctx, token, http.Client{Timeout: 5 * time.Second})
```

## Supported methods

| Area | Methods |
|------|---------|
| Chats | `GetChat`, `GenerateInviteLinks` |
| Messages | `SendMessage`, `EditMessage`, `DeleteMessage`, `ForwardMessage` |
| Media | `SendMedia` (photo from base64), `SendMediaGroup` (album), `EditCaption`, `SendSticker` |
| Polls | `SendPoll` |
| Files | `GetFilePath`, `DownloadByte`, `DownloadFile`, `DownloadStrBase64` |

Inline and reply keyboards are supported through `ReplyMarkup`
(`InlineKeyboardMarkup`, `ReplyKeyboardMarkup`, `ReplyKeyboardRemove`, `ForceReply`).

All methods are exposed through the `Telegram` interface, so you can mock the client in your own tests.

## Testing

```shell
go test ./...
```

Unit tests stub the Bot API with a custom `http.RoundTripper`, so they run offline.
An optional integration test hits the real API only when credentials are provided:

```shell
TELEGRAM_BOT_TOKEN=... TELEGRAM_CHAT_ID=... go test -run Integration ./...
```
