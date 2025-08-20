package main

import (
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	// Simple server for build testing
	socketPath := "/var/run/qv.sock"
	
	// Remove existing socket
	os.Remove(socketPath)
	
	// Create Unix domain socket
	listener, err := net.Listen("unix", socketPath)
	if err != nil {
		log.Fatalf("Failed to listen on %s: %v", socketPath, err)
	}
	defer listener.Close()
	
	// Set permissions
	if err := os.Chmod(socketPath, 0600); err != nil {
		log.Fatalf("Failed to set socket permissions: %v", err)
	}
	
	log.Printf("QuicSuite server listening on %s\n", socketPath)
	
	// Handle shutdown
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)
	
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				log.Printf("Failed to accept connection: %v", err)
				continue
			}
			
			// Handle connection
			go handleConnection(conn)
		}
	}()
	
	// Wait for shutdown
	<-shutdown
	log.Println("Shutting down...")
}

func handleConnection(conn net.Conn) {
	defer conn.Close()
	
	// Simple echo server
	buffer := make([]byte, 1024)
	for {
		n, err := conn.Read(buffer)
		if err != nil {
			return
		}
		
		_, err = conn.Write(buffer[:n])
		if err != nil {
			return
		}
	}
}