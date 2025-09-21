# Proxy Cache

## API Endpoints

### `GET /fetch`

Fetches a URL with caching support.

**Parameters:**
- `url` (required) - The URL to fetch

**Examples:**
```bash
# Fetch with full URL
curl "http://localhost:8181/fetch?url=https://httpbin.org/json"

# Fetch with auto-HTTPS (httpbin.org becomes https://httpbin.org)
curl "http://localhost:8181/fetch?url=httpbin.org/json"
```

**Response:**
- **200 OK** - Returns the fetched content
- **500 Internal Server Error** - Fetch failed

### `GET /stats`

Returns cache statistics.

**Example:**
```bash
curl http://localhost:8181/stats
```

**Response:**
```json
{
  "hits": 42,
  "misses": 13
}
```

### `POST /clear`

Clears the cache (currently logs request only).

**Example:**
```bash
curl -X POST http://localhost:8181/clear
```

**Response:**
```json
{
  "message": "cache cleared"
}
```

**Response:**
```
OK
```

## Local Development

### Prerequisites
- Go 1.25 

### Running Locally

```bash
# Clone the repository
git clone <repository-url>
cd proxy-cache

# Run the server
go run main.go
```

### Running Tests

```bash
go test ./...
go test -cover ./...
```

## Docker

### Build and Run with Docker

```bash
docker build -t proxy-cache .
docker run -p 8181:8181 proxy-cache
docker run -p 3000:3000 -e PORT=3000 proxy-cache
```

## Configuration

The service can be configured using environment variables:

- `PORT` - Server port (default: 8181)

## Architecture

```
├── main.go                 # Application entry point
├── server/                 # HTTP server and handlers
│   ├── server.go          # Server implementation
│   └── server_test.go     # Integration tests
├── cache/                 # Caching logic
│   ├── cache.go          # Cache implementation
│   ├── stats.go          # Statistics tracking
│   ├── entry.go          # Cache entry structure
│   └── *_test.go         # Unit tests
├── http/                  # HTTP client
│   └── client.go         # HTTP fetching logic
└── Dockerfile            # Container definition
```