# URL Shortener

A high-performance URL shortener service built with Go, featuring PostgreSQL for data persistence and Redis for caching. This project provides a simple and efficient way to shorten URLs with analytics tracking.

## Features

- **URL Shortening**: Convert long URLs into short, shareable codes
- **Duplicate Handling**: Automatically reuses existing short codes for duplicate URLs
- **Visit Tracking**: Track and display visit counts for each shortened URL
- **Caching**: Redis-based caching for improved performance
- **Docker Support**: Easy deployment with Docker Compose
- **RESTful API**: Clean API endpoints for integration

## Prerequisites

- Go 1.21 or later
- PostgreSQL
- Redis
- Docker and Docker Compose (optional, for containerized deployment)

## Installation

1. Clone the repository:

   ```bash
   git clone https://github.com/yourusername/url-shortner.git
   cd url-shortner
   ```

2. Install dependencies:

   ```bash
   go mod download
   ```

3. Set up environment variables by creating a `.env` file:

   ```env
   POSTGRESQL_URL=postgres://username:password@localhost:5432/urlshortener?sslmode=disable
   REDIS_URL=redis://localhost:6379
   ```

4. Run the application:
   ```bash
   go run main.go
   ```

The server will start on port 80.

## Docker Deployment

1. Ensure Docker and Docker Compose are installed
2. Run the application with Docker Compose:
   ```bash
   docker-compose up --build
   ```

This will start the Go application along with PostgreSQL and Redis containers.

## API Endpoints

### Shorten URL

**POST** `/shorten`

Creates a short code for the provided URL. If the URL already exists, returns the existing short code.

**Request Body:**

```json
{
  "url": "https://example.com/very/long/url"
}
```

**Response:**

```json
{
  "success": true,
  "message": "URL Saved Successfully",
  "data": {
    "Short_Code": "abc123",
    "Original_url": "https://example.com/very/long/url"
  }
}
```

### Redirect to Original URL

**GET** `/{code}`

Redirects to the original URL and increments the visit counter.

**Example:** `GET /abc123` → Redirects to `https://example.com/very/long/url`

### Get URL Statistics

**GET** `/stats/{code}`

Retrieves visit statistics for a short code.

**Response:**

```json
{
  "success": true,
  "message": "Visits retrieved successfully",
  "data": {
    "short_code": "abc123",
    "original_url": "https://example.com/very/long/url",
    "visits": 42
  }
}
```

## Usage Examples

### Shorten a URL

```bash
curl -X POST http://localhost/shorten \
  -H "Content-Type: application/json" \
  -d '{"url": "https://www.example.com/some/very/long/path"}'
```

### Access Shortened URL

```bash
curl -L http://localhost/abc123
```

### Get Statistics

```bash
curl http://localhost/stats/abc123
```

## Project Structure

```
url-shortner/
├── config/          # Configuration management
├── database/        # Database connections (PostgreSQL & Redis)
├── handlers/        # HTTP request handlers
├── models/          # Data models and entities
├── repository/      # Data access layer
├── services/        # Business logic layer
├── utils/           # Utility functions
├── docker-compose.yml
├── go.mod
├── go.sum
├── main.go
└── README.md
```

## Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Future Enhancements

- User authentication and custom short codes
- URL expiration dates
- Advanced analytics and reporting
- Rate limiting
- API versioning
