package server

import (
	"net/http"
	"strings"
	"testing"
)

func TestStartReturnsListenError(t *testing.T) {
	s, err := New(ServerConfig{Port: "65536"}, http.NotFoundHandler())
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Start(t.Context()); err == nil || !strings.Contains(err.Error(), "invalid port") {
		t.Fatalf("expected invalid port error, got %v", err)
	}
}
