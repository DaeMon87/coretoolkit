package services

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/DaeMon87/coretoolkit/src/clients"
	"github.com/DaeMon87/coretoolkit/src/logger"
	"io"
	"net/http"
	"net/http/httputil"
)

type HttpService interface {
	DoPost(url string, headers *map[string]string, request interface{}) ([]byte, error)
	DoGet(url string) ([]byte, error)
}

type HttpServiceImpl struct {
	client clients.HTTPClient
	logger logger.Logger
}

func NewHttpService(client clients.HTTPClient, logger logger.Logger) HttpService {
	return &HttpServiceImpl{
		client: client,
		logger: logger,
	}
}

func (hs *HttpServiceImpl) dumpReq(request *http.Request) string {
	if request != nil {
		dump, err := httputil.DumpRequest(request, true)
		if err == nil {
			return string(dump)
		}
	}
	return ""
}

func (hs *HttpServiceImpl) dumpResp(response *http.Response) string {
	if response != nil {
		dump, err := httputil.DumpResponse(response, true)
		if err == nil {
			return string(dump)
		}
	}
	return ""
}

func (hs *HttpServiceImpl) closeReadStream(body io.ReadCloser) {
	err := body.Close()
	if err != nil {
		hs.logger.Warn("Failed to close read stream: ", err.Error())
	}
}

func (hs *HttpServiceImpl) DoPost(url string, headers *map[string]string, request interface{}) ([]byte, error) {

	reqBody, err := json.Marshal(request)
	if err != nil {
		hs.logger.Error("Failed to marshal request: ", err.Error())
		return nil, err
	}

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(reqBody))
	if err != nil {
		hs.logger.Error("Failed to create http request: ", err.Error())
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

	if resp.StatusCode != 200 {
		hs.logger.Error(fmt.Sprintf("Non 200 response: %d - %s: ", resp.StatusCode, body))
		return nil, errors.New("bad http response")
	}

	return body, nil
}

func (hs *HttpServiceImpl) DoGet(url string) ([]byte, error) {

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		hs.logger.Error("Failed to create http request: ", err.Error())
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
		return nil, errors.New("bad http response")
	}

	return body, nil
}
