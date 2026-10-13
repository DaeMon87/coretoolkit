package mocks

type MockLogger struct {
}

func (m *MockLogger) Error(message string, args ...any) {
}

func (m *MockLogger) Warn(message string, args ...any) {
}

func (m *MockLogger) Info(message string, args ...any) {
}

func (m *MockLogger) Debug(message string, args ...any) {
}

func (m *MockLogger) Trace(message string, args ...any) {
}
