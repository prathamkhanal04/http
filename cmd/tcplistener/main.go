package main

import (
	"fmt"
	"io"
	"log"
	"net"
)

const port = ":42069"

func main() {
	listener, err := net.Listen("tcp", port)
	if err != nil {
		log.Fatalf("error listening for TCP traffic: %s\n", err.Error())
	}
	defer listener.Close()

	fmt.Println("Listening for TCP traffic on", port)
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Fatalf("error: %s\n", err.Error())
		}
		fmt.Println("Accepted connection from", conn.RemoteAddr())

		buf := make([]byte, 1024)
		for {
			n, err := conn.Read(buf)
			if n > 0 {
				fmt.Printf("Received %d bytes:\n%s\n", n, string(buf[:n]))
			}
			if err == io.EOF {
				break
			}
			if err != nil {
				fmt.Println("Error reading:", err)
				break
			}
		}
		conn.Close()
	}
}
