# ProxyLimited

A small Go learning project: an HTTP API gateway with reverse proxy and rate limiting.

## Description

This project accepts HTTP requests on one port, checks the request rate by client IP, and then proxies allowed requests to an upstream server.

It is a compact educational example demonstrating:

- `net/http`
- reverse proxy
- middleware
- rate limiting
- concurrent access to shared state

## Features

- Reverse proxy based on `httputil.NewSingleHostReverseProxy`
- IP-based request limiting
- Automatic cleanup of old clients to prevent memory leaks
- Middleware that validates requests before proxying
- Simple and readable project structure

## How It Works

1. A client sends a request to the gateway
2. Middleware extracts the client IP
3. The rate limiter checks whether the request is allowed
4. If allowed, the request is forwarded to the upstream server
5. The response is returned back to the client

## Project Structure

- `main.go` — application entry point and server startup
- `proxy.go` — reverse proxy creation
- `limiter.go` — rate limiter implementation
- `middlewayre.go` — request limiting middleware
- `go.mod` — Go module definition

## Running the Project

### Requirements
- Go 1.26+

### Steps
1. Start an upstream server on `http://localhost:8081`
2. Run this project
3. Send requests to `http://localhost:8080`

## Configuration

In the current version, the main parameters are hardcoded in the source:

- `listenAddr = ":8080"`
- `upstreamURL = "http://localhost:8081"`
- `refillRate = 2`
- `capacity = 5`

## Example Behavior

If the rate limit is exceeded, the server responds with:

```json
HTTP/1.1 429 Too Many Requests
Content-Type: text/plain; charset=utf-8

Too many requests
```