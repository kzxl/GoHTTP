> [!WARNING]
> **Moved & Archived**: This repository has been consolidated into **[kzxl/ZeroGo](https://github.com/kzxl/ZeroGo)** (MIT License, 0 external dependencies) as part of the **[ZeroUniverse](https://github.com/kzxl/ZeroUniverse)** ecosystem.
>
> - **New import path(s)**: `github.com/kzxl/ZeroGo/httpclient`
> - **Migration**: Replace `github.com/kzxl/gohttp` with `github.com/kzxl/ZeroGo` packages.
> - This repository is archived and read-only. All ongoing development continues in [`kzxl/ZeroGo`](https://github.com/kzxl/ZeroGo).

---
# 🌐 GoHTTP — Fluent HTTP Client for Go

> **Chainable API, middleware support, built-in retry — zero dependencies.**

[![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go)](https://go.dev)
[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](LICENSE)

GoHTTP provides a **fluent, chainable HTTP client** with middleware chain, retry with exponential backoff, and convenient response parsing — all built on top of Go's `net/http` with **zero external dependencies**.

---

## 📦 Features

| Feature | Description |
|---------|-------------|
| **Fluent API** | Chainable `Get(url).Header(...).Query(...).Do()` |
| **JSON Support** | Auto marshal/unmarshal request & response bodies |
| **Middleware Chain** | Logging, auth, custom headers, error handling |
| **Retry** | Exponential backoff with jitter, custom predicates |
| **Base URL** | Set once, use relative paths |
| **Auth Built-in** | Bearer token, Basic auth helpers |
| **Form Data** | URL-encoded form body support |
| **Context** | Cancellation and timeout support |
| **Package-Level** | `gohttp.Get(url).Do()` — no client setup needed |
| **Zero Dependencies** | Only Go standard library |

---

## 🚀 Quick Start

```bash
go get github.com/kzxl/gohttp
```

### Simple GET

```go
resp, err := gohttp.Get("https://api.example.com/users").Do()
fmt.Println(resp.String())
```

### JSON API with Auth

```go
client := gohttp.NewClient(
    gohttp.WithBaseURL("https://api.example.com"),
    gohttp.WithDefaultHeader("Accept", "application/json"),
)

resp, err := client.Get("/users").
    BearerToken("my-token").
    Query("page", "1").
    Query("limit", "20").
    Do()

var users []User
resp.JSON(&users)
```

### POST with JSON Body

```go
resp, err := client.Post("/users").
    BodyJSON(map[string]string{
        "name":  "John",
        "email": "john@example.com",
    }).
    Do()
```

### Retry + Middleware

```go
client := gohttp.NewClient(
    gohttp.WithTimeout(10 * time.Second),
    gohttp.WithRetry(
        gohttp.RetryMaxAttempts(3),
        gohttp.RetryInitialDelay(200 * time.Millisecond),
        gohttp.RetryWithJitter(true),
    ),
    gohttp.WithMiddleware(gohttp.LoggingMiddleware()),
    gohttp.WithMiddleware(gohttp.UserAgentMiddleware("MyApp/1.0")),
)

resp, err := client.Get("/api/data").Do()
```

---

## 📖 API Reference

### Client Options

```go
gohttp.WithBaseURL("https://api.example.com")
gohttp.WithTimeout(30 * time.Second)
gohttp.WithDefaultHeader("X-API-Key", "secret")
gohttp.WithMiddleware(gohttp.LoggingMiddleware())
gohttp.WithRetry(gohttp.RetryMaxAttempts(5))
gohttp.WithHTTPClient(customHTTPClient)
```

### Request Builder

```go
req.Header("X-Custom", "value")       // set header
req.Headers(map[string]string{...})   // set multiple headers
req.BearerToken("token")             // Authorization: Bearer token
req.BasicAuth("user", "pass")        // Authorization: Basic ...
req.Query("key", "value")            // add query param
req.Queries(map[string]string{...})  // add multiple query params
req.BodyJSON(struct)                 // JSON body + Content-Type
req.BodyForm(map[string]string{...}) // form-encoded body
req.BodyString("raw text")          // raw string body
req.Body(io.Reader)                 // raw reader body
req.WithContext(ctx)                // context for cancellation
req.Do()                            // execute and return response
```

### Response

```go
resp.StatusCode                    // int
resp.IsSuccess()                   // 2xx
resp.IsError()                     // >= 400
resp.String()                      // body as string
resp.Bytes()                       // body as []byte
resp.JSON(&target)                 // unmarshal into struct
resp.Header("Content-Type")      // specific header
resp.ContentType()                // parsed content type
```

### Built-in Middlewares

```go
gohttp.LoggingMiddleware()                    // log method, URL, status, duration
gohttp.UserAgentMiddleware("MyApp/1.0")       // set User-Agent
gohttp.HeaderMiddleware(map[string]string{})  // add default headers
gohttp.ErrorOnStatusMiddleware(400)           // error on >= 400
```

---

## 🏗️ Architecture

```
Client
  ├── BaseURL + Default Headers
  ├── Middleware Chain
  │     ├── Logging
  │     ├── User-Agent
  │     └── Custom...
  ├── Retry (exponential backoff + jitter)
  └── http.Client (net/http)

Request Builder
  ├── Method (GET/POST/PUT/PATCH/DELETE/HEAD)
  ├── Headers + Query Params
  ├── Body (JSON/Form/String/Reader)
  └── Do() → Response
```

---

## 📄 License

Apache License 2.0 — See [LICENSE](LICENSE) for details.

---

<p align="center">
  <strong>🌐 HTTP requests, the Go way.</strong>
</p>
