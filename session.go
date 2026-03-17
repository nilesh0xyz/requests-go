package requests

import (
	"net/http"
	"net/http/cookiejar"
)

// sessionObject maintains state across multiple HTTP requests
// It preserves cookies and allows setting default headers and proxy settings
type sessionObject struct {
	Proxy   *string           // Default proxy for all requests in this session
	Client  *http.Client      // Underlying HTTP client with cookie jar
	Headers map[string]string // Default headers applied to all requests in this session
}

// ==================== SESSION MANAGEMENT ====================

// Session creates a new session object that maintains cookies and connection state
// across multiple requests. This is useful for interacting with APIs that require
// authentication or maintaining server-side session state.
func Session() *sessionObject {
	jar, _ := cookiejar.New(nil) // Create a cookie jar to automatically handle cookies

	return &sessionObject{
		Proxy:   nil,                     // No default proxy
		Client:  &http.Client{Jar: jar},  // HTTP client with cookie support
		Headers: make(map[string]string), // Empty default headers map
	}
}
