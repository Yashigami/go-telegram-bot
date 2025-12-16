package telegram

import (
	"encoding/json"
	"go-telegram-bot/Lib/errs"
	"io"
	"net/http"
	"net/url"
	"path"
	"strconv"
)

// Тут создается клинет для общения с телеграмом

type Client struct {
	host     string // host api сервиса телеграмма
	basePath string // Базовый путь с которого начинаются все запросы
	client   http.Client
}

const (
	getUpdatesMethod = "getUpdates"
	setMessageMethod = "sendMessage"
)

// Функция которая создает клиент, ей передаем хост и токен
func New(host string, token string) Client {
	return Client{
		host:     host,
		basePath: newBasePath(token),
		client:   http.Client{},
	}
}

func newBasePath(token string) string {
	return "bot" + token
}

func (c *Client) Updates(offset int, limit int) ([]Update, error) {
	q := url.Values{}
	q.Add("offset", strconv.Itoa(offset))
	q.Add("limit", strconv.Itoa(limit))

	data, err := c.doRequest(getUpdatesMethod, q)
	if err != nil {
		return nil, err
	}

	var res UpdatesResponse

	if err := json.Unmarshal(data, &res); err != nil {
		return nil, err
	}

	return res.Result, nil

}

func (c *Client) SendMessage(chatID int, text string) error {
	q := url.Values{}
	q.Add("chat_id", strconv.Itoa(chatID))
	q.Add("text", text)

	_, err := c.doRequest(setMessageMethod, q)
	if err != nil {
		return errs.Wrap("can't send message", err)
	}
	return nil

}

func (c *Client) doRequest(method string, query url.Values) (data []byte, err error) {
	defer func() { err = errs.WrapIfErr("can't do request", err) }()

	u := url.URL{
		Scheme: "https",
		Host:   c.host,
		Path:   path.Join(c.basePath, method),
	}

	// формируем объект запроса
	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}

	// передаем req в параметры запроса
	req.URL.RawQuery = query.Encode()

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	return body, nil

}
