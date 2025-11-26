package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
)

type CachedResponse struct {
	Body    []byte
	Headers http.Header
	Status  int
}

// in-memory cache (map + mutex for thread-safety)
var cache = make(map[string]CachedResponse)
var cacheMutex = &sync.RWMutex{}

func main() {
	port := flag.Int("port", 0, "Port for the caching proxy server")
	origin := flag.String("origin", "", "Origin server base URL")
	clearCache := flag.Bool("clear-cache", false, "Clear all cached data")
	flag.Parse()

	// Handle --clear-cache
	if *clearCache {
		cacheMutex.Lock()
		cache = make(map[string]CachedResponse)
		cacheMutex.Unlock()
		fmt.Println("Cache cleared successfully!")
		return
	}

	// Validate required flags
	if *port == 0 || *origin == "" {
		log.Fatal("Error: --port and --origin are required (unless using --clear-cache)")
	}

	fmt.Printf("🚀 Caching proxy started on port %d\n", *port)
	fmt.Printf("🔗 Forwarding requests to origin: %s\n", *origin)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fullURL := *origin + r.URL.Path

		// Check cache
		cacheMutex.RLock()
		cached, exists := cache[fullURL]
		cacheMutex.RUnlock()

		if exists {
			// Return cached response
			for k, v := range cached.Headers {
				w.Header()[k] = v
			}
			w.Header().Set("X-Cache", "HIT")
			w.WriteHeader(cached.Status)
			w.Write(cached.Body)
			return
		}

		// Not in cache → forward request
		resp, err := http.Get(fullURL)
		if err != nil {
			http.Error(w, "Failed to reach origin server", http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()

		body, _ := io.ReadAll(resp.Body)

		// cache the response
		cacheMutex.Lock()
		cache[fullURL] = CachedResponse{
			Body:    body,
			Headers: resp.Header.Clone(),
			Status:  resp.StatusCode,
		}
		cacheMutex.Unlock()

		// Send response to the client
		for k, v := range resp.Header {
			w.Header()[k] = v
		}
		w.Header().Set("X-Cache", "MISS")
		w.WriteHeader(resp.StatusCode)
		w.Write(body)
	})

	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", *port), nil))
}
