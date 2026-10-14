package utils

import (
	"os"
	"strconv"
	"strings"
)

func Getenv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func SafeAtoi(str string, fallback int) int {
	value, err := strconv.Atoi(str)
	if err != nil {
		return fallback
	}
	return value
}

func SafeBool(str string, fallback bool) bool {
	value, err := strconv.ParseBool(str)
	if err != nil {
		return fallback
	}
	return value
}

func StringPtr(str string) *string {
	return &str
}

func ReplaceQuotes(value string) string {
	return strings.Replace(value, "\"", "", -1)
}
