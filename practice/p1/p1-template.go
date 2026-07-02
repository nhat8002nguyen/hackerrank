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
 * Complete the 'TokenBucketLimiter' function below.
 *
 * The function accepts following parameters:
 *  1. chan bool requestChan
 *  2. chan int resultChan
 *  3. int tokensPerRequest
 *  4. int initialTokens
 *  5. int refillRate - tokens added per request
 *
 * The limiter should:
 * - Start with initialTokens tokens
 * - Each request consumes tokensPerRequest tokens
 * - If enough tokens available, process immediately and add refillRate tokens
 * - If not enough tokens, wait until tokens are available
 * - Return the current token count after processing each request
 */

func TokenBucketLimiter(
	requestChan chan bool,
	resultChan chan int,
	tokensPerRequest int,
	initialTokens int,
	refillRate int,
) {
	bucket := initialTokens
	for req := range requestChan {
		if req {
			if bucket >= tokensPerRequest {
				bucket -= tokensPerRequest
			}
			bucket += refillRate
			time.Sleep(1 * time.Second)
			resultChan <- bucket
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

	tokensPerRequestTemp, err := strconv.ParseInt(strings.TrimSpace(readLine(reader)), 10, 64)
	checkError(err)
	tokensPerRequest := int(tokensPerRequestTemp)

	initialTokensTemp, err := strconv.ParseInt(strings.TrimSpace(readLine(reader)), 10, 64)
	checkError(err)
	initialTokens := int(initialTokensTemp)

	refillRateTemp, err := strconv.ParseInt(strings.TrimSpace(readLine(reader)), 10, 64)
	checkError(err)
	refillRate := int(refillRateTemp)

	resultChan := make(chan int)
	requestChan := make(chan bool)
	go TokenBucketLimiter(requestChan, resultChan, tokensPerRequest, initialTokens, refillRate)

	for i := 0; i < skipRequests+printRequests; i++ {
		start := time.Now().UnixNano()
		requestChan <- true
		tokenCount := <-resultChan
		if i < skipRequests {
			continue
		}
		fmt.Println(tokenCount)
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
