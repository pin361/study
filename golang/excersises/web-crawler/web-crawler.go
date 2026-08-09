package main

import (
	"fmt"
	"sync"
)

type SyncCounter struct {
	cnt        int
	mu         sync.Mutex
	chFinished chan bool
}

func (s *SyncCounter) Inc() {
	s.mu.Lock()

	s.cnt++

	s.mu.Unlock()
}

func (s *SyncCounter) Dec() {
	s.mu.Lock()

	s.cnt--
	if s.cnt == 0 {
		s.chFinished <- true
	}

	s.mu.Unlock()
}

func (s *SyncCounter) Counter() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cnt
}

type Fetcher interface {
	// Fetch returns the body of URL and
	// a slice of URLs found on that page.
	Fetch(url string) (body string, urls []string, err error)
}

func createCrawl(url string, urlCache map[string]bool, depth int, fetcher Fetcher, syncCounter *SyncCounter) {
	syncCounter.Inc()
	go Crawl(url, urlCache, depth, fetcher, syncCounter)
}

// Crawl uses fetcher to recursively crawl
// pages starting with url, to a maximum of depth.
func Crawl(url string, urlCache map[string]bool, depth int, fetcher Fetcher, syncCounter *SyncCounter) {
	// TODO: Fetch URLs in parallel.
	// TODO: Don't fetch the same URL twice.
	// This implementation doesn't do either:
	_, urlFetched := urlCache[url]

	if depth <= 0 || urlFetched {
		syncCounter.Dec()
		return
	}

	urlCache[url] = true

	body, urls, err := fetcher.Fetch(url)
	if err != nil {
		fmt.Println(err)

		syncCounter.Dec()

		return
	}
	fmt.Printf("found: %s %q\n", url, body)
	for _, u := range urls {
		createCrawl(u, urlCache, depth-1, fetcher, syncCounter)
	}

	syncCounter.Dec()
}

func main() {
	urlCache := make(map[string]bool)

	syncCounter := SyncCounter{chFinished: make(chan bool)}

	createCrawl("https://golang.org/", urlCache, 4, fetcher, &syncCounter)

	<-syncCounter.chFinished
}

// fakeFetcher is Fetcher that returns canned results.
type fakeFetcher map[string]*fakeResult

type fakeResult struct {
	body string
	urls []string
}

func (f fakeFetcher) Fetch(url string) (string, []string, error) {
	if res, ok := f[url]; ok {
		return res.body, res.urls, nil
	}
	return "", nil, fmt.Errorf("not found: %s", url)
}

// fetcher is a populated fakeFetcher.
var fetcher = fakeFetcher{
	"https://golang.org/": &fakeResult{
		"The Go Programming Language",
		[]string{
			"https://golang.org/pkg/",
			"https://golang.org/cmd/",
		},
	},
	"https://golang.org/pkg/": &fakeResult{
		"Packages",
		[]string{
			"https://golang.org/",
			"https://golang.org/cmd/",
			"https://golang.org/pkg/fmt/",
			"https://golang.org/pkg/os/",
		},
	},
	"https://golang.org/pkg/fmt/": &fakeResult{
		"Package fmt",
		[]string{
			"https://golang.org/",
			"https://golang.org/pkg/",
		},
	},
	"https://golang.org/pkg/os/": &fakeResult{
		"Package os",
		[]string{
			"https://golang.org/",
			"https://golang.org/pkg/",
		},
	},
}
