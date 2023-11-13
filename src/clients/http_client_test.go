package clients

import (
	"io"
	"net/http"
	"testing"
)

func TestNewHTTPClient_whereTimeoutIsProvided_shouldSuccessfullyReturnNewInstance(t *testing.T) {

	client := NewHTTPClient(1)
	if client == nil {
		t.Errorf("estNewHTTPClient failed - expected new isntance of http-client but got [%s]", client)
	}
}

func TestNewHTTPClient_whereTimeoutIsProvided_shouldSuccessfullyReturnNewInstanceqw(t *testing.T) {

	client := NewHTTPClient(5000)

	req, err := http.NewRequest(http.MethodGet, "https://www.google.com/", nil)
	if err != nil {
		t.Errorf("NewRequest failed - expected new isntance of http.Request but got [%v]", req)
	}

	resp, err := client.Do(req)

	var body []byte
	if resp != nil && resp.Body != nil {
		body, err = io.ReadAll(resp.Body)
		if err != nil {
			t.Errorf("Failed to read response body: [%s]", err.Error())
		}
	} else {
		t.Errorf("Do failed - no body in response")
	}

	if len(body) <= 0 {
		t.Errorf("Do failed - Empty Body")
	}

	resp.Body.Close()
}
