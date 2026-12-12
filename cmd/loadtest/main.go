// Command loadtest is a small dependency-free load generator used to produce
// latency and throughput evidence for the services.
//
// Example:
//
//	go run ./cmd/loadtest -url http://127.0.0.1:19090/login \
//	  -method POST -body '{"username":"alice","password":"secret123"}' \
//	  -n 2000 -c 32
package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"slices"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

func main() {
	os.Exit(run())
}

func run() int {
	url := flag.String("url", "http://127.0.0.1:9090/login", "target URL")
	method := flag.String("method", http.MethodPost, "HTTP method")
	body := flag.String("body", "", "request body")
	contentType := flag.String("content-type", "application/json", "request content type")
	total := flag.Int("n", 1000, "total requests")
	concurrency := flag.Int("c", 32, "concurrent workers")
	timeout := flag.Duration("timeout", 5*time.Second, "per-request timeout")
	flag.Parse()

	if *total <= 0 || *concurrency <= 0 {
		fmt.Fprintln(os.Stderr, "n and c must be positive")
		return 2
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	client := &http.Client{
		Timeout: *timeout,
		Transport: &http.Transport{
			MaxIdleConns:        *concurrency,
			MaxIdleConnsPerHost: *concurrency,
			IdleConnTimeout:     30 * time.Second,
		},
	}

	var (
		requests int64
		failures int64
		mu       sync.Mutex
		latency  = make([]time.Duration, 0, *total)
		statuses = map[int]int64{}
	)

	start := time.Now()
	jobs := make(chan struct{}, *total)
	for range *total {
		jobs <- struct{}{}
	}
	close(jobs)

	var wg sync.WaitGroup
	for range *concurrency {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range jobs {
				if ctx.Err() != nil {
					return
				}
				reqStart := time.Now()
				status, err := request(ctx, client, *method, *url, *contentType, *body)
				elapsed := time.Since(reqStart)

				atomic.AddInt64(&requests, 1)
				if err != nil || status >= 500 {
					atomic.AddInt64(&failures, 1)
				}
				mu.Lock()
				latency = append(latency, elapsed)
				statuses[status]++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	elapsed := time.Since(start)

	report(elapsed, requests, failures, latency, statuses)
	if failures > 0 {
		return 1
	}
	return 0
}

func request(ctx context.Context, client *http.Client, method, url, contentType, body string) (int, error) {
	var reader io.Reader
	if body != "" {
		reader = bytes.NewReader([]byte(body))
	}
	req, err := http.NewRequestWithContext(ctx, method, url, reader)
	if err != nil {
		return 0, err
	}
	if body != "" {
		req.Header.Set("Content-Type", contentType)
	}

	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.StatusCode, nil
}

func report(elapsed time.Duration, requests, failures int64, latency []time.Duration, statuses map[int]int64) {
	slices.Sort(latency)

	qps := float64(requests) / elapsed.Seconds()
	fmt.Printf("requests: %d in %s\n", requests, elapsed.Round(time.Millisecond))
	fmt.Printf("throughput: %.1f req/s (errors: %d, %.2f%%)\n",
		qps, failures, 100*float64(failures)/float64(max(requests, 1)))
	fmt.Printf("latency: p50=%s p90=%s p95=%s p99=%s max=%s\n",
		percentile(latency, 50), percentile(latency, 90),
		percentile(latency, 95), percentile(latency, 99),
		percentile(latency, 100))

	codes := make([]int, 0, len(statuses))
	for code := range statuses {
		codes = append(codes, code)
	}
	slices.Sort(codes)
	for _, code := range codes {
		fmt.Printf("status %d: %d\n", code, statuses[code])
	}
}

func percentile(sorted []time.Duration, p int) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	if p >= 100 {
		return sorted[len(sorted)-1]
	}
	idx := (p * len(sorted)) / 100
	return sorted[idx]
}
