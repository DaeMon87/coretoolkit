package clients

import (
	"net/http"
	"time"
)

type HTTPClient interface {
	Do(request *http.Request) (*http.Response, error)
}

func NewHTTPClient(timeout time.Duration) HTTPClient {
	client := &http.Client{
		Timeout: timeout * time.Millisecond,
	}
	return client
}
