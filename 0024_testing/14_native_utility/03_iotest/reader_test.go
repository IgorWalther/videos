package main

import (
	"errors"
	"testing"
	"testing/iotest"
)

var readError = errors.New("error occurs while reading")

func TestReadDataFailed(t *testing.T) {
	r := iotest.ErrReader(readError)

	_, err := ReadData(r)

	if err == nil || err.Error() != readError.Error() {
		t.Errorf("expected 'read error', got %v", err)
	}
}
