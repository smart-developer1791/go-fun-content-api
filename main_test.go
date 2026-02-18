package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func saveAndRestoreStats(t *testing.T) {
	t.Helper()

	stats.Lock()
	prevTotalRequests := stats.totalRequests
	prevQuotesFetched := stats.quotesFetched
	prevJokesFetched := stats.jokesFetched
	prevFactsFetched := stats.factsFetched
	prevStartedAt := stats.startedAt
	stats.Unlock()

	t.Cleanup(func() {
		stats.Lock()
		stats.totalRequests = prevTotalRequests
		stats.quotesFetched = prevQuotesFetched
		stats.jokesFetched = prevJokesFetched
		stats.factsFetched = prevFactsFetched
		stats.startedAt = prevStartedAt
		stats.Unlock()
	})
}

func saveAndRestoreAPIURLs(t *testing.T) {
	t.Helper()

	prevQuotesAPIURL := quotesAPIURL
	prevJokesAPIURL := jokesAPIURL
	prevFactsAPIURL := factsAPIURL

	t.Cleanup(func() {
		quotesAPIURL = prevQuotesAPIURL
		jokesAPIURL = prevJokesAPIURL
		factsAPIURL = prevFactsAPIURL
	})
}

func TestFetchQuoteZenFormat(t *testing.T) {
	gin.SetMode(gin.TestMode)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `[{"q":"Stay hungry, stay foolish.","a":"Steve Jobs"}]`)
	}))
	defer server.Close()

	quote, err := fetchQuote(server.URL)
	if err != nil {
		t.Fatalf("fetchQuote returned error: %v", err)
	}

	if quote.Content != "Stay hungry, stay foolish." {
		t.Fatalf("unexpected quote content: %q", quote.Content)
	}
	if quote.Author != "Steve Jobs" {
		t.Fatalf("unexpected quote author: %q", quote.Author)
	}
	if quote.Length != len("Stay hungry, stay foolish.") {
		t.Fatalf("unexpected quote length: %d", quote.Length)
	}
}

func TestFetchFactTextFormat(t *testing.T) {
	gin.SetMode(gin.TestMode)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"text":"Cats have five toes on their front paws."}`)
	}))
	defer server.Close()

	fact, err := fetchFact(server.URL)
	if err != nil {
		t.Fatalf("fetchFact returned error: %v", err)
	}

	if fact.Text != "Cats have five toes on their front paws." {
		t.Fatalf("unexpected fact text: %q", fact.Text)
	}
}

func TestGetStatsReturnsConsistentSnapshot(t *testing.T) {
	gin.SetMode(gin.TestMode)
	saveAndRestoreStats(t)

	now := time.Now().Add(-2 * time.Minute).UTC().Truncate(time.Second)
	stats.Lock()
	stats.totalRequests = 17
	stats.quotesFetched = 7
	stats.jokesFetched = 6
	stats.factsFetched = 4
	stats.startedAt = now
	stats.Unlock()

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodGet, "/stats", nil)

	getStats(ctx)

	if recorder.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", recorder.Code)
	}

	var response StatsResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to parse JSON response: %v", err)
	}

	if response.TotalRequests != 17 || response.QuotesFetched != 7 || response.JokesFetched != 6 || response.FactsFetched != 4 {
		t.Fatalf("unexpected stats response: %+v", response)
	}
	if !response.StartedAt.Equal(now) {
		t.Fatalf("unexpected started_at: got %s, want %s", response.StartedAt, now)
	}
	if response.Uptime == "" {
		t.Fatalf("uptime must not be empty")
	}
}

func TestGetRandomContentReturnsBadGatewayWhenProvidersFail(t *testing.T) {
	gin.SetMode(gin.TestMode)
	saveAndRestoreStats(t)
	saveAndRestoreAPIURLs(t)

	failingServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":"upstream failure"}`, http.StatusInternalServerError)
	}))
	defer failingServer.Close()

	quotesAPIURL = failingServer.URL
	jokesAPIURL = failingServer.URL
	factsAPIURL = failingServer.URL

	stats.Lock()
	initialQuotes := stats.quotesFetched
	initialJokes := stats.jokesFetched
	initialFacts := stats.factsFetched
	stats.Unlock()

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodGet, "/random?type=unknown", nil)

	getRandomContent(ctx)

	if recorder.Code != http.StatusBadGateway {
		t.Fatalf("unexpected status: got %d, want %d", recorder.Code, http.StatusBadGateway)
	}

	var response map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to parse JSON response: %v", err)
	}
	if response["error"] == "" {
		t.Fatalf("error message must be present")
	}

	stats.RLock()
	defer stats.RUnlock()
	if stats.quotesFetched != initialQuotes || stats.jokesFetched != initialJokes || stats.factsFetched != initialFacts {
		t.Fatalf("stats counters must not increment on total random failure")
	}
}

func TestCORSMiddlewareDoesNotSetCredentialsForWildcardOrigin(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(corsMiddleware())
	router.GET("/ping", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	getRecorder := httptest.NewRecorder()
	getRequest := httptest.NewRequest(http.MethodGet, "/ping", nil)
	router.ServeHTTP(getRecorder, getRequest)

	if getRecorder.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", getRecorder.Code)
	}
	if getRecorder.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("Access-Control-Allow-Origin must be *")
	}
	if getRecorder.Header().Get("Access-Control-Allow-Credentials") != "" {
		t.Fatalf("Access-Control-Allow-Credentials must be empty for wildcard origin")
	}

	optionsRecorder := httptest.NewRecorder()
	optionsRequest := httptest.NewRequest(http.MethodOptions, "/ping", nil)
	router.ServeHTTP(optionsRecorder, optionsRequest)
	if optionsRecorder.Code != http.StatusNoContent {
		t.Fatalf("OPTIONS should return 204, got %d", optionsRecorder.Code)
	}
}
