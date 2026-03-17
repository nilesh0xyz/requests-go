# Go Requests 🚀

A simple, elegant, and user-friendly HTTP client library for Go, inspired by Python's requests library. Built with simplicity and ease of use in mind, while maintaining the power and flexibility Go developers need.

[![Go Version](https://img.shields.io/badge/go-%3E%3D1.18-blue.svg)](https://golang.org/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Go Report Card](https://goreportcard.com/badge/github.com/dvmxk/go-requests)](https://goreportcard.com/report/github.com/dvmxk/go-requests)

## ✨ Features

- **Simple API**: Clean, intuitive interface similar to Python's requests
- **Session Support**: Maintain cookies and connection state across requests
- **Multiple Data Formats**: Support for JSON, form data, and raw data
- **Flexible Configuration**: Proxies, custom headers, SSL verification, timeouts
- **Streaming Support**: Handle large responses with streaming
- **Cookie Management**: Automatic cookie handling with session support
- **Redirect Control**: Configure redirect behavior
- **SSL/TLS Options**: Skip verification for development/testing

## 📦 Installation

```bash
go get github.com/dvmxk/go-requests
```

## 🚀 Quick Start

### Basic GET Request

```go
package main

import (
    "fmt"
    "log"
    
    "github.com/dvmxk/go-requests"
)

func main() {
    response, err := requests.Get("https://example.com/", nil)
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("Status: %d\n", response.StatusCode)
    fmt.Printf("Body: %s\n", response.Body)
}
```

### POST Request with JSON

```go
package main

import (
    "fmt"
    "log"
    
    "github.com/dvmxk/go-requests"
)

func main() {
    data := map[string]interface{}{
        "name":  "Alice",
        "email": "alice@example.com",
        "age":   28,
    }
    
    params := &requests.Params{
        Json: data,
    }
    
    response, err := requests.Post("https://example.com/", params)
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("Status: %d\n", response.StatusCode)
    fmt.Printf("Response: %s\n", response.Body)
}
```

## 📖 Usage Examples

### Form Data POST

```go
formData := map[string]string{
    "username": "johndoe",
    "password": "secret123",
}

params := &requests.Params{
    Data: formData,
}

response, err := requests.Post("https://example.com/", params)
```

### Custom Headers and Cookies

```go
params := &requests.Params{
    Headers: map[string]string{
        "Authorization": "Bearer your-token-here",
        "User-Agent":   "MyApp/1.0",
    },
    Cookies: map[string]string{
        "session_id": "abc123xyz",
    },
}

response, err := requests.Get("https://example.com/", params)
```

### Using Sessions

Sessions automatically handle cookies and maintain state across requests:

```go
// Create a session
session := requests.Session()

// Login
loginData := map[string]string{
    "username": "user@example.com",
    "password": "password123",
}

loginParams := &requests.Params{
    Data: loginData,
}

loginResp, err := session.Post("https://example.com/login", loginParams)
if err != nil {
    log.Fatal(err)
}

// Make authenticated request (cookies are automatically included)
profileResp, err := session.Get("https://example.com/profile", nil)
if err != nil {
    log.Fatal(err)
}

fmt.Printf("Profile: %s\n", profileResp.Body)
```

### Advanced Configuration

```go
verify := false
params := &requests.Params{
    Json:    data,
    Proxy:   "http://proxy.example.com:8080",
    Timeout: 60 * time.Second,
    Verify:  &verify, // Skip SSL verification
    Headers: map[string]string{
        "Custom-Header": "value",
    },
}

response, err := requests.Post("https://api.example.com/endpoint", params)
```

### Streaming Large Responses

```go
params := &requests.Params{
    Stream: true, // Response body will be io.ReadCloser
}

response, err := requests.Get("https://example.com/large-file", params)
if err != nil {
    log.Fatal(err)
}

// response.Body is now io.ReadCloser - remember to close it!
defer response.Body.(io.ReadCloser).Close()

// Process the stream...
```

## 🔧 API Reference

### HTTP Methods

All HTTP methods are available both as package-level functions (using default session) and as session methods:

- `Get(url, params)` / `session.Get(url, params)`
- `Post(url, params)` / `session.Post(url, params)`
- `Put(url, params)` / `session.Put(url, params)`
- `Patch(url, params)` / `session.Patch(url, params)`
- `Delete(url, params)` / `session.Delete(url, params)`

### Params Structure

```go
type Params struct {
    Data           interface{}       // Request body ([]byte, string, or map[string]string)
    Json           interface{}       // Data to be JSON-encoded
    Proxy          string            // Proxy URL
    Stream         bool              // Return response as stream
    Verify         *bool             // SSL verification (default: true)
    Cookies        map[string]string // HTTP cookies
    Headers        map[string]string // HTTP headers
    Timeout        time.Duration     // Request timeout (default: 30s)
    AllowRedirects *bool             // Follow redirects (default: true)
}
```

### Response Structure

```go
type Response struct {
    Body       interface{}    // Response body (string or io.ReadCloser)
    Cookies    []*http.Cookie // Response cookies
    Headers    http.Header    // Response headers
    StatusCode int            // HTTP status code
}
```

## 🤝 Contributing

Contributions are welcome!

**For Now:**
- **Small fixes/improvements**: Feel free to open a Pull Request
- **Major changes**: Please open an Issue first to discuss
- **Questions**: Use GitHub Issues or Discussions

**Simple Contribution Steps:**
1. Fork this repository
2. Make your changes
3. Submit a Pull Request with a clear description

I'll do my best to review and respond to contributions.

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- Inspired by Python's [requests](https://requests.readthedocs.io/) library
- Built with ❤️ for the Go community

## 📞 Support

If you have any questions or run into issues, please [open an issue](https://github.com/dvmxk/go-requests/issues) on GitHub.

---

**Star ⭐ this repository if you find it helpful!**
