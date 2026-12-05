package testutils

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRequest(
	t *testing.T,
	ts *httptest.Server,
	method, path string,
) (*http.Response, string) {
	return TestRequestWithBody(t, ts, method, path, nil)
}

func TestRequestWithBody(
	t *testing.T,
	ts *httptest.Server,
	method, path string,
	body io.Reader,
) (*http.Response, string) {
	req, err := http.NewRequest(method, ts.URL+path, body)
	require.NoError(t, err)

	resp, err := ts.Client().Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	return resp, string(respBody)
}

func TestRequestWithHeaders(
	t *testing.T,
	ts *httptest.Server,
	method, path string,
	body io.Reader,
	headers map[string]string,
) (*http.Response, string) {
	req, err := http.NewRequest(method, ts.URL+path, body)
	for header, value := range headers {
		req.Header.Set(header, value)
	}
	require.NoError(t, err)

	resp, err := ts.Client().Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	return resp, string(respBody)
}
