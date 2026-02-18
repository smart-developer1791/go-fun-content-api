package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/ulule/limiter/v3"
	"github.com/ulule/limiter/v3/drivers/store/memory"
)

// Quote represents a quote from the API
type Quote struct {
	ID      string   `json:"_id,omitempty"`
	Content string   `json:"content,omitempty"`
	Author  string   `json:"author,omitempty"`
	Tags    []string `json:"tags,omitempty"`
	Length  int      `json:"length,omitempty"`
	// Zen Quotes format
	Q string `json:"q,omitempty"`
	A string `json:"a,omitempty"`
}

// Joke represents a joke from the API
type Joke struct {
	Category string    `json:"category"`
	Type     string    `json:"type"`
	Joke     string    `json:"joke,omitempty"`
	Setup    string    `json:"setup,omitempty"`
	Delivery string    `json:"delivery,omitempty"`
	Flags    JokeFlags `json:"flags"`
	ID       int       `json:"id"`
	Safe     bool      `json:"safe"`
	Lang     string    `json:"lang"`
}

// JokeFlags represents joke flags
type JokeFlags struct {
	NSFW      bool `json:"nsfw"`
	Religious bool `json:"religious"`
	Political bool `json:"political"`
	Racist    bool `json:"racist"`
	Sexist    bool `json:"sexist"`
	Explicit  bool `json:"explicit"`
}

// Fact represents a random fact
type Fact struct {
	Text string `json:"text"`
}

// QuoteResponse represents the response structure
type QuoteResponse struct {
	Quote  Quote `json:"quote"`
	Cached bool  `json:"cached"`
}

// JokeResponse represents joke response
type JokeResponse struct {
	Joke   Joke `json:"joke"`
	Cached bool `json:"cached"`
}

// FactResponse represents fact response
type FactResponse struct {
	Fact   Fact `json:"fact"`
	Cached bool `json:"cached"`
}

// StatsResponse represents API statistics
type StatsResponse struct {
	TotalRequests int64     `json:"total_requests"`
	QuotesFetched int64     `json:"quotes_fetched"`
	JokesFetched  int64     `json:"jokes_fetched"`
	FactsFetched  int64     `json:"facts_fetched"`
	Uptime        string    `json:"uptime"`
	StartedAt     time.Time `json:"started_at"`
}

var (
	quotesAPIURL = "https://zenquotes.io/api/random"
	jokesAPIURL  = "https://v2.jokeapi.dev/joke/Any?safe-mode"
	factsAPIURL  = "https://uselessfacts.jsph.pl/api/v2/facts/random"
	httpClient   = &http.Client{
		Timeout: 10 * time.Second,
	}

	cache       = make(map[string]interface{})
	cacheMutex  = sync.RWMutex{}
	cacheExpiry = 5 * time.Minute

	// Statistics
	stats = struct {
		sync.RWMutex
		totalRequests int64
		quotesFetched int64
		jokesFetched  int64
		factsFetched  int64
		startedAt     time.Time
	}{
		startedAt: time.Now(),
	}

	rateLimiter *limiter.Limiter
)

func main() {
	// Initialize rate limiter (100 requests per minute)
	rate, err := limiter.NewRateFromFormatted("100-M")
	if err != nil {
		log.Fatal("Failed to create rate limiter:", err)
	}
	store := memory.NewStore()
	rateLimiter = limiter.New(store, rate)

	// Set Gin mode
	ginMode := os.Getenv("GIN_MODE")
	if ginMode == "" {
		ginMode = "debug"
	}
	gin.SetMode(ginMode)

	// Set up Gin router
	router := gin.New()

	// Middleware
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	router.Use(corsMiddleware())
	router.Use(rateLimitMiddleware())
	router.Use(requestCounterMiddleware())

	// Routes
	serveIndex := func(c *gin.Context) {
		c.File("./static/index.html")
	}
	router.GET("/", serveIndex)
	router.GET("/ui", serveIndex)
	router.GET("/health", healthCheck)
	router.GET("/stats", getStats)

	// Quote endpoints
	router.GET("/quote", getRandomQuote)
	router.GET("/quote/:tag", getQuoteByTag)
	router.GET("/quotes", getMultipleQuotes)

	// Joke endpoints
	router.GET("/joke", getRandomJoke)
	router.GET("/joke/:category", getJokeByCategory)

	// Fact endpoints
	router.GET("/fact", getRandomFact)

	// Combined endpoint
	router.GET("/random", getRandomContent)

	// Static files
	router.Static("/static", "./static")

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	log.Printf("Rate limit: 100 requests per minute")
	if err := router.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

// healthCheck returns server health status
func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":   "healthy",
		"service":  "Go Fun Content API",
		"version":  "2.0.0",
		"time":     time.Now().Format(time.RFC3339),
		"features": []string{"quotes", "jokes", "facts"},
	})
}

// getRandomQuote fetches a random quote from the API
func getRandomQuote(c *gin.Context) {
	quote, err := fetchQuote(quotesAPIURL)
	if err != nil {
		log.Printf("Error fetching quote: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to fetch quote",
			"details": err.Error(),
		})
		return
	}

	stats.Lock()
	stats.quotesFetched++
	stats.Unlock()

	c.JSON(http.StatusOK, QuoteResponse{
		Quote:  quote,
		Cached: false,
	})
}

// getQuoteByTag fetches a quote filtered by tag
// Note: Zen Quotes API doesn't support tags, so this returns a random quote
func getQuoteByTag(c *gin.Context) {
	tag := c.Param("tag")
	// Zen Quotes API doesn't support tag filtering, so we just get a random quote
	// The tag parameter is kept for API compatibility but ignored
	_ = tag

	quote, err := fetchQuote(quotesAPIURL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to fetch quote",
			"details": err.Error(),
		})
		return
	}

	stats.Lock()
	stats.quotesFetched++
	stats.Unlock()

	c.JSON(http.StatusOK, QuoteResponse{
		Quote:  quote,
		Cached: false,
	})
}

// getMultipleQuotes fetches multiple random quotes
func getMultipleQuotes(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "5")
	limit := 5
	if parsedLimit, err := fmt.Sscanf(limitStr, "%d", &limit); err != nil || parsedLimit != 1 {
		limit = 5
	}
	if limit > 20 {
		limit = 20 // Cap at 20 quotes
	}
	if limit < 1 {
		limit = 1
	}

	// Zen Quotes API returns one quote per request, so we fetch multiple times
	var quotes []Quote
	for i := 0; i < limit; i++ {
		quote, err := fetchQuote(quotesAPIURL)
		if err != nil {
			log.Printf("Error fetching quote %d: %v", i+1, err)
			continue // Skip failed quotes
		}
		quotes = append(quotes, quote)
	}

	if len(quotes) == 0 {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch any quotes",
		})
		return
	}

	stats.Lock()
	stats.quotesFetched += int64(len(quotes))
	stats.Unlock()

	c.JSON(http.StatusOK, gin.H{
		"quotes": quotes,
		"count":  len(quotes),
	})
}

// fetchQuote makes HTTP request to quotes API
func fetchQuote(url string) (Quote, error) {
	var quote Quote

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return quote, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("User-Agent", "Go-Fun-Content-API/2.0")

	resp, err := httpClient.Do(req)
	if err != nil {
		return quote, fmt.Errorf("failed to fetch quote: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return quote, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return quote, fmt.Errorf("failed to read response: %w", err)
	}

	// Zen Quotes API returns an array, so try to parse as array first
	var quotes []Quote
	if err := json.Unmarshal(body, &quotes); err == nil && len(quotes) > 0 {
		quote = quotes[0]
		// Normalize Zen Quotes format to standard format
		if quote.Q != "" {
			quote.Content = quote.Q
			quote.Q = ""
		}
		if quote.A != "" {
			quote.Author = quote.A
			quote.A = ""
		}
		quote.Length = len(quote.Content)
		return quote, nil
	}

	// Try parsing as single quote object (for other APIs)
	if err := json.Unmarshal(body, &quote); err != nil {
		return quote, fmt.Errorf("failed to parse JSON: %w, body: %s", err, string(body))
	}

	// Normalize Zen Quotes format if present
	if quote.Q != "" && quote.Content == "" {
		quote.Content = quote.Q
		quote.Q = ""
	}
	if quote.A != "" && quote.Author == "" {
		quote.Author = quote.A
		quote.A = ""
	}
	if quote.Length == 0 && quote.Content != "" {
		quote.Length = len(quote.Content)
	}

	return quote, nil
}

// corsMiddleware adds CORS headers
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

// rateLimitMiddleware adds rate limiting
func rateLimitMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		context, err := rateLimiter.Get(c, c.ClientIP())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Rate limiter error",
			})
			c.Abort()
			return
		}

		c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", context.Limit))
		c.Header("X-RateLimit-Remaining", fmt.Sprintf("%d", context.Remaining))
		c.Header("X-RateLimit-Reset", fmt.Sprintf("%d", context.Reset))

		if context.Reached {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "Rate limit exceeded. Please try again later.",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// requestCounterMiddleware counts requests
func requestCounterMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		stats.Lock()
		stats.totalRequests++
		stats.Unlock()
		c.Next()
	}
}

// getStats returns API statistics
func getStats(c *gin.Context) {
	stats.RLock()
	totalRequests := stats.totalRequests
	quotesFetched := stats.quotesFetched
	jokesFetched := stats.jokesFetched
	factsFetched := stats.factsFetched
	startedAt := stats.startedAt
	stats.RUnlock()
	uptime := time.Since(startedAt)

	c.JSON(http.StatusOK, StatsResponse{
		TotalRequests: totalRequests,
		QuotesFetched: quotesFetched,
		JokesFetched:  jokesFetched,
		FactsFetched:  factsFetched,
		Uptime:        uptime.String(),
		StartedAt:     startedAt,
	})
}

// getRandomJoke fetches a random joke
func getRandomJoke(c *gin.Context) {
	joke, err := fetchJoke(jokesAPIURL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to fetch joke",
			"details": err.Error(),
		})
		return
	}

	stats.Lock()
	stats.jokesFetched++
	stats.Unlock()

	c.JSON(http.StatusOK, JokeResponse{
		Joke:   joke,
		Cached: false,
	})
}

// getJokeByCategory fetches a joke by category
func getJokeByCategory(c *gin.Context) {
	category := c.Param("category")
	url := fmt.Sprintf("https://v2.jokeapi.dev/joke/%s?safe-mode", category)

	joke, err := fetchJoke(url)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to fetch joke",
			"details": err.Error(),
		})
		return
	}

	stats.Lock()
	stats.jokesFetched++
	stats.Unlock()

	c.JSON(http.StatusOK, JokeResponse{
		Joke:   joke,
		Cached: false,
	})
}

// fetchJoke makes HTTP request to jokes API
func fetchJoke(url string) (Joke, error) {
	var joke Joke

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return joke, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("User-Agent", "Go-Fun-Content-API/2.0")
	req.Header.Set("Accept", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return joke, fmt.Errorf("failed to fetch joke: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return joke, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return joke, fmt.Errorf("failed to read response: %w", err)
	}

	if err := json.Unmarshal(body, &joke); err != nil {
		return joke, fmt.Errorf("failed to parse JSON: %w, body: %s", err, string(body))
	}

	return joke, nil
}

// getRandomFact fetches a random fact
func getRandomFact(c *gin.Context) {
	fact, err := fetchFact(factsAPIURL)
	if err != nil {
		log.Printf("Error fetching fact: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to fetch fact",
			"details": err.Error(),
		})
		return
	}

	stats.Lock()
	stats.factsFetched++
	stats.Unlock()

	c.JSON(http.StatusOK, FactResponse{
		Fact:   fact,
		Cached: false,
	})
}

// fetchFact makes HTTP request to facts API
func fetchFact(url string) (Fact, error) {
	var fact Fact

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return fact, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("User-Agent", "Go-Fun-Content-API/2.0")
	req.Header.Set("Accept", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return fact, fmt.Errorf("failed to fetch fact: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fact, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fact, fmt.Errorf("failed to read response: %w", err)
	}

	// Try to parse the response - the API might return different formats
	// API Ninjas returns: [{"fact": "fact text"}]
	var factArray []struct {
		Fact string `json:"fact"`
	}
	if err := json.Unmarshal(body, &factArray); err == nil && len(factArray) > 0 {
		fact.Text = factArray[0].Fact
		return fact, nil
	}

	// Try alternative format: {text: "fact"}
	var factResponse struct {
		Text string `json:"text"`
		ID   string `json:"id,omitempty"`
	}
	if err := json.Unmarshal(body, &factResponse); err == nil && factResponse.Text != "" {
		fact.Text = factResponse.Text
		return fact, nil
	}

	// Try alternative format: {fact: "fact"}
	var altFact struct {
		Fact string `json:"fact"`
	}
	if err := json.Unmarshal(body, &altFact); err == nil && altFact.Fact != "" {
		fact.Text = altFact.Fact
		return fact, nil
	}

	// Try v2 API format: {data: {text: "fact"}}
	var v2Fact struct {
		Data struct {
			Text string `json:"text"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &v2Fact); err == nil && v2Fact.Data.Text != "" {
		fact.Text = v2Fact.Data.Text
		return fact, nil
	}

	return fact, fmt.Errorf("failed to parse JSON: body: %s", string(body))
}

// getRandomContent returns random content (quote, joke, or fact)
func getRandomContent(c *gin.Context) {
	contentType := c.DefaultQuery("type", "random")

	var response gin.H

	switch contentType {
	case "quote":
		quote, err := fetchQuote(quotesAPIURL)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{
				"error":   "Failed to fetch quote",
				"details": err.Error(),
			})
			return
		}
		stats.Lock()
		stats.quotesFetched++
		stats.Unlock()
		response = gin.H{"type": "quote", "data": quote}

	case "joke":
		joke, err := fetchJoke(jokesAPIURL)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{
				"error":   "Failed to fetch joke",
				"details": err.Error(),
			})
			return
		}
		stats.Lock()
		stats.jokesFetched++
		stats.Unlock()
		response = gin.H{"type": "joke", "data": joke}

	case "fact":
		fact, err := fetchFact(factsAPIURL)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{
				"error":   "Failed to fetch fact",
				"details": err.Error(),
			})
			return
		}
		stats.Lock()
		stats.factsFetched++
		stats.Unlock()
		response = gin.H{"type": "fact", "data": fact}

	default:
		// Random selection with fallback across all providers.
		start := int(time.Now().UnixNano() % 3)
		attempts := []int{start, (start + 1) % 3, (start + 2) % 3}
		var lastErr error

		for _, attempt := range attempts {
			switch attempt {
			case 0:
				quote, err := fetchQuote(quotesAPIURL)
				if err != nil {
					lastErr = err
					continue
				}
				stats.Lock()
				stats.quotesFetched++
				stats.Unlock()
				response = gin.H{"type": "quote", "data": quote}
			case 1:
				joke, err := fetchJoke(jokesAPIURL)
				if err != nil {
					lastErr = err
					continue
				}
				stats.Lock()
				stats.jokesFetched++
				stats.Unlock()
				response = gin.H{"type": "joke", "data": joke}
			case 2:
				fact, err := fetchFact(factsAPIURL)
				if err != nil {
					lastErr = err
					continue
				}
				stats.Lock()
				stats.factsFetched++
				stats.Unlock()
				response = gin.H{"type": "fact", "data": fact}
			}

			if response != nil {
				break
			}
		}

		if response == nil {
			details := "all providers failed"
			if lastErr != nil {
				details = lastErr.Error()
			}
			c.JSON(http.StatusBadGateway, gin.H{
				"error":   "Failed to fetch random content",
				"details": details,
			})
			return
		}
	}

	c.JSON(http.StatusOK, response)
}
