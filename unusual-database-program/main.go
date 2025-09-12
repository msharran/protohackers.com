package main

import (
	"flag"
	"fmt"
	"log"
	"net"
)

var addr string

func init() {
	flag.StringVar(&addr, "addr", "127.0.0.1:8080", "Address, host:port")
}

const MAX_MSG_SIZE = 1000

func main() {
	flag.Parse()
	log.SetPrefix("udp-kv: ")

	udpAddr, err := net.ResolveUDPAddr("udp", addr)
	if err != nil {
		log.Fatalln(err)
	}

	// Start listening for UDP packages on the given address
	conn, err := net.ListenUDP("udp", udpAddr)
	if err != nil {
		log.Fatalln(err)
	}

	log.Printf("Listening on %s\n", addr)
	// Read from UDP listener in endless loop
	for {
		buf := make([]byte, MAX_MSG_SIZE)
		n, clientAddr, err := conn.ReadFromUDP(buf)
		if err != nil {
			log.Printf("Read error: %v", err)
			continue
		}

		// Process each request concurrently
		go handleRequest(buf[:n], clientAddr, conn)
	}
}

func handleRequest(data []byte, clientAddr *net.UDPAddr, conn *net.UDPConn) {
	message := string(data)
	log.Printf("Received %d bytes from %s: %q", len(data), clientAddr, message)

	// Process the key-value message
	response := processMessage(message)

	// Send response back (WriteToUDP is goroutine-safe)
	_, err := conn.WriteToUDP([]byte(response), clientAddr)
	if err != nil {
		log.Printf("Write error: %v", err)
	}
}

func processMessage(message string) string {
	// For now, just echo back the message
	// TODO: Implement actual key-value logic
	return fmt.Sprintf("Echo: %s", message)
}
