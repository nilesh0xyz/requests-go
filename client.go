package requests

import (
	"io"
)

// ==================== CORE REQUEST EXECUTION ====================

// doRequest is the core method that executes HTTP requests for sessions
// It handles the complete request lifecycle: client setup, request creation,
// execution, and response processing

func (self *sessionObject) doRequest(method string, url string, Configs *Params) (*Response, error) {
	var body interface{}

	// Configure the HTTP client with the provided parameters
	err := self.setClient(Configs)
	if err != nil {
		return nil, err
	}

	// Format the request body based on the configuration
	dataBody, err := bodyFormat(Configs)
	if err != nil {
		return nil, err
	}

	// Create the HTTP request with headers and cookies
	request, err := self.setRequest(method, url, dataBody, Configs)
	if err != nil {
		return nil, err
	}

	// Execute the HTTP request
	response, err := self.Client.Do(request)
	if err != nil {
		return nil, err
	}

	// Ensure response body is closed after processing
	defer response.Body.Close()

	// Process response body based on streaming configuration
	if !Configs.Stream {
		// Read entire response body into memory
		rawBody, err := io.ReadAll(response.Body)
		if err != nil {
			return nil, err
		}
		body = string(rawBody)
	} else {
		// Return response body as stream (caller must close it)
		body = response.Body
	}

	// Return structured response object
	return &Response{
		Body:       body,
		Cookies:    response.Cookies(),
		Headers:    response.Header,
		StatusCode: response.StatusCode,
	}, nil
}
