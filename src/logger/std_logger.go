package logger

import (
	"fmt"
	"time"
)

type StdLogger struct {
	traceId  string
	logLevel string
}

func NewStdLogger(logLevel string) *StdLogger {
	return &StdLogger{
		traceId:  "ROOT",
		logLevel: logLevel,
	}
}

func (sl *StdLogger) Error(message string, args ...interface{}) {
	sl.log(ERROR, message, args...)
}

func (sl *StdLogger) Warn(message string, args ...interface{}) {
	sl.log(WARN, message, args...)
}

func (sl *StdLogger) Info(message string, args ...interface{}) {
	sl.log(INFO, message, args...)
}

func (sl *StdLogger) Debug(message string, args ...interface{}) {
	sl.log(DEBUG, message, args...)
}

func (sl *StdLogger) Trace(message string, args ...interface{}) {
	sl.log(TRACE, message, args...)
}

func (sl *StdLogger) Log(traceId string, level string, message string, args ...interface{}) {
	sl.SetRequestId(traceId)
	sl.log(level, message, args...)
}

func (sl *StdLogger) LogLevel() string {
	return sl.logLevel
}

func (sl *StdLogger) log(level string, message string, args ...interface{}) {
	if LogLevel[level] >= LogLevel[sl.logLevel] {
		logIt(level, sl.traceId, message, args...)
	}
}

func (sl *StdLogger) appendMessageToList(level string, message string, args ...interface{}) {

	timestamp := time.Now().Format("2006-01-02 15:04:05.000")

	var payload = make(map[string]interface{})
	if LogLevel[level] == 2 || LogLevel[level] == 3 { //Dont add source for INFO & WARN log levels
		payload[level] = fmt.Sprintf("[%s] [%s] - %s", timestamp, sl.traceId, message)
	} else {
		payload[level] = fmt.Sprintf("[%s] [%s] (%s) - %s", timestamp, sl.traceId, src(), message)
	}

	if args != nil && len(args) > 0 {
		payload["msg-args"] = args[0]
	}
}

func (sl *StdLogger) SetRequestId(traceId string) {
	sl.traceId = traceId
}

func (sl *StdLogger) setTimeZoneLocation(timeZoneLocation string) {

	var location = "Africa/Johannesburg"
	if timeZoneLocation != "" {
		location = timeZoneLocation
	}

	loc, err := time.LoadLocation(location)
	if err != nil {
		Warn(sl.traceId, fmt.Sprintf("Failed to load timezone location '%s': ", location), err.Error())
		return
	}
	time.Local = loc
}
