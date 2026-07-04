package main

import (
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	numRequest := 10000
	timeout := time.Duration(5 * time.Second)

	var wg sync.WaitGroup
	wg.Add(numRequest)

	var successCount int64
	var failCount int64

	var mu sync.Mutex
	failReasons := make(map[string]int64)

	client := http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			MaxIdleConns:        numRequest,
			MaxIdleConnsPerHost: numRequest,
			MaxConnsPerHost:     numRequest,
		},
	}

	startTime := time.Now()
	for i := 0; i < numRequest; i++ {
		go func() {
			defer wg.Done()

			url := "http://localhost:3000/get?page=1&per_page=50"
			method := "GET"

			req, err := http.NewRequest(method, url, nil)
			if err != nil {
				atomic.AddInt64(&failCount, 1)
				mu.Lock()
				failReasons["request_get_error"]++
				mu.Unlock()
				return
			}

			req.Header.Add("cache-control", "no-cache")
			req.Header.Add("content-type", "application/json")
			req.Header.Add("host", "localhost")

			res, err := client.Do(req)
			if err != nil {
				atomic.AddInt64(&failCount, 1)
				mu.Lock()
				failReasons[err.Error()]++
				mu.Unlock()
				return
			}

			defer res.Body.Close()
			if res.StatusCode >= 200 && res.StatusCode < 300 {
				atomic.AddInt64(&successCount, 1)
			} else {
				atomic.AddInt64(&failCount, 1)
				mu.Lock()
				failReasons[fmt.Sprintf("http_status_%d", res.StatusCode)]++
				mu.Unlock()
			}
		}()

	}

	wg.Wait()
	duration := time.Since(startTime)
	requestPerSecond := float64(numRequest) / duration.Seconds()
	fmt.Println("\n===================================")
	fmt.Println("        LOAD TEST RESULT (GET)")
	fmt.Println("===================================")
	fmt.Printf("Total Requests   : %d\n", numRequest)
	fmt.Printf("Success          : %d\n", successCount)
	fmt.Printf("Failed           : %d\n", failCount)
	fmt.Printf("Success Rate     : %.2f%%\n", float64(successCount)/float64(numRequest)*100)
	fmt.Printf("Duration         : %v\n", duration)
	fmt.Printf("Requests/sec     : %.2f\n", requestPerSecond)

	if len(failReasons) > 0 {
		fmt.Println("\n--- Failure Breakdown ---")
		for reason, count := range failReasons {
			fmt.Printf("%-40s : %d\n", reason, count)
		}
	}
	fmt.Println("===================================")
}
