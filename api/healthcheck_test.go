package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRunHealthcheckAcceptsSuccessfulHTTPResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := &http.Client{Timeout: time.Second}
	if err := runHealthcheck(client, server.URL); err != nil {
		t.Fatalf("runHealthcheck() error = %v", err)
	}
}

func TestRunHealthcheckRejectsNonSuccessfulHTTPResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()

	client := &http.Client{Timeout: time.Second}
	if err := runHealthcheck(client, server.URL); err == nil {
		t.Fatal("runHealthcheck() error = nil, want non-nil")
	}
}
