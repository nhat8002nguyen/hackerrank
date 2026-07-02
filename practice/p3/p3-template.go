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
 * Complete the 'UDPServer' function below.
 *
 * The function accepts chan bool ready as a parameter.
 *
 * Implement a UDP server that:
 * - Listens on the given address
 * - Receives messages from clients
 * - Transforms each message by converting to uppercase
 * - Sends the transformed message back to the client
 * - Signals ready when server is listening
 */

func UDPServer(ready chan bool) {
	udpAddr, err := net.ResolveUDPAddr("udp", address)
	if err != nil {
		panic("Failed to start UDP server.")
	}

	go func() {
		conn, err := net.ListenUDP("udp", udpAddr)
		if err != nil {
			panic("Failed to connect to listen UDP clients")
		}
		defer conn.Close()
		ready <- true
		for {
			message := make([]byte, maxBufferSize)
			n, clientAddr, err := conn.ReadFromUDP(message)
			if err != nil {
				conn.Close()
				fmt.Printf("error reading incomming message: ")
				return
			}
			uppercase := strings.ToUpper(string(message[:n]))
			fmt.Printf("uppercase is: %s\n", uppercase)
			_, err = conn.WriteToUDP([]byte(uppercase), clientAddr)
			if err != nil {
				conn.Close()
				fmt.Printf("error sending uppercase message %s", err)
				return
			}
		}
	}()
}

const maxBufferSize = 1024
const address = "127.0.0.1:3334"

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
	go UDPServer(ready)
	<-ready
	transformed, err := udpClient(messages)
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

func udpClient(messages []string) ([]string, error) {
	udpAddr, err := net.ResolveUDPAddr("udp", address)
	if err != nil {
		return []string{}, err
	}

	transformed := []string{}

	for _, msg := range messages {
		conn, err := net.DialUDP("udp", nil, udpAddr)
		if err != nil {
			return []string{}, err
		}
		_, err = conn.Write([]byte(msg))
		if err != nil {
			conn.Close()
			return []string{}, err
		}

		reply := make([]byte, maxBufferSize)

		n, err := conn.Read(reply)
		if err != nil {
			conn.Close()
			return []string{}, err
		}

		transformed = append(transformed, string(reply[:n]))
		conn.Close()
	}

	return transformed, nil
}
