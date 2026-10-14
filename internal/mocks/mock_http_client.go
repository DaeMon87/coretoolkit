package mocks

import (
	"bytes"
	"errors"
	"io/ioutil"
	"net/http"
)

type MockHTTPClient struct {
}

func (mc *MockHTTPClient) Do(req *http.Request) (*http.Response, error) {

	if req != nil {

		if req.Header != nil && req.Header.Get("Content-Type") == "application/test" {
			return &http.Response{
				StatusCode: 200,
				Body:       ioutil.NopCloser(bytes.NewReader([]byte("{'Test':'Header-Success'}"))),
			}, nil
		}

		if req.Host == "successful-host.com" {
			return &http.Response{
				StatusCode: 200,
				Body:       ioutil.NopCloser(bytes.NewReader([]byte("{'Test':'Host-Success'}"))),
			}, nil
		}

		if req.Host == "no-body-host.com" {
			return &http.Response{
				StatusCode: 200,
				Body:       nil,
			}, nil
		}

		if req.Host == "bad-host.com" {
			return &http.Response{
				StatusCode: 500,
				Body:       nil,
			}, nil
		}
	}
	return nil, errors.New("unable to send request")
}
