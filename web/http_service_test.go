package web

import (
	"testing"

	"github.com/DaeMon87/coretoolkit/internal/mocks"
)

func TestDoGet_whereRequestAndHeadersAreNil_shouldReturnError(t *testing.T) {

	expectedError := "unable to send request"

	service := NewHTTPService(&mocks.MockHTTPClient{}, &mocks.MockLogger{})

	_, err := service.DoGet("")
	if err == nil || err.Error() != expectedError {
		t.Errorf("TestDoGet failed - expected error [%s] but got [%s]", expectedError, err.Error())
	}

}

func TestDoGet_whereARequestIsSentToAValidEndpoint_shouldReturnSuccessfulResponse(t *testing.T) {

	expectedResponse := "{'Test':'Host-Success'}"

	service := NewHTTPService(&mocks.MockHTTPClient{}, &mocks.MockLogger{})

	//var headers = map[string]string{"Content-Type": "application/json", "X-Request-Id": message.Status.TransactionId}

	response, err := service.DoGet("https://successful-host.com")
	if err != nil {
		t.Errorf("TestDoPost failed - expected no error but got [%s]", err.Error())
	}
	if response == nil || expectedResponse != string(response) {
		t.Errorf("TestDoGet failed - expected response [%s] but got [%s]", expectedResponse, response)
	}
}

func TestDoGet_whereARequestIsSentToAnInValidEndpoint_shouldReturnSuccessfulResponse(t *testing.T) {

	expectedResponse := "bad web response"

	service := NewHTTPService(&mocks.MockHTTPClient{}, &mocks.MockLogger{})

	//var headers = map[string]string{"Content-Type": "application/json", "X-Request-Id": message.Status.TransactionId}

	_, err := service.DoGet("https://bad-host.com")
	if err == nil {
		t.Errorf("TestDoGet failed - expected error but got success")
	} else if err != nil && expectedResponse != err.Error() {
		t.Errorf("TestDoGet failed - expected error [%s] but got [%s]", expectedResponse, err.Error())
	}
}
