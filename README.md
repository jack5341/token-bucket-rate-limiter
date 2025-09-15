# Rate Limiter

A high-performance token bucket rate limiter implemented in Go that provides per-client rate limiting for HTTP services.

## Overview

This rate limiter uses the token bucket algorithm to control request rates per client IP address. Each client gets their own token bucket that refills at a specified rate, allowing for burst traffic while maintaining overall rate limits.

## Features

- **Token Bucket Algorithm**: Implements the industry-standard token bucket rate limiting
- **Per-Client Limiting**: Each client IP address gets its own rate limiter
- **Concurrent Safe**: Uses Go's `sync.Map` and mutexes for thread-safe operations
- **Configurable**: Set custom fill rates and bucket capacities via command line
- **HTTP Integration**: Built-in HTTP server with rate limiting middleware

## Architecture

### Core Components

1. **RateLimiter**: Implements the token bucket algorithm
   - `tokens`: Current available tokens
   - `fillRate`: Tokens added per second
   - `capacity`: Maximum bucket size
   - `lastFill`: Last refill timestamp

2. **LimiterManager**: Manages multiple rate limiters
   - Uses `sync.Map` for concurrent access
   - Creates new limiters on-demand per client

3. **HTTP Server**: Provides rate-limited endpoint
   - Single endpoint (`/`) with rate limiting
   - Returns `429 Too Many Requests` when limit exceeded
   - Returns `200 OK` when request allowed

## Usage

### Running the Server

```bash
go run main.go <fillRate> <capacity>
```

**Parameters:**
- `fillRate`: Number of tokens added per second
- `capacity`: Maximum number of tokens the bucket can hold

**Example:**
```bash
go run main.go 10 100
```
This allows 10 requests per second with a burst capacity of 100 requests.

### Testing the Rate Limiter

```bash
# Test with curl
curl http://localhost:8080/

# Test rate limiting with multiple requests
for i in {1..20}; do curl -w "%{http_code}\n" http://localhost:8080/; done
```

## How It Works

1. **Client Identification**: Each request is identified by its IP address (`r.RemoteAddr`)
2. **Token Bucket**: Each client gets a dedicated token bucket
3. **Token Refill**: Tokens are continuously refilled based on elapsed time
4. **Request Processing**: Each request consumes one token
5. **Rate Limiting**: Requests are rejected when no tokens are available

### Token Bucket Algorithm

- Tokens are added to the bucket at a constant rate (`fillRate` per second)
- Each request consumes exactly one token
- The bucket can hold up to `capacity` tokens (burst allowance)
- When the bucket is empty, requests are rejected with HTTP 429

## Example Scenarios

### Scenario 1: Normal Operation
- Fill Rate: 10 tokens/second
- Capacity: 100 tokens
- Client can make up to 100 requests immediately (burst)
- Then limited to 10 requests per second

### Scenario 2: Rate Limited
- Client exceeds rate limit
- Server returns `429 Too Many Requests`
- Client must wait for tokens to refill

## Requirements

- Go 1.23.1 or later
- No external dependencies (uses only Go standard library)

## License

This project is open source and available under the MIT License.
