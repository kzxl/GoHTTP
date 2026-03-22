/*
Package gohttp provides a fluent, chainable HTTP client with middleware
support, built-in retry with exponential backoff, and convenient response
parsing — all built on top of Go's net/http with zero external dependencies.

# Quick Start

	// Simple GET
	resp, err := gohttp.Get("https://api.example.com/users").Do()
	fmt.Println(resp.String())

	// JSON API with auth
	client := gohttp.NewClient(
	    gohttp.WithBaseURL("https://api.example.com"),
	    gohttp.WithTimeout(10 * time.Second),
	)

	resp, err := client.Get("/users").
	    BearerToken("my-token").
	    Query("page", "1").
	    Do()

	var users []User
	resp.JSON(&users)

# POST with JSON Body

	resp, err := client.Post("/users").
	    BodyJSON(map[string]string{
	        "name":  "John",
	        "email": "john@example.com",
	    }).
	    Do()

# Middleware Chain

GoHTTP supports a middleware pattern similar to Express.js or Go's
http.Handler chains. Each middleware wraps the underlying
transport function, allowing you to add logging, auth headers,
error handling, and custom behavior:

	client := gohttp.NewClient(
	    gohttp.WithMiddleware(gohttp.LoggingMiddleware()),
	    gohttp.WithMiddleware(gohttp.UserAgentMiddleware("MyApp/1.0")),
	    gohttp.WithMiddleware(gohttp.ErrorOnStatusMiddleware(400)),
	)

# Retry with Backoff

Built-in retry support with exponential backoff, jitter, and
configurable predicates:

	client := gohttp.NewClient(
	    gohttp.WithRetry(
	        gohttp.RetryMaxAttempts(5),
	        gohttp.RetryInitialDelay(200 * time.Millisecond),
	        gohttp.RetryMaxDelay(10 * time.Second),
	        gohttp.RetryWithJitter(true),
	    ),
	)

By default, retries occur on network errors and HTTP 5xx/429 responses.
Use RetryIf to customize the retry predicate.

# Response Handling

	resp.StatusCode         // int
	resp.IsSuccess()        // true if 2xx
	resp.IsError()          // true if >= 400
	resp.String()           // body as string
	resp.Bytes()            // body as []byte
	resp.JSON(&target)      // unmarshal JSON into struct
	resp.Header("X-Key")    // get specific header
	resp.ContentType()      // parsed content type
*/
package gohttp
