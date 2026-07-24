package appharness

import (
	"net/http"
	"net/http/httptest"
)

type TestingT interface {
	Cleanup(func())
	Helper()
}

type Harness struct {
	Client *http.Client
	URL    string
}

func Start(t TestingT, handler http.Handler) *Harness {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	return &Harness{
		Client: server.Client(),
		URL:    server.URL,
	}
}
