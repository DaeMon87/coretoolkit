package web

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httputil"

	"github.com/DaeMon87/coretoolkit/logger"
)

type HTTPService interface {
	DoPost(url string, headers *map[string]string, request any) ([]byte, error)
	DoGet(url string) ([]byte, error)
}

type httpServiceImpl struct {
	client HTTPClient
	logger logger.Logger
}

func NewHTTPService(client HTTPClient, logger logger.Logger) HTTPService {
	return &httpServiceImpl{
		client: client,
		logger: logger,
	}
}

func (hs *httpServiceImpl) dumpReq(request *http.Request) string {
	if request != nil {
		dump, err := httputil.DumpRequest(request, true)
		if err == nil {
			return string(dump)
		}
	}
	return ""
}

func (hs *httpServiceImpl) dumpResp(response *http.Response) string {
	if response != nil {
		dump, err := httputil.DumpResponse(response, true)
		if err == nil {
			return string(dump)
		}
	}
	return ""
}

func (hs *httpServiceImpl) closeReadStream(body io.ReadCloser) {
	err := body.Close()
	if err != nil {
		hs.logger.Warn("Failed to close read stream: ", err.Error())
	}
}

func (hs *httpServiceImpl) DoPost(url string, headers *map[string]string, request any) ([]byte, error) {

	reqBody, err := json.Marshal(request)
	if err != nil {
		hs.logger.Error("Failed to marshal request: ", err.Error())
		return nil, err
	}

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(reqBody))
	if err != nil {
		hs.logger.Error("Failed to create web request: ", err.Error())
		return nil, err
	}

	if headers != nil {
		for key, value := range *headers {
			req.Header.Set(key, value)
		}
	}

	hs.logger.Debug("HTTP REQ: ", hs.dumpReq(req))
	resp, err := hs.client.Do(req)
	hs.logger.Debug("HTTP RSP: ", hs.dumpResp(resp))
	if err != nil {
		hs.logger.Error("Failed to send request: ", err.Error())
		return nil, err
	}

	var body []byte
	if resp.Body != nil {
		defer hs.closeReadStream(resp.Body)
		body, err = io.ReadAll(resp.Body)
		if err != nil {
			hs.logger.Error("Failed to read response body: ", err.Error())
			return nil, err
		}
	}

	if resp.StatusCode/100 != 2 {
		hs.logger.Error(fmt.Sprintf("Non 200 response: %d - %s: ", resp.StatusCode, body))
		return nil, errors.New("bad web response")
	}

	return body, nil
}

func (hs *httpServiceImpl) DoGet(url string) ([]byte, error) {

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		hs.logger.Error("Failed to create web request: ", err.Error())
		return nil, err
	}

	hs.logger.Debug("HTTP REQ: ", hs.dumpReq(req))
	resp, err := hs.client.Do(req)
	hs.logger.Debug("HTTP RSP: ", hs.dumpResp(resp))

	if err != nil {
		hs.logger.Error("Failed to send request: ", err.Error())
		return nil, err
	}

	var body []byte
	if resp.Body != nil {
		defer hs.closeReadStream(resp.Body)
		body, err = io.ReadAll(resp.Body)
		if err != nil {
			hs.logger.Error("Failed to read response body: ", err.Error())
			return nil, err
		}
	}

	if resp.StatusCode != 200 {
		hs.logger.Error(fmt.Sprintf("Non 200 response: %d - %s: ", resp.StatusCode, body))
		return nil, errors.New("bad web response")
	}

	return body, nil
}
