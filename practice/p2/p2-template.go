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
 * Complete the 'postHandler', 'deleteHandler' and 'getHandler' functions below.
 *
 * All functions are expected to be void.
 * All functions accept http.ResponseWriter w and *http.Request req as parameters.
 *
 * Implement a REST API for managing Books:
 * - POST /book: Create a new book (JSON body with id, title, pages)
 * - GET /book: Get a book by id (query parameter)
 * - DELETE /book: Delete a book by id (query parameter)
 * - Return appropriate HTTP status codes
 */

func postHandler(w http.ResponseWriter, req *http.Request) {
	book := Book{}
	err := json.NewDecoder(req.Body).Decode(&book)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	_, exist := store[book.Id]
	if exist {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode("Already exists!")
		return
	}

	store[book.Id] = book
}

func deleteHandler(w http.ResponseWriter, req *http.Request) {
	id := req.URL.Query().Get("id")
	if id == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode("Missing id query param")
		return
	}

	delete(store, id)
	w.WriteHeader(http.StatusNotFound)
}

func getHandler(w http.ResponseWriter, req *http.Request) {
	id := req.URL.Query().Get("id")
	if id == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode("Missing id query param")
		return
	}

	book, exists := store[id]
	if !exists {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(fmt.Sprintf("Not found book with id: %s", id))
		return
	}

	json.NewEncoder(w).Encode(&book)
	w.WriteHeader(http.StatusAccepted)
}

func main() {
	reader := bufio.NewReaderSize(os.Stdin, 16*1024*1024)

	stdout, err := os.Create(os.Getenv("OUTPUT_PATH"))
	checkError(err)

	defer stdout.Close()

	writer := bufio.NewWriterSize(stdout, 16*1024*1024)

	actionsCount, err := strconv.ParseInt(strings.TrimSpace(readLine(reader)), 10, 64)
	checkError(err)

	http.HandleFunc("/book", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "POST":
			postHandler(w, r)
		case "GET":
			getHandler(w, r)
		case "DELETE":
			deleteHandler(w, r)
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
			_, err := http.Post(address+"/book", "application/json", strings.NewReader(action.Payload))
			checkError(err)
		case "delete":
			client := &http.Client{}
			req, err := http.NewRequest("DELETE", address+"/book?id="+action.Payload, nil)
			checkError(err)
			resp, err := client.Do(req)
			checkError(err)
			if resp.StatusCode != 200 {
				fmt.Fprintf(writer, "%s\n", resp.Status)
				continue
			}
		case "get":
			resp, err := http.Get(address + "/book?id=" + action.Payload)
			checkError(err)
			if resp.StatusCode != 200 {
				fmt.Fprintf(writer, "%s\n", resp.Status)
				continue
			}
			var book Book
			err = json.NewDecoder(resp.Body).Decode(&book)
			checkError(err)
			fmt.Fprintf(writer, "%s\n", book.Title)
			fmt.Fprintf(writer, "%d\n", book.Pages)
		}
	}

	fmt.Fprintf(writer, "\n")

	writer.Flush()
}

const portSuffix = ":3334"

var address = "http://127.0.0.1" + portSuffix

type Book struct {
	Id    string `json:"id"`
	Title string `json:"title"`
	Pages int32  `json:"pages"`
}

type Action struct {
	Type    string
	Payload string
}

var store = map[string]Book{}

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
