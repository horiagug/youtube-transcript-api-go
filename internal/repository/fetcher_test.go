package repository

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func respond(body string) *http.Response {
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}}
}

// When the innertube response asks for consent, the consent value must be
// fetched from the video's watch page, not from the bare video ID.
func TestFetchInnertubeDataConsentUsesWatchURL(t *testing.T) {
	const videoID = "dQw4w9WgXcQ"
	var gotGet []string

	orig := sharedHTTPClient
	t.Cleanup(func() { sharedHTTPClient = orig })
	sharedHTTPClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		switch r.Method {
		case http.MethodGet:
			gotGet = append(gotGet, r.URL.String())
			return respond(`<input type="hidden" name="v" value="cb.20240101">`), nil
		case http.MethodPost:
			if c, err := r.Cookie("CONSENT"); err == nil && c.Value == "YES+cb.20240101" {
				return respond(`{"captions":{}}`), nil
			}
			return respond(`<form action="https://consent.youtube.com/s">`), nil
		}
		t.Fatalf("unexpected request %s %s", r.Method, r.URL)
		return nil, nil
	})}

	data, err := NewHTMLFetcher().FetchInnertubeData(context.Background(), videoID, "key", nil)
	if err != nil {
		t.Fatalf("FetchInnertubeData: %v", err)
	}
	if _, ok := data["captions"]; !ok {
		t.Errorf("response missing captions: %v", data)
	}
	want := "https://www.youtube.com/watch?v=" + videoID
	if len(gotGet) != 1 || gotGet[0] != want {
		t.Errorf("consent page fetched from %q, want [%q]", gotGet, want)
	}
}
