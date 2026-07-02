package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

/*
 * Complete the 'postHandler', 'putHandler' and 'getHandler' functions below.
 *
 * Implement a REST API for managing Products:
 * - POST /product: Create a new product (JSON body with id, name, price)
 * - PUT /product: Update an existing product (JSON body with id, name, price)
 * - GET /product: Get a product by id (query parameter)
 * - Return appropriate HTTP status codes
 */

type ResponseData struct {
	Data    any    `json:"data"`
	Message string `json:"message"`
}

func postHandler(w http.ResponseWriter, req *http.Request) {
	product := Product{}
	err := json.NewDecoder(req.Body).Decode(&product)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if _, exists := store[product.Id]; exists {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(&ResponseData{
			Message: "Already exsits",
		})
		return
	}

	store[product.Id] = product
}

func putHandler(w http.ResponseWriter, req *http.Request) {
	product := Product{}
	err := json.NewDecoder(req.Body).Decode(&product)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if _, exists := store[product.Id]; !exists {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(&ResponseData{
			Message: "Product id not found",
		})
	}
	store[product.Id] = product
	w.WriteHeader(http.StatusOK)
}

func getHandler(w http.ResponseWriter, req *http.Request) {
	id := req.URL.Query().Get("id")
	if id == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(&ResponseData{
			Message: "missing id query pram",
		})
		return
	}
	product, exists := store[id]
	if !exists {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(&ResponseData{
			Message: "Not found product with this id",
		})
		return
	}
	json.NewEncoder(w).Encode(&product)
	w.WriteHeader(http.StatusOK)
}

func main() {
	reader := bufio.NewReaderSize(os.Stdin, 16*1024*1024)

	stdout, err := os.Create(os.Getenv("OUTPUT_PATH"))
	checkError(err)

	defer stdout.Close()

	writer := bufio.NewWriterSize(stdout, 16*1024*1024)

	actionsCount, err := strconv.ParseInt(strings.TrimSpace(readLine(reader)), 10, 64)
	checkError(err)

	http.HandleFunc("/product", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "POST":
			postHandler(w, r)
		case "PUT":
			putHandler(w, r)
		case "GET":
			getHandler(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
	go http.ListenAndServe(portSuffix, nil)
	time.Sleep(100 * time.Millisecond)

	var actions []string

	for i := 0; i < int(actionsCount); i++ {
		actionsItem := readLine(reader)
		actions = append(actions, actionsItem)
	}

	for _, actionStr := range actions {
		var action Action
		err := json.Unmarshal([]byte(actionStr), &action)
		checkError(err)
		switch action.Type {
		case "post":
			_, err := http.Post(address+"/product", "application/json", strings.NewReader(action.Payload))
			checkError(err)
		case "put":
			client := &http.Client{}
			req, err := http.NewRequest("PUT", address+"/product", strings.NewReader(action.Payload))
			checkError(err)
			req.Header.Set("Content-Type", "application/json")
			resp, err := client.Do(req)
			checkError(err)
			if resp.StatusCode != 200 {
				fmt.Fprintf(writer, "%s\n", resp.Status)
				continue
			}
		case "get":
			resp, err := http.Get(address + "/product?id=" + action.Payload)
			checkError(err)
			if resp.StatusCode != 200 {
				fmt.Fprintf(writer, "%s\n", resp.Status)
				continue
			}
			var product Product
			err = json.NewDecoder(resp.Body).Decode(&product)
			checkError(err)
			fmt.Fprintf(writer, "%s\n", product.Name)
			fmt.Fprintf(writer, "%.2f\n", product.Price)
		}
	}

	fmt.Fprintf(writer, "\n")

	writer.Flush()
}

const portSuffix = ":3335"

var address = "http://127.0.0.1" + portSuffix

type Product struct {
	Id    string  `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

type Action struct {
	Type    string
	Payload string
}

var store = map[string]Product{}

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
