package api

import (
	"context"
	"net/http"
	"testing"
)

// Compile-time pins for the pre-listDomains call shapes; see compat.go.
var (
	_ func(context.Context, ...RequestEditorFn) (*http.Response, error) = (&Client{}).List
	_ func(context.Context, ...RequestEditorFn) (*ListResponse, error)  = (&ClientWithResponses{}).ListWithResponse
	_ func(string) (*http.Request, error)                               = NewListRequest
	_ func(*http.Response) (*ListResponse, error)                       = ParseListResponse
)

func TestListRequestTargetsDomains(t *testing.T) {
	req, err := NewListRequest("https://tm.example.com")
	if err != nil {
		t.Fatal(err)
	}
	if got := req.URL.Path; got != "/api/v1/domains" {
		t.Fatalf("NewListRequest path = %q, want /api/v1/domains", got)
	}
}

// Compile-time pins for the unprefixed run-status constants; see compat.go.
var _ = [...]ApiRunStatusResponseStatus{COMPLETED, IDLE, PAUSED, RUNNING}

func TestRunStatusAliasesKeepTheirValues(t *testing.T) {
	for alias, want := range map[ApiRunStatusResponseStatus]string{
		COMPLETED: "COMPLETED", IDLE: "IDLE", PAUSED: "PAUSED", RUNNING: "RUNNING",
	} {
		if string(alias) != want || !alias.Valid() {
			t.Errorf("alias %q: want %q and Valid()", alias, want)
		}
	}
}

// Compile-time pins for the unprefixed load-model constants; see compat.go.
var _ = [...]ApiProfileRequestLoadModel{RPS, USERS}

func TestLoadModelAliasesKeepTheirValues(t *testing.T) {
	for alias, want := range map[ApiProfileRequestLoadModel]string{RPS: "RPS", USERS: "USERS"} {
		if string(alias) != want || !alias.Valid() {
			t.Errorf("alias %q: want %q and Valid()", alias, want)
		}
	}
}
