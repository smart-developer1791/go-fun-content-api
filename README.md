# Go Fun Content API 🚀

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat-square&logo=go)](https://golang.org/)
[![Gin Framework](https://img.shields.io/badge/Gin-1.9.1-00ADD8?style=flat-square&logo=go)](https://gin-gonic.com/)
[![Render](https://img.shields.io/badge/Deploy%20on-Render-46E3B7?style=flat-square&logo=render)](https://render.com)

A fun and feature-rich REST API built with Go that fetches random quotes, jokes, and facts from multiple public APIs. This project demonstrates modern Go web development practices using the Gin framework, rate limiting, and statistics tracking.

## Features

- ✨ **Quotes** - Fetch random quotes (tag route is kept for compatibility)
- 😂 **Jokes** - Get random jokes or jokes by category (Programming, Misc, Dark, etc.)
- 📚 **Facts** - Discover interesting random facts
- 🎲 **Random Content** - Get random quotes, jokes, or facts
- 📊 **Statistics** - Track API usage and performance metrics
- 🔒 **Rate Limiting** - 100 requests per minute per IP
- 🌐 **CORS** - Enabled for frontend integration
- 💚 **Health Check** - Monitor API status
- 🚀 **Ready for Deployment** - Configured for Render.com

## Tech Stack

- **Go 1.21+** - Programming language
- **Gin** - High-performance web framework
- **ulule/limiter** - Rate limiting middleware
- **Tailwind CSS** - Modern UI framework for the frontend
- **Public APIs:**
  - [Zen Quotes API](https://zenquotes.io/) - Quotes
  - [JokeAPI](https://v2.jokeapi.dev/) - Jokes
  - [Useless Facts API](https://uselessfacts.jsph.pl/) - Random facts

## Getting Started

### Prerequisites

- Go 1.21 or higher installed on your system
- Git

### Installation

1. Clone the repository:
```bash
git clone https://github.com/smart-developer1791/go-fun-content-api
cd go-fun-content-api
```

2. Install dependencies:
```bash
go mod tidy
```

3. Run the application:
```bash
go run .
```

The server will start on `http://localhost:8080` by default.

### Environment Variables

- `PORT` - Server port (default: 8080)
- `GIN_MODE` - Gin mode: `debug` or `release` (default: debug)

## API Endpoints

### Health Check
```http
GET /health
```

**Response:**
```json
{
  "status": "healthy",
  "service": "Go Fun Content API",
  "version": "2.0.0",
  "time": "2024-01-01T12:00:00Z",
  "features": ["quotes", "jokes", "facts"]
}
```

### Statistics
```http
GET /stats
```

**Response:**
```json
{
  "total_requests": 150,
  "quotes_fetched": 50,
  "jokes_fetched": 60,
  "facts_fetched": 40,
  "uptime": "2h30m15s",
  "started_at": "2024-01-01T10:00:00Z"
}
```

### Quotes

#### Get Random Quote
```http
GET /quote
```

**Response:**
```json
{
  "quote": {
    "content": "The only way to do great work is to love what you do.",
    "author": "Steve Jobs",
    "length": 57
  },
  "cached": false
}
```

#### Get Quote by Tag
```http
GET /quote/:tag
```

**Examples:**
```http
GET /quote/motivation
GET /quote/success
GET /quote/wisdom
```

> Note: The current quote provider (`zenquotes.io`) does not support tag filtering.  
> `/quote/:tag` currently returns a random quote and ignores the tag.

#### Get Multiple Quotes
```http
GET /quotes?limit=5
```

**Query Parameters:**
- `limit` - Number of quotes to fetch (default: 5, max: 20)

**Response:**
```json
{
  "quotes": [
    {
      "_id": "quote-id-1",
      "content": "Quote 1...",
      "author": "Author 1",
      "tags": ["tag1"],
      "length": 50
    }
  ],
  "count": 1
}
```

### Jokes

#### Get Random Joke
```http
GET /joke
```

**Response:**
```json
{
  "joke": {
    "category": "Programming",
    "type": "single",
    "joke": "Why do programmers prefer dark mode? Because light attracts bugs!",
    "flags": {
      "nsfw": false,
      "religious": false,
      "political": false,
      "racist": false,
      "sexist": false,
      "explicit": false
    },
    "id": 123,
    "safe": true,
    "lang": "en"
  },
  "cached": false
}
```

#### Get Joke by Category
```http
GET /joke/:category
```

**Available Categories:**
- `Any` - Random joke
- `Programming` - Programming jokes
- `Misc` - Miscellaneous jokes
- `Dark` - Dark humor
- `Pun` - Puns
- `Spooky` - Spooky jokes
- `Christmas` - Christmas jokes

**Example:**
```http
GET /joke/Programming
```

### Facts

#### Get Random Fact
```http
GET /fact
```

**Response:**
```json
{
  "fact": {
    "text": "Octopuses have three hearts and blue blood."
  },
  "cached": false
}
```

### Random Content

#### Get Random Content
```http
GET /random
GET /random?type=quote
GET /random?type=joke
GET /random?type=fact
```

**Query Parameters:**
- `type` - Content type: `quote`, `joke`, `fact`, or `random` (default: random)

**Response:**
```json
{
  "type": "joke",
  "data": {
    "category": "Programming",
    "type": "single",
    "joke": "..."
  }
}
```

## Example Usage

### Using curl

```bash
# Health check
curl http://localhost:8080/health

# Get a random quote
curl http://localhost:8080/quote

# Compatibility route (currently returns a random quote)
curl http://localhost:8080/quote/motivation

# Get a programming joke
curl http://localhost:8080/joke/Programming

# Get a random fact
curl http://localhost:8080/fact

# Get random content
curl http://localhost:8080/random

# Get statistics
curl http://localhost:8080/stats
```

### Using JavaScript (fetch)

```javascript
// Get random quote
fetch('https://go-fun-content-api.onrender.com/quote')
  .then(res => res.json())
  .then(data => console.log(data.quote.content));

// Get a joke
fetch('https://go-fun-content-api.onrender.com/joke')
  .then(res => res.json())
  .then(data => console.log(data.joke.joke || data.joke.setup));

// Get random fact
fetch('https://go-fun-content-api.onrender.com/fact')
  .then(res => res.json())
  .then(data => console.log(data.fact.text));

// Get statistics
fetch('https://go-fun-content-api.onrender.com/stats')
  .then(res => res.json())
  .then(data => console.log(`Total requests: ${data.total_requests}`));
```

## Rate Limiting

The API implements rate limiting to ensure fair usage:
- **Limit:** 100 requests per minute per IP address
- **Headers:** Rate limit information is included in response headers:
  - `X-RateLimit-Limit` - Maximum requests allowed
  - `X-RateLimit-Remaining` - Remaining requests in current window
  - `X-RateLimit-Reset` - Unix timestamp when the rate limit resets

When the rate limit is exceeded, the API returns a `429 Too Many Requests` status.

## Frontend UI

The project includes a Tailwind CSS frontend accessible at:
- `http://localhost:8080/` (main UI)
- `http://localhost:8080/ui` (alias route)

The UI provides an interactive interface to explore API endpoints.

## Deployment on Render.com

This project includes a `render.yaml` file for easy deployment on Render.com.

### Steps:

1. Push your code to GitHub
2. Go to [Render.com](https://render.com) and create a new account or sign in
3. Click "New +" → "Blueprint"
4. Connect your GitHub repository
5. Render will automatically detect the `render.yaml` file
6. Click "Apply" to deploy

The application will be available at `https://go-fun-content-api.onrender.com`

### Manual Deployment

If you prefer manual setup:

1. Create a new Web Service on Render
2. Connect your GitHub repository
3. Set:
   - **Build Command:** `go mod tidy && go build -o server`
   - **Start Command:** `./server`
   - **Environment:** Go
   - **Environment Variables:**
     - `PORT`: 8080
     - `GIN_MODE`: release

## Project Structure

```
go-fun-content-api/
├── main.go          # Main application file
├── go.mod           # Go module dependencies
├── go.sum           # Dependency checksums (auto-generated)
├── render.yaml      # Render.com deployment configuration
├── .gitignore       # Git ignore rules
├── static/          # Static files directory
│   └── index.html   # Tailwind UI frontend
└── README.md        # This file
```

## Development

### Running Tests

```bash
go test ./...
```

### Building

```bash
go build -o server
./server
```

## Quote Tag Compatibility

The endpoint `GET /quote/:tag` is preserved for compatibility, but the active provider (`zenquotes.io`) does not support tag-based filtering.

## Available Joke Categories

- `Any` - Random joke from any category
- `Programming` - Programming-related jokes
- `Misc` - Miscellaneous jokes
- `Dark` - Dark humor (use with caution)
- `Pun` - Puns and wordplay
- `Spooky` - Spooky/scary jokes
- `Christmas` - Christmas-themed jokes

## Contributing

Feel free to fork this project and submit pull requests for any improvements!

## Acknowledgments

- [Zen Quotes API](https://zenquotes.io/) for providing the quotes data
- [JokeAPI](https://v2.jokeapi.dev/) for providing jokes
- [Useless Facts API](https://uselessfacts.jsph.pl/) for providing random facts
- [Gin Web Framework](https://gin-gonic.com/) for the excellent web framework
- [ulule/limiter](https://github.com/ulule/limiter) for rate limiting
- [Tailwind CSS](https://tailwindcss.com/) for the beautiful UI framework
- [Render.com](https://render.com/) for hosting platform

---

## Deploy in 10 seconds

[![Deploy to Render](https://render.com/images/deploy-to-render-button.svg)](https://render.com/deploy)
