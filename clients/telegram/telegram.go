package telegram

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"path"
	"strconv"

	"go-telegram/lib/e"
)

type Client struct {
	host     string
	basePath string
	client   http.Client
}

const (
	getUpdates        = "getUpdates"
	sendMessageMethod = "sendMessage"
)

func New(host string, token string) *Client {
	log.Printf("Creating client with host: %s, token length: %d", host, len(token)) // Добавьте эту строку

	if token == "" {
		log.Println("Token is empty - returning nil")
		return nil
	}

	client := &Client{
		host:     host,
		basePath: newBasePath(token),
		client:   http.Client{},
	}

	log.Printf("Client created: %+v", client)
	return client
}

func newBasePath(t string) string {
	return "bot" + t
}

func (c *Client) Updates(offset int, limit int) ([]Update, error) {

	const errMsg = "dasdads"

	q := url.Values{}

	q.Add("offset", strconv.Itoa(offset))
	q.Add("limit", strconv.Itoa(limit))

	data, err := c.doRequest(getUpdates, q)

	var res UpdateResponse

	if err := json.Unmarshal(data, &res); err != nil {
		return nil, e.Wrap(errMsg, err)
	}

	if err != nil {
		return nil, e.Wrap(errMsg, err)
	}

	return res.Result, nil
}

func (c *Client) SendMessage(chatID int, text string) error {
	// ДОБАВЬТЕ ОТЛАДКУ
	log.Printf("=== SEND MESSAGE ===")
	log.Printf("ChatID: %d", chatID)
	log.Printf("Text: %s", text)

	q := url.Values{}
	q.Add("chat_id", strconv.Itoa(chatID))
	q.Add("text", text)

	_, err := c.doRequest(sendMessageMethod, q)
	if err != nil {
		log.Printf("SendMessage failed: %v", err)
		return e.Wrap("can't send message", err)
	}
	return nil
}

func (c *Client) doRequest(method string, query url.Values) ([]byte, error) {
	const errMsg = "can not do request:"

	u := url.URL{
		Scheme: "https",
		Host:   c.host,
		Path:   path.Join(c.basePath, method),
	}

	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, e.Wrap(errMsg, err)
	}

	req.URL.RawQuery = query.Encode()

	// ДОБАВЬТЕ ОТЛАДКУ
	log.Printf("=== REQUEST DEBUG ===")
	log.Printf("Full URL: %s", req.URL.String())
	log.Printf("Method: %s", method)

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, e.Wrap(errMsg, err) // ← СНАЧАЛА проверяем ошибку
	}
	defer resp.Body.Close() // ← defer после успешного получения resp

	// Читаем тело ДО проверки статуса, чтобы видеть ошибку от Telegram
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		log.Printf("=== TELEGRAM ERROR ===")
		log.Printf("Status: %d", resp.StatusCode)
		log.Printf("Response body: %s", string(body))
		return nil, fmt.Errorf("%s status code: %d, body: %s", errMsg, resp.StatusCode, string(body))
	}

	return body, nil
}
