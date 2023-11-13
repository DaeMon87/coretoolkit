package test

type MockLogger struct {
}

func (m *MockLogger) Error(message string, args ...interface{}) {
}

func (m *MockLogger) Warn(message string, args ...interface{}) {
}

func (m *MockLogger) Info(message string, args ...interface{}) {
}

func (m *MockLogger) Debug(message string, args ...interface{}) {
}

func (m *MockLogger) Trace(message string, args ...interface{}) {
}

func (m *MockLogger) GetRequestId() string {
	return ""
}

func (m *MockLogger) GetLogLevel() string {
	return ""
}

func (m *MockLogger) PublishLogsToSumo() {
}

func (m *MockLogger) Refresh(requestId string, logLevel string, pushToSumo bool) {
}

func (m *MockLogger) UpdateRequestId(requestId string) {
}
