package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

/*
 * Complete the 'SlidingWindowLimiter' function below.
 *
 * The function accepts following parameters:
 *  1. chan bool requestChan
 *  2. chan int resultChan
 *  3. int windowSize - number of requests in a window
 *  4. int maxRequests - maximum requests allowed in a window
 *
 * The limiter should:
 * - Track requests in a sliding window
 * - Allow at most maxRequests requests in any window of windowSize requests
 * - Return 1 if request is allowed, 0 if rate limited
 * - Process requests sequentially
 */

func SlidingWindowLimiter(
	requestChan chan bool,
	resultChan chan int,
	windowSize int,
	maxRequests int,
) {
	allowedRequests := make(map[int]bool)
	window := make([]int, 0, windowSize)
	counter := 0
	countAllowed := 0
	for req := range requestChan {
		if req {
			time.Sleep(500 * time.Millisecond)
			if len(window) < windowSize {
				window = append(window, counter)
				if len(window) <= maxRequests {
					allowedRequests[counter] = true
					countAllowed++
					resultChan <- 1
				} else {
					allowedRequests[counter] = false
					resultChan <- 0
				}
			} else {
				if allowed, _ := allowedRequests[window[0]]; allowed {
					countAllowed--
				}
				window = append(window[1:], counter)
				if countAllowed < maxRequests {
					allowedRequests[counter] = true			
					countAllowed++
					resultChan <- 1
				} else {
					allowedRequests[counter] = false
					resultChan <- 0
				}
			}
			counter++
		}
	}
}

func main() {
	reader := bufio.NewReaderSize(os.Stdin, 16*1024*1024)

	skipTemp, err := strconv.ParseInt(strings.TrimSpace(readLine(reader)), 10, 64)
	checkError(err)
	skipRequests := int(skipTemp)

	totalTemp, err := strconv.ParseInt(strings.TrimSpace(readLine(reader)), 10, 64)
	checkError(err)
	printRequests := int(totalTemp)

	windowSizeTemp, err := strconv.ParseInt(strings.TrimSpace(readLine(reader)), 10, 64)
	checkError(err)
	windowSize := int(windowSizeTemp)

	maxRequestsTemp, err := strconv.ParseInt(strings.TrimSpace(readLine(reader)), 10, 64)
	checkError(err)
	maxRequests := int(maxRequestsTemp)

	resultChan := make(chan int)
	requestChan := make(chan bool)
	go SlidingWindowLimiter(requestChan, resultChan, windowSize, maxRequests)

	for i := 0; i < skipRequests+printRequests; i++ {
		start := time.Now().UnixNano()
		requestChan <- true
		result := <-resultChan
		if i < skipRequests {
			continue
		}
		fmt.Println(result)
		end := time.Now().UnixNano()
		timeDiff := (end - start) / 1000000
		if timeDiff < 1 {
			fmt.Println("Rate is too high")
			break
		}
	}
}

func readLine(reader *bufio.Reader) string {
	str, _, err := reader.ReadLine()
	if err == io.EOF {
		return ""
	}

	return strings.TrimRight(string(str), "\r\n")
}

func checkError(err error) {
	if err != nil {
		panic(err)
	}
}
