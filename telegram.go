package teledau

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Telegram interface {
	GetChat(chatID string) (*GetChatResponse, error)

	SendMessage(message MessageRequest) (SendMessageResponse, error)
	EditMessage(message EditMessageRequest) (SendMessageResponse, error)

	SendMedia(chatId, media, message string, parseMode string) (*SendMessageResponse, error)
	SendMediaGroup(chatId string, media []string, message, parseMode string) (*SendMessageResponse, error)
	EditCaption(message EditCaptionRequest) (SendMessageResponse, error)

	SendSticker(chatId string, media string) (StikerResponse, error)

	GetFilePath(fileID string) (string, error)
	DownloadByte(filePath string) ([]byte, error)
	DownloadFile(fileName, filePath string) error
	DownloadStrBase64(filePath string) (string, error)

	GenerateInviteLinks(invite CreateChatInviteLinkRequest) (*InviteLinks, error)

	SendPoll(poolRequest PollRequest) (PollResponse, error)
}

// Compile-time check that TelegramClient implements Telegram.
var _ Telegram = (*TelegramClient)(nil)

type TelegramClient struct {
	Ctx        context.Context
	BotToken   string
	HttpClient http.Client
}

func NewTelegramClient(ctx context.Context, botToken string) *TelegramClient {
	return &TelegramClient{
		BotToken: botToken,
		HttpClient: http.Client{
			Timeout: 10 * time.Second,
		},
		Ctx: ctx,
	}
}
func NewTelegramClientWithClient(ctx context.Context, botToken string, httpClient http.Client) *TelegramClient {

	return &TelegramClient{
		BotToken:   botToken,
		HttpClient: httpClient,
		Ctx:        ctx,
	}
}

// GetChat retrieves chat information from the Telegram API for a given chat ID.
// It constructs an HTTP GET request using the bot token and chat ID, sends the request,
// and processes the response. If successful, it returns a GetChatResponse containing
// the chat details. In case of errors during request creation, sending, or response
// processing, it returns a nil response and a wrapped error.
func (t *TelegramClient) GetChat(chatID string) (*GetChatResponse, error) {

	url := TgBotBaseUrl + t.BotToken + TgBotGetChat + chatID

	req, err := http.NewRequestWithContext(t.ctx(), http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("teledau: creating request: %w", err)
	}

	req.Header.Set(HeaderContentType, ApplicationJson)
	resp, err := t.do(req)
	if err != nil {
		return nil, fmt.Errorf("teledau: sending request: %w", err)
	}

	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("teledau: reading response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("teledau: API request failed with status code %d: %s", resp.StatusCode, bodyBytes)
	}

	var chat GetChatResponse
	err = json.Unmarshal(bodyBytes, &chat)
	if err != nil {
		return nil, fmt.Errorf("teledau: unmarshalling response: %w", err)
	}

	return &chat, nil
}
func (t *TelegramClient) SendMessage(message MessageRequest) (SendMessageResponse, error) {
	url := TgBotBaseUrl + t.BotToken + TgBotSendMessageUrl

	messageData, err := json.Marshal(message)
	if err != nil {
		return SendMessageResponse{}, fmt.Errorf("teledau: marshalling message: %w", err)
	}

	req, err := http.NewRequestWithContext(t.ctx(), http.MethodPost, url, bytes.NewBuffer(messageData))
	if err != nil {
		return SendMessageResponse{}, fmt.Errorf("teledau: creating request: %w", err)
	}

	req.Header.Set(HeaderContentType, ApplicationJson)
	resp, err := t.do(req)
	if err != nil {
		return SendMessageResponse{}, fmt.Errorf("teledau: sending request: %w", err)
	}

	defer resp.Body.Close()
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return SendMessageResponse{}, fmt.Errorf("teledau: reading response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return SendMessageResponse{}, fmt.Errorf("teledau: API request failed with status code %d: %s", resp.StatusCode, bodyBytes)
	}

	var createdApplicant SendMessageResponse
	if err := json.Unmarshal(bodyBytes, &createdApplicant); err != nil {
		return SendMessageResponse{}, fmt.Errorf("teledau: unmarshalling response body: %w", err)
	}

	return createdApplicant, nil
}
func (t *TelegramClient) EditMessage(message EditMessageRequest) (SendMessageResponse, error) {
	url := TgBotBaseUrl + t.BotToken + TgBotEditMessageUrl

	messageData, err := json.Marshal(message)
	if err != nil {
		return SendMessageResponse{}, fmt.Errorf("teledau: marshalling message: %w", err)
	}

	req, err := http.NewRequestWithContext(t.ctx(), http.MethodPost, url, bytes.NewBuffer(messageData))
	if err != nil {
		return SendMessageResponse{}, fmt.Errorf("teledau: creating request: %w", err)
	}

	req.Header.Set(HeaderContentType, ApplicationJson)
	resp, err := t.do(req)
	if err != nil {
		return SendMessageResponse{}, fmt.Errorf("teledau: sending request: %w", err)
	}

	defer resp.Body.Close()
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return SendMessageResponse{}, fmt.Errorf("teledau: reading response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return SendMessageResponse{}, fmt.Errorf("teledau: API request failed with status code %d: %s", resp.StatusCode, bodyBytes)
	}

	var createdApplicant SendMessageResponse
	if err := json.Unmarshal(bodyBytes, &createdApplicant); err != nil {
		return SendMessageResponse{}, fmt.Errorf("teledau: unmarshalling response body: %w", err)
	}

	return createdApplicant, nil
}
func (t *TelegramClient) EditCaption(message EditCaptionRequest) (SendMessageResponse, error) {
	url := TgBotBaseUrl + t.BotToken + TgBotEditCaptionUrl

	messageData, err := json.Marshal(message)
	if err != nil {
		return SendMessageResponse{}, fmt.Errorf("teledau: marshalling message: %w", err)
	}

	req, err := http.NewRequestWithContext(t.ctx(), http.MethodPost, url, bytes.NewBuffer(messageData))
	if err != nil {
		return SendMessageResponse{}, fmt.Errorf("teledau: creating request: %w", err)
	}

	req.Header.Set(HeaderContentType, ApplicationJson)
	resp, err := t.do(req)
	if err != nil {
		return SendMessageResponse{}, fmt.Errorf("teledau: sending request: %w", err)
	}

	defer resp.Body.Close()
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return SendMessageResponse{}, fmt.Errorf("teledau: reading response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return SendMessageResponse{}, fmt.Errorf("teledau: API request failed with status code %d: %s", resp.StatusCode, bodyBytes)
	}

	var createdApplicant SendMessageResponse
	if err := json.Unmarshal(bodyBytes, &createdApplicant); err != nil {
		return SendMessageResponse{}, fmt.Errorf("teledau: unmarshalling response body: %w", err)
	}

	return createdApplicant, nil
}
func (t *TelegramClient) SendPoll(poolRequest PollRequest) (PollResponse, error) {
	url := TgBotBaseUrl + t.BotToken + TgBotSendPoolUrl

	pollData, err := json.Marshal(poolRequest)
	if err != nil {
		return PollResponse{}, fmt.Errorf("teledau: marshalling message: %w", err)
	}

	req, err := http.NewRequestWithContext(t.ctx(), http.MethodPost, url, bytes.NewBuffer(pollData))
	if err != nil {
		return PollResponse{}, fmt.Errorf("teledau: creating request: %w", err)
	}

	req.Header.Set(HeaderContentType, ApplicationJson)
	resp, err := t.do(req)
	if err != nil {
		return PollResponse{}, fmt.Errorf("teledau: sending request: %w", err)
	}

	defer resp.Body.Close()
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return PollResponse{}, fmt.Errorf("teledau: reading response body: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return PollResponse{}, fmt.Errorf("teledau: API request failed with status code %d: %s", resp.StatusCode, bodyBytes)
	}

	var pollResponse PollResponse
	if err := json.Unmarshal(bodyBytes, &pollResponse); err != nil {
		return PollResponse{}, fmt.Errorf("teledau: unmarshalling response body: %w", err)
	}

	return pollResponse, nil
}
func (t *TelegramClient) SendMedia(chatId string, media, message, parseMode string) (*SendMessageResponse, error) {
	imgData, err := base64.StdEncoding.DecodeString(media)
	response := new(SendMessageResponse)
	if err != nil {
		return response, fmt.Errorf("teledau: decoding base64 string: %w", err)
	}
	tempFile, err := os.CreateTemp("", TempFileName)
	if err != nil {
		return response, fmt.Errorf("teledau: creating temporary file: %w", err)
	}
	defer os.Remove(tempFile.Name()) // Clean up temporary file

	if _, err := tempFile.Write(imgData); err != nil {
		return response, fmt.Errorf("teledau: writing image data to file: %w", err)
	}

	if err := tempFile.Close(); err != nil {
		return response, fmt.Errorf("teledau: closing temporary file: %w", err)
	}

	// Open the temporary file
	file, err := os.Open(tempFile.Name())
	if err != nil {
		return response, fmt.Errorf("teledau: opening temporary file: %w", err)
	}
	defer file.Close()

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	part, err := writer.CreateFormFile(TgFieldMediaType, TempFileName)
	if err != nil {
		return response, fmt.Errorf("teledau: creating form file: %w", err)
	}

	if _, err := io.Copy(part, file); err != nil {
		return response, fmt.Errorf("teledau: copying file data: %w", err)
	}

	writer.WriteField(TgFieldCaption, message)
	if len(parseMode) <= 0 {
		writer.WriteField(TgFieldNameParseMod, TgParseModMarkdownV2)
	} else {
		writer.WriteField(TgFieldNameParseMod, parseMode)
	}

	// Close the multipart writer
	writer.Close()

	req, err := http.NewRequestWithContext(t.ctx(), http.MethodPost, fmt.Sprintf(TgBotSendPhotoUrlSptf, t.BotToken, chatId), nil)
	if err != nil {
		return response, fmt.Errorf("teledau: creating HTTP request: %w", err)
	}

	// Set the request body
	req.Header.Set(HeaderContentType, writer.FormDataContentType())
	req.Body = io.NopCloser(body)

	// Send the HTTP request
	resp, err := t.do(req)
	if err != nil {
		return response, fmt.Errorf("teledau: sending HTTP request: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return response, fmt.Errorf("teledau: reading response body: %w", err)
	}

	err = json.Unmarshal(bodyBytes, &response)
	if err != nil {
		return response, fmt.Errorf("teledau: unmarshal response body: %w", err)
	}

	return response, nil
}

func (t *TelegramClient) SendMediaGroup(chatId string, media []string, message, parseMode string) (*SendMessageResponse, error) {
	prefix := time.Now().UnixMilli()
	response := new(SendMessageResponse)

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	writer.WriteField(TgFieldChatId, chatId)

	var mediaGroups []MediaGroup

	for i, s := range media {
		imgData, err := base64.StdEncoding.DecodeString(s)

		if err != nil {
			return response, fmt.Errorf("teledau: decoding base64 string: %w", err)
		}

		tempFile, err := os.CreateTemp("", fmt.Sprintf(TempFileNameFmt, prefix, i))
		if err != nil {
			return response, fmt.Errorf("teledau: creating temporary file: %w", err)
		}

		defer os.Remove(tempFile.Name()) // Clean up temporary file

		if _, err := tempFile.Write(imgData); err != nil {
			return response, fmt.Errorf("teledau: writing image data to file: %w", err)
		}

		if err := tempFile.Close(); err != nil {
			return response, fmt.Errorf("teledau: closing temporary file: %w", err)
		}

		file, err := os.Open(tempFile.Name())
		if err != nil {
			return response, fmt.Errorf("teledau: opening temporary file: %w", err)
		}

		defer file.Close()

		part, err := writer.CreateFormFile(fmt.Sprintf("photo%d", i), fmt.Sprintf(TempFileNameFmt, prefix, i))
		if err != nil {
			return response, fmt.Errorf("teledau: creating form file: %w", err)
		}

		if _, err := io.Copy(part, file); err != nil {
			return response, fmt.Errorf("teledau: copying file data: %w", err)
		}

		mediaG := MediaGroup{Type: TgFieldMediaType, Media: fmt.Sprintf("attach://photo%d", i)}
		if i == 0 {
			mediaG.Caption = message

			if len(parseMode) <= 0 {
				err := writer.WriteField(TgFieldNameParseMod, TgParseModMarkdownV2)
				if err != nil {
					return nil, err
				}
				mediaG.ParseMode = TgParseModMarkdownV2

			} else {

				err := writer.WriteField(TgFieldNameParseMod, parseMode)
				if err != nil {
					return nil, err
				}
				mediaG.ParseMode = parseMode
			}
		}

		mediaGroups = append(mediaGroups, mediaG)

	}
	mediaGroupBytes, err := json.Marshal(mediaGroups)
	if err != nil {
		return response, fmt.Errorf("teledau: marshalling mediaGroups: %w", err)
	}

	err = writer.WriteField("media", string(mediaGroupBytes))
	if err != nil {
		return nil, err
	}

	err = writer.WriteField(TgFieldCaption, message)
	if err != nil {
		return nil, err
	}

	err = writer.Close()
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(t.ctx(), http.MethodPost, fmt.Sprintf(TgBotSendMediaGroupUrlSptf, t.BotToken, chatId), nil)
	if err != nil {
		return response, fmt.Errorf("teledau: creating HTTP request: %w", err)
	}

	req.Header.Set(HeaderContentType, writer.FormDataContentType())
	req.Body = io.NopCloser(body)

	resp, err := t.do(req)
	if err != nil {
		return response, fmt.Errorf("teledau: sending HTTP request: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return response, fmt.Errorf("teledau: reading response body: %w", err)
	}

	err = json.Unmarshal(bodyBytes, &response)
	if err != nil {
		return response, fmt.Errorf("teledau: unmarshal response body: %w", err)
	}

	return response, nil
}
func (t *TelegramClient) SendSticker(chatId string, media string) (StikerResponse, error) {
	url := TgBotBaseUrl + t.BotToken + TgBotSendStickerUrl
	filePath := TempStickerFileName

	imageBytes, err := base64.StdEncoding.DecodeString(media)
	if err != nil {
		return StikerResponse{}, fmt.Errorf("teledau: decode sticker: %w", err)
	}

	var buffer bytes.Buffer
	_, err = buffer.Write(imageBytes)
	if err != nil {
		return StikerResponse{}, err
	}

	payload := &bytes.Buffer{}
	writer := multipart.NewWriter(payload)

	part, err := writer.CreateFormFile(TgFieldSticker, filepath.Base(filePath))
	if err != nil {
		return StikerResponse{}, fmt.Errorf("teledau: creating form file: %w", err)
	}

	_, err = io.Copy(part, &buffer)
	if err != nil {
		return StikerResponse{}, fmt.Errorf("teledau: copying sticker data: %w", err)
	}

	_ = writer.WriteField(TgFieldChatId, chatId)
	writer.Close()

	req, err := http.NewRequestWithContext(t.ctx(), http.MethodPost, url, payload)
	if err != nil {
		return StikerResponse{}, fmt.Errorf("teledau: creating request: %w", err)
	}

	req.Header.Set(HeaderContentType, writer.FormDataContentType())

	resp, err := t.do(req)
	if err != nil {
		return StikerResponse{}, fmt.Errorf("teledau: sending request: %w", err)
	}

	defer resp.Body.Close()
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return StikerResponse{}, fmt.Errorf("teledau: reading response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return StikerResponse{}, fmt.Errorf("teledau: API request failed with status code %d: %s", resp.StatusCode, bodyBytes)
	}

	var stikerResponse StikerResponse
	if err := json.Unmarshal(bodyBytes, &stikerResponse); err != nil {
		return StikerResponse{}, fmt.Errorf("teledau: unmarshalling response body: %w", err)

	}

	return stikerResponse, nil
}

func (t *TelegramClient) GenerateInviteLinks(invite CreateChatInviteLinkRequest) (*InviteLinks, error) {
	requestBody, err := json.Marshal(invite)
	if err != nil {
		return nil, err
	}

	apiURL := TgBotBaseUrl + t.BotToken + TgBotCreateInviteLinkUrl

	req, err := http.NewRequestWithContext(t.ctx(), http.MethodPost, apiURL, bytes.NewBuffer(requestBody))
	if err != nil {
		return nil, err
	}

	req.Header.Set(HeaderContentType, ApplicationJson)
	resp, err := t.do(req)
	if err != nil {

		return nil, err
	}

	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {

		return nil, err
	}

	if resp.StatusCode != http.StatusOK {

		return nil, fmt.Errorf("API request failed with status code: %d", resp.StatusCode)
	}

	inviteLinks := new(InviteLinks)
	if err := json.Unmarshal(bodyBytes, &inviteLinks); err != nil {

		return nil, err
	}

	return inviteLinks, nil
}

func (t *TelegramClient) DeleteMessage(messageId int, chatId int64) error {

	url := TgBotBaseUrl + t.BotToken + TgBotDeleteMsgUrl

	requestBody, err := json.Marshal(map[string]string{
		TgFieldChatId:    fmt.Sprintf("%d", chatId),
		TgFieldMessageId: fmt.Sprintf("%d", messageId),
	})
	if err != nil {
		return err
	}

	resp, err := t.postJSON(url, requestBody)
	if err != nil {

		return err
	}

	defer resp.Body.Close()

	return nil
}

func (t *TelegramClient) ForwardMessage(chatId string, fromChatId string, messageId string) ([]byte, error) {
	url := TgBotBaseUrl + t.BotToken + TgBotForwardMsgUrl

	requestBody, err := json.Marshal(map[string]string{
		TgFieldChatId:     chatId,
		TgFieldMessageId:  messageId,
		TgFieldFromChatId: fromChatId,
	})
	if err != nil {

		return nil, err
	}

	resp, err := t.postJSON(url, requestBody)
	if err != nil {

		return nil, err
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {

		return nil, err
	}

	return bodyBytes, nil
}

func (t *TelegramClient) DownloadStrBase64(filePath string) (string, error) {
	fileBytes, err := t.DownloadByte(filePath)
	if err != nil {

		return "", err
	}

	return base64.StdEncoding.EncodeToString(fileBytes), nil
}

func (t *TelegramClient) DownloadByte(filePath string) ([]byte, error) {
	resp, err := t.get(fmt.Sprintf(TgBotDownloadFileUrl, t.BotToken, filePath))
	if err != nil {

		return nil, err
	}
	defer resp.Body.Close()

	fileBytes, err := io.ReadAll(resp.Body)
	if err != nil {

		return nil, err
	}

	return fileBytes, nil
}

func (t *TelegramClient) DownloadFile(fileName, filePath string) error {
	resp, err := t.get(fmt.Sprintf(TgBotDownloadFileUrl, t.BotToken, fileName))
	if err != nil {

		return err
	}
	defer resp.Body.Close()

	out, err := os.Create(filePath)
	if err != nil {

		return err
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	if err != nil {

		return err
	}

	return nil
}

func (t *TelegramClient) GetFilePath(fileID string) (string, error) {
	var fileResponse FileResponse
	resp, err := t.get(fmt.Sprintf(TgBotGetFileUrl, t.BotToken, fileID))
	if err != nil {

		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {

		return "", err
	}

	err = json.Unmarshal(body, &fileResponse)
	if err != nil {
		return "", err
	}

	return fileResponse.Result.FilePath, nil
}

// ctx returns the client's context, falling back to context.Background()
// so a zero-value TelegramClient does not panic.
func (t *TelegramClient) ctx() context.Context {
	if t.Ctx == nil {
		return context.Background()
	}

	return t.Ctx
}

// get sends a GET request through the configured HttpClient.
func (t *TelegramClient) get(url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(t.ctx(), http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	return t.do(req)
}

// postJSON sends a JSON POST request through the configured HttpClient.
func (t *TelegramClient) postJSON(url string, body []byte) (*http.Response, error) {
	req, err := http.NewRequestWithContext(t.ctx(), http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	req.Header.Set(HeaderContentType, ApplicationJson)

	return t.do(req)
}

// do sends req through the configured HttpClient and strips the bot token
// from any *url.Error so it never ends up in callers' logs.
func (t *TelegramClient) do(req *http.Request) (*http.Response, error) {
	resp, err := t.HttpClient.Do(req)
	if err != nil && t.BotToken != "" {
		var uerr *url.Error
		if errors.As(err, &uerr) {
			uerr.URL = strings.ReplaceAll(uerr.URL, t.BotToken, "<redacted>")
		}
	}

	return resp, err
}
