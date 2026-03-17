package requests

import (
	"net/http"
)

// Response represents the HTTP response returned by the server
type Response struct {
	Body       interface{}    // Response body (string or io.ReadCloser depending on Stream setting)
	Cookies    []*http.Cookie // Cookies returned by the server
	Headers    http.Header    // HTTP response headers
	StatusCode int            // HTTP status code (200, 404, 500, etc.)
}
