package requests

// ==================== HTTP METHOD FUNCTIONS ====================

// GET requests

// Get performs a GET request using default session
// This is a convenience function for simple GET requests without session state
func Get(url string, Configs *Params) (*Response, error) {
	method := "GET"
	Configs = defaultParams(Configs)
	defaultSession := Session()

	responseObject, err := defaultSession.doRequest(method, url, Configs)

	return responseObject, err
}

// Get performs a GET request using the current session
// This maintains cookies and session state across requests
func (self *sessionObject) Get(url string, Configs *Params) (*Response, error) {
	method := "GET"
	Configs = defaultParams(Configs)

	responseObject, err := self.doRequest(method, url, Configs)

	return responseObject, err
}

// PUT requests

// Put performs a PUT request using default session
func Put(url string, Configs *Params) (*Response, error) {
	method := "PUT"
	Configs = defaultParams(Configs)
	defaultSession := Session()

	responseObject, err := defaultSession.doRequest(method, url, Configs)

	return responseObject, err
}

// Put performs a PUT request using the current session
func (self *sessionObject) Put(url string, Configs *Params) (*Response, error) {
	method := "PUT"
	Configs = defaultParams(Configs)

	responseObject, err := self.doRequest(method, url, Configs)

	return responseObject, err
}

// POST requests

// Post performs a POST request using default session
func Post(url string, Configs *Params) (*Response, error) {
	method := "POST"
	Configs = defaultParams(Configs)
	defaultSession := Session()

	responseObject, err := defaultSession.doRequest(method, url, Configs)

	return responseObject, err
}

// Post performs a POST request using the current session
func (self *sessionObject) Post(url string, Configs *Params) (*Response, error) {
	method := "POST"
	Configs = defaultParams(Configs)

	responseObject, err := self.doRequest(method, url, Configs)

	return responseObject, err
}

// PATCH requests

// Patch performs a PATCH request using default session
func Patch(url string, Configs *Params) (*Response, error) {
	method := "PATCH"
	Configs = defaultParams(Configs)
	defaultSession := Session()

	responseObject, err := defaultSession.doRequest(method, url, Configs)

	return responseObject, err
}

// Patch performs a PATCH request using the current session
func (self *sessionObject) Patch(url string, Configs *Params) (*Response, error) {
	method := "PATCH"
	Configs = defaultParams(Configs)

	responseObject, err := self.doRequest(method, url, Configs)

	return responseObject, err
}

// DELETE requests

// Delete performs a DELETE request using default session
func Delete(url string, Configs *Params) (*Response, error) {
	method := "DELETE"
	Configs = defaultParams(Configs)
	defaultSession := Session()

	responseObject, err := defaultSession.doRequest(method, url, Configs)

	return responseObject, err
}

// Delete performs a DELETE request using the current session
func (self *sessionObject) Delete(url string, Configs *Params) (*Response, error) {
	method := "DELETE"
	Configs = defaultParams(Configs)

	responseObject, err := self.doRequest(method, url, Configs)

	return responseObject, err
}
