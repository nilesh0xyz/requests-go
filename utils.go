package requests

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// ==================== UTILITY FUNCTIONS ====================

// dataBodyFormat converts various data types into an io.Reader for the request body
// Supports: []byte, string, and map[string]string (for form data)
func dataBodyFormat(dataBody interface{}) (io.Reader, error) {
	var ioBody io.Reader

	if dataBody != nil {
		switch data := dataBody.(type) {
		case []byte:
			// Convert byte slice to reader
			ioBody = bytes.NewReader(data)

		case string:
			// Convert string to reader
			ioBody = strings.NewReader(data)

		case map[string]string:
			// Convert map to URL-encoded form data
			form := url.Values{}
			for key, val := range data {
				form.Set(key, val)
			}
			ioBody = strings.NewReader(form.Encode())

		default:
			// Unsupported data type
			return nil, fmt.Errorf("unsupported data type: %T, supported types are: []byte, string, map[string]string", dataBody)
		}
	} else {
		ioBody = nil
	}
	return ioBody, nil
}

// jsonBodyFormat converts any data structure to JSON and returns it as an io.Reader
func jsonBodyFormat(dataBody interface{}) (io.Reader, error) {
	var ioBody io.Reader

	if dataBody != nil {
		jsonBody, err := json.Marshal(dataBody)
		if err != nil {
			return nil, err
		}
		ioBody = bytes.NewReader(jsonBody)
	}

	return ioBody, nil
}

// bodyFormat determines the correct body formatting based on the Params configuration
// Priority: Json takes precedence over Data
func bodyFormat(Configs *Params) (io.Reader, error) {
	var err error
	var dataBody io.Reader

	if Configs.Json != nil {
		// Format as JSON if Json field is set
		dataBody, err = jsonBodyFormat(Configs.Json)
		if err != nil {
			return nil, err
		}
	} else if Configs.Data != nil {
		// Format as form data if Data field is set
		dataBody, err = dataBodyFormat(Configs.Data)
		if err != nil {
			return nil, err
		}
	} else {
		// No body data
		dataBody = nil
	}

	return dataBody, nil
}

// proxyFormat parses and validates a proxy URL string
func proxyFormat(Proxy string) (*url.URL, error) {
	ProxyUrl, err := url.Parse(Proxy)

	if err != nil {
		return nil, err
	}

	return ProxyUrl, nil
}

// setContentType adds a Content-Type header if one doesn't already exist
// This prevents overriding user-specified Content-Type headers
func setContentType(Headers map[string]string, contentType string) (map[string]string, error) {
	hasContentType := false

	// Check if Content-Type header already exists (case-insensitive)
	for key := range Headers {
		if strings.ToLower(key) == "content-type" {
			hasContentType = true
			return Headers, nil
		}
	}

	// Add Content-Type if it doesn't exist
	if !hasContentType {
		Headers["Content-Type"] = contentType
	}

	return Headers, nil
}

// setClient creates and configures an HTTP client based on the provided parameters
func (self *sessionObject) setClient(Configs *Params) error {
	Client := self.Client
	transport := &http.Transport{}
	needsCustomTransport := false

	// Configure redirect behavior
	if *Configs.AllowRedirects == false {
		Client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		}
	}

	// Configure SSL verification
	if *Configs.Verify == false {
		needsCustomTransport = true
		transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	}

	// Configure proxy
	if Configs.Proxy != "" {
		proxyUrl, err := proxyFormat(Configs.Proxy)
		if err != nil {
			return err
		}

		needsCustomTransport = true
		transport.Proxy = http.ProxyURL(proxyUrl)
	}

	// Set request timeout
	Client.Timeout = Configs.Timeout

	// Apply custom transport if any modifications were made
	if needsCustomTransport {
		Client.Transport = transport
	}

	return nil
}

// setRequest creates an HTTP request with the specified parameters
func (self *sessionObject) setRequest(method string, url string, dataBody io.Reader, Configs *Params) (*http.Request, error) {
	// Create the HTTP request
	request, err := http.NewRequest(method, url, dataBody)
	if err != nil {
		return nil, err
	}

	// Add session-level headers first
	for key, value := range self.Headers {
		request.Header.Set(key, value)
	}

	// Add request-specific headers (these can override session headers)
	for key, value := range Configs.Headers {
		request.Header.Set(key, value)
	}

	// Add cookies from configuration
	for key, value := range Configs.Cookies {
		request.AddCookie(&http.Cookie{Name: key, Value: value})
	}

	return request, nil
}
