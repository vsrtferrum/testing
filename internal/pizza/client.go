package pizza

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const workflow = "/seminar/workflow/orders"

type Client struct {
	BaseURL string
	HTTP    *http.Client
}

type Response struct {
	Status int
	Header http.Header
	Body   []byte
}

func (c Client) CreateOrder(data any) (Response, error) {
	return c.send(http.MethodPost, "/orders", data)
}

func (c Client) Order(id string) (Response, error) {
	return c.send(http.MethodGet, "/orders/"+url.PathEscape(id), nil)
}

func (c Client) Orders() (Response, error) {
	return c.send(http.MethodGet, "/orders", nil)
}

func (c Client) ChangeStatus(id, status string) (Response, error) {
	return c.send(http.MethodPatch, "/orders/"+url.PathEscape(id)+"/status", map[string]string{"status": status})
}

func (c Client) Cancel(id, reason string) (Response, error) {
	path := "/orders/" + url.PathEscape(id) + "?" + url.Values{"reason": {reason}}.Encode()
	return c.send(http.MethodDelete, path, nil)
}

func (c Client) Remove(id, reason string) (Response, error) {
	path := "/orders/" + url.PathEscape(id) + "/remove?" + url.Values{"reason": {reason}}.Encode()
	return c.send(http.MethodDelete, path, nil)
}

func (c Client) StartWorkflow(data any) (Response, error) {
	return c.send(http.MethodPost, workflow, data)
}

func (c Client) Advance(id, action string) (Response, error) {
	return c.send(http.MethodPost, workflow+"/"+url.PathEscape(id)+"/"+url.PathEscape(action), nil)
}

func (c Client) Board(id string) (Response, error) {
	return c.send(http.MethodGet, workflow+"/"+url.PathEscape(id)+"/board", nil)
}

func (c Client) send(method, path string, data any) (Response, error) {
	var body io.Reader
	if data != nil {
		encoded, err := json.Marshal(data)
		if err != nil {
			return Response{}, fmt.Errorf("encode request body: %w", err)
		}
		body = bytes.NewReader(encoded)
	}

	req, err := http.NewRequest(method, strings.TrimRight(c.BaseURL, "/")+path, body)
	if err != nil {
		return Response{}, err
	}
	req.Header.Set("Accept", "application/json")
	if data != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	res, err := c.HTTP.Do(req)
	if err != nil {
		return Response{}, err
	}
	defer res.Body.Close()

	raw, err := io.ReadAll(res.Body)
	return Response{Status: res.StatusCode, Header: res.Header, Body: raw}, err
}
