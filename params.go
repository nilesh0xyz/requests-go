package requests

import (
	"time"
)

// Params holds all configuration options for HTTP requests
type Params struct {
	Data           interface{}       // Request body data ([]byte, string, or map[string]string)
	Json           interface{}       // Data to be JSON-encoded as request body
	Proxy          string            // Proxy server URL (e.g., "http://proxy:8080")
	Stream         bool              // If true, returns response body as io.ReadCloser instead of string
	Verify         *bool             // If false, skips SSL certificate verification
	Cookies        map[string]string // HTTP cookies to send with request
	Headers        map[string]string // HTTP headers to send with request
	Timeout        time.Duration     // Request timeout duration
	AllowRedirects *bool             // If false, prevents following HTTP redirects
}

// ==================== PARAMETER HANDLING ====================

// defaultParams initializes a Params struct with sensible default values
// This ensures that all required fields have appropriate defaults even if
// the user doesn't specify them.
func defaultParams(object *Params) *Params {
	// Initialize empty Params if nil was passed
	if object == nil {
		object = &Params{}
	}

	// Define default values
	defaultVerify := true              // Verify SSL certificates by default
	defaultTimeout := 30 * time.Second // 30-second timeout
	defaultRedirect := true            // Follow redirects by default

	// Set defaults for nil pointer fields
	if object.Verify == nil {
		object.Verify = &defaultVerify
	}
	if object.Timeout == 0 {
		object.Timeout = defaultTimeout
	}
	if object.AllowRedirects == nil {
		object.AllowRedirects = &defaultRedirect
	}

	// Initialize empty slices/maps if nil
	if object.Cookies == nil {
		object.Cookies = make(map[string]string)
	}
	if object.Headers == nil {
		object.Headers = map[string]string{
			"User-Agent": "go-requests/1.0",
		}
	}

	// Set appropriate Content-Type headers based on data type
	if object.Json != nil {
		// JSON data should have application/json content type
		object.Headers, _ = setContentType(object.Headers, "application/json")
	} else if object.Data != nil {
		// Check if Data is a form data map
		_, ok := object.Data.(map[string]string)
		if ok {
			// Form data should have application/x-www-form-urlencoded content type
			object.Headers, _ = setContentType(object.Headers, "application/x-www-form-urlencoded")
		}
	}

	return object
}
