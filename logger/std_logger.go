package logger

var _ Logger = (*StdLogger)(nil)

type StdLogger struct {
	traceID  string
	logLevel string
}

func NewStdLogger(logLevel string) *StdLogger {
	return &StdLogger{
		traceID:  "ROOT",
		logLevel: logLevel,
	}
}

func (sl *StdLogger) Error(message string, args ...any) {
	sl.log(ERROR, message, args...)
}

func (sl *StdLogger) Warn(message string, args ...any) {
	sl.log(WARN, message, args...)
}

func (sl *StdLogger) Info(message string, args ...any) {
	sl.log(INFO, message, args...)
}

func (sl *StdLogger) Debug(message string, args ...any) {
	sl.log(DEBUG, message, args...)
}

func (sl *StdLogger) Trace(message string, args ...any) {
	sl.log(TRACE, message, args...)
}

func (sl *StdLogger) Log(traceID string, level string, message string, args ...any) {
	sl.SetRequestID(traceID)
	sl.log(level, message, args...)
}

func (sl *StdLogger) LogLevel() string {
	return sl.logLevel
}

func (sl *StdLogger) SetRequestID(traceID string) {
	sl.traceID = traceID
}

func (sl *StdLogger) log(level string, message string, args ...any) {
	if LogLevel[level] >= LogLevel[sl.logLevel] {
		logIt(level, sl.traceID, message, args...)
	}
}
