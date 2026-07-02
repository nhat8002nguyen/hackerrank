package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
)

/*
 * Complete the 'TCPServer' function below.
 *
 * The function accepts chan bool ready as a parameter.
 *
 * Implement a TCP server that:
 * - Listens on the given address
 * - Receives messages from clients
 * - Transforms each message by removing all vowels (a, e, i, o, u, A, E, I, O, U)
 * - Sends the transformed message back to the client
 * - Signals ready when server is listening
 */

func TCPServer(ready chan bool) {
	tcpAddr, err := net.ResolveTCPAddr("tcp", address)
	if err != nil {
		panic("can not start tcp server")
	}
	go func() {
		listener, err := net.ListenTCP("tcp", tcpAddr)
		if err != nil {
			fmt.Println("can not connect to tcp client")
			return
		}
		defer listener.Close()
		ready <- true
		for {
			conn, err := listener.Accept()
			if err != nil {
				fmt.Println("error accepting connect from tcp client")
				return
			}
			go handleConnection(conn)
		}
	}()
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	messageBytes := make([]byte, maxBufferSize)
	n, err := conn.Read(messageBytes)
	if err != nil && err != io.EOF {
		fmt.Println("error reading incomming message", err)
		return
	}
	
	transformed := make([]byte, 0, n)
	vowels := map[byte]bool{
		'a': true, 'e': true, 'i': true, 'o': true, 'u': true,
		'A': true, 'E': true, 'I': true, 'O': true, 'U': true,
	}
	for _, b := range messageBytes[:n] {
		if !vowels[b] {
			transformed = append(transformed, b)
		}
	}
	_, err = conn.Write(transformed)
	if err != nil {
		fmt.Println("error sending transformed message back to client")
		return
	}
}

const maxBufferSize = 1024
const address = "127.0.0.1:3335"

func main() {
	stdout, err := os.Create(os.Getenv("OUTPUT_PATH"))
	checkError(err)

	defer stdout.Close()

	reader := bufio.NewReaderSize(os.Stdin, 16*1024*1024)
	writer := bufio.NewWriterSize(stdout, 16*1024*1024)

	messagesCount, err := strconv.ParseInt(strings.TrimSpace(readLine(reader)), 10, 64)
	checkError(err)

	var messages []string

	for i := 0; i < int(messagesCount); i++ {
		messagesItem := readLine(reader)
		messages = append(messages, messagesItem)
	}

	ready := make(chan bool)
	go TCPServer(ready)
	<-ready
	fmt.Println("ready!")
	transformed, err := tcpClient(messages)
	if err != nil {
		panic(err)
	}
	for _, msg := range transformed {
		fmt.Fprintf(writer, "%s\n", msg)
	}
	writer.Flush()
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

func tcpClient(messages []string) ([]string, error) {
	tcpAddr, err := net.ResolveTCPAddr("tcp", address)
	if err != nil {
		return []string{}, err
	}

	transformed := []string{}

	for _, msg := range messages {
		conn, err := net.DialTCP("tcp", nil, tcpAddr)
		if err != nil {
			return []string{}, err
		}
		_, err = conn.Write([]byte(msg))
		if err != nil {
			conn.Close()
			return []string{}, err
		}
		conn.CloseWrite()

		var reply []byte
		buf := make([]byte, maxBufferSize)
		for {
			n, err := conn.Read(buf)
			if n > 0 {
				reply = append(reply, buf[:n]...)
			}
			if err != nil {
				if err == io.EOF {
					break
				}
				conn.Close()
				return []string{}, err
			}
		}

		transformed = append(transformed, string(reply))
		conn.Close()
	}

	return transformed, nil
}
