package checker

import (
	"context"
	"net/http"
	"sync"
	"time"
)

type Job struct {
	URL string
}

type Result struct {
	URL     string
	Status  int
	Latency time.Duration
	Err     error
}

type Checker struct {
	workers    int
	httpClient *http.Client
}

func New(workers int, timeout time.Duration) *Checker {
	return &Checker{
		workers: workers,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *Checker) Run(ctx context.Context, jobs <-chan Job, results chan<- Result) {
	var wg sync.WaitGroup
	for i := 0; i < c.workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.work(ctx, jobs, results)
		}()
	}
	wg.Wait()
}

func (c *Checker) work(ctx context.Context, jobs <-chan Job, results chan<- Result) {
	for {
		select {
		case job, ok := <-jobs:
			if !ok {
				return
			}
			results <- c.check(ctx, job)

		case <-ctx.Done():
			return
		}

	}
}

func (c *Checker) check(ctx context.Context, job Job) Result {
	start := time.Now()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, job.URL, nil)
	if err != nil {
		return Result{
			URL: job.URL,
			Err: err,
		}
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return Result{URL: job.URL, Latency: time.Since(start), Err: err}
	}
	defer resp.Body.Close()

	return Result{
		URL:     job.URL,
		Status:  resp.StatusCode,
		Latency: time.Since(start),
	}
}
