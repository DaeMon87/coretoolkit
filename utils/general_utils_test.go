package utils

import (
	"os"
	"testing"
)

func TestGetenv(t *testing.T) {
	_ = os.Setenv("test01", "test01")
	result := Getenv("test00", "test00")
	if result != "test00" {
		t.Errorf("Getenv test failed, expected[test00], got[%s]", result)
	}
	result = Getenv("test01", "test00")
	if result != "test01" {
		t.Errorf("Getenv test failed, expected[test01], got[%s]", result)
	}
}

func TestSafeAtoi(t *testing.T) {
	result := SafeAtoi("123weq", 321)
	if result != 321 {
		t.Errorf("SafeAtoi test failed, expected[321], got[%d]", result)
	}
	result = SafeAtoi("123", 321)
	if result != 123 {
		t.Errorf("SafeAtoi test failed, expected[123], got[%d]", result)
	}
}

func TestStringPtr(t *testing.T) {
	value := StringPtr("hello")
	if value == nil {
		t.Error("StringPtr test failed nil pointer returned")
		return
	}
	if *value != "hello" {
		t.Errorf("StringPtr test failed, expected[hello], got[%s]", *value)
	}
}
