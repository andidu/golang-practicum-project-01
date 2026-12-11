package testutils

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

type TestResponse struct {
	StatusCode int
	Header     http.Header
	Body       []byte
}

func TestRequest(
	t *testing.T,
	ts *httptest.Server,
	method, path string,
) TestResponse {
	return TestRequestWithHeaders(t, ts, method, path, nil, nil)
}

func TestRequestWithBody(
	t *testing.T,
	ts *httptest.Server,
	method, path string,
	body io.Reader,
) TestResponse {
	return TestRequestWithHeaders(t, ts, method, path, body, nil)
}

func TestRequestWithHeaders(
	t *testing.T,
	ts *httptest.Server,
	method, path string,
	body io.Reader,
	headers map[string]string,
) TestResponse {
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

	return TestResponse{
		StatusCode: resp.StatusCode,
		Header:     resp.Header,
		Body:       respBody,
	}
}
