# Practice Questions for Hackerrank Go Intermediate Test

This directory contains 6 practice questions (2 variations of each type) similar to the original Hackerrank Go intermediate test questions.

## Question 1: TokenBucketLimiter (Channel-based Rate Limiting)

**Similar to:** Original Q1 (BurstyRateLimiter)

**Problem:** Implement a token bucket rate limiter using Go channels. The limiter should:
- Start with `initialTokens` tokens
- Each request consumes `tokensPerRequest` tokens
- If enough tokens are available, process immediately and add `refillRate` tokens
- If not enough tokens, wait until tokens are available
- Return the current token count after processing each request

**Files:**
- `p1-template.go` - Template to implement
- `p1-testcase1.txt` - Test case 1
- `p1-testcase2.txt` - Test case 2
- `p1-testcase3.txt` - Test case 3

**Key Concepts:**
- Go channels and goroutines
- Rate limiting algorithms
- Synchronization

---

## Question 2: REST API Handlers (Books)

**Similar to:** Original Q2 (HTTP Handlers for Lakes)

**Problem:** Implement REST API handlers for managing Books:
- `POST /book`: Create a new book (JSON body with id, title, pages)
- `GET /book`: Get a book by id (query parameter)
- `DELETE /book`: Delete a book by id (query parameter)
- Return appropriate HTTP status codes (200, 400, 404)

**Files:**
- `p2-template.go` - Template to implement
- `p2-testcase1.txt` - Test case 1 (basic CRUD)
- `p2-testcase2.txt` - Test case 2 (error handling)
- `p2-testcase3.txt` - Test case 3 (not found cases)

**Key Concepts:**
- HTTP handlers in Go
- JSON encoding/decoding
- Query parameters
- Error handling

---

## Question 3: UDP Server (Message Transformation)

**Similar to:** Original Q3 (TCP Server)

**Problem:** Implement a UDP server that:
- Listens on the given address
- Receives messages from clients
- Transforms each message by converting to uppercase
- Sends the transformed message back to the client
- Signals ready when server is listening

**Files:**
- `p3-template.go` - Template to implement
- `p3-testcase1.txt` - Test case 1 (basic transformation)
- `p3-testcase2.txt` - Test case 2 (mixed cases)
- `p3-testcase3.txt` - Test case 3 (various inputs)

**Key Concepts:**
- UDP networking in Go
- Network I/O
- String manipulation
- Goroutines for concurrent servers

---

## Question 4: SlidingWindowLimiter (Advanced Rate Limiting)

**Similar to:** Original Q1 (BurstyRateLimiter)

**Problem:** Implement a sliding window rate limiter:
- Track requests in a sliding window
- Allow at most `maxRequests` requests in any window of `windowSize` requests
- Return 1 if request is allowed, 0 if rate limited
- Process requests sequentially

**Files:**
- `p4-template.go` - Template to implement
- `p4-testcase1.txt` - Test case 1
- `p4-testcase2.txt` - Test case 2

**Key Concepts:**
- Sliding window algorithm
- Channel synchronization
- Rate limiting patterns

---

## Question 5: REST API with PUT (Products)

**Similar to:** Original Q2 (HTTP Handlers)

**Problem:** Implement REST API handlers for managing Products with PUT support:
- `POST /product`: Create a new product (JSON body with id, name, price)
- `PUT /product`: Update an existing product (JSON body with id, name, price)
- `GET /product`: Get a product by id (query parameter)
- Return appropriate HTTP status codes

**Files:**
- `p5-template.go` - Template to implement
- `p5-testcase1.txt` - Test case 1 (create, update, get)
- `p5-testcase2.txt` - Test case 2 (error handling)

**Key Concepts:**
- HTTP PUT method
- Update operations
- Error handling for non-existent resources

---

## Question 6: TCP Server (Vowel Removal)

**Similar to:** Original Q3 (TCP Server)

**Problem:** Implement a TCP server that:
- Listens on the given address
- Receives messages from clients
- Transforms each message by removing all vowels (a, e, i, o, u, A, E, I, O, U)
- Sends the transformed message back to the client
- Signals ready when server is listening

**Files:**
- `p6-template.go` - Template to implement
- `p6-testcase1.txt` - Test case 1 (basic transformation)
- `p6-testcase2.txt` - Test case 2 (edge cases)

**Key Concepts:**
- TCP networking
- String manipulation
- Character filtering

---

## How to Practice

1. Read the template file for each question
2. Implement the required functions
3. Test with the provided test cases
4. Compare your output with expected output

## Testing

To test your solutions:

```bash
# For question 1
go run p1-template.go < p1-testcase1.txt

# For question 2
export OUTPUT_PATH=output.txt
go run p2-template.go < p2-testcase1.txt

# For question 3
export OUTPUT_PATH=output.txt
go run p3-template.go < p3-testcase1.txt

# For question 4
go run p4-template.go < p4-testcase1.txt

# For question 5
export OUTPUT_PATH=output.txt
go run p5-template.go < p5-testcase1.txt

# For question 6
export OUTPUT_PATH=output.txt
go run p6-template.go < p6-testcase1.txt
```

## Tips

1. **Questions 1 & 4:** Focus on channel synchronization and maintaining state across goroutines. Understand different rate limiting algorithms (token bucket vs sliding window).
2. **Questions 2 & 5:** Pay attention to HTTP method handling, query parameters, request body parsing, and proper error responses. Note the difference between POST (create) and PUT (update).
3. **Questions 3 & 6:** Understand UDP vs TCP differences. UDP is connectionless, TCP is connection-oriented. Handle network I/O properly and implement string transformations correctly.

Good luck with your practice!
