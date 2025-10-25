package main

import (
	"LongPolling/client"
	"LongPolling/handlers"
	"LongPolling/queue"
	"fmt"
	"log"
	"net/http"
	"time"
)

func main() {
	// Create message queue
	messageQueue := queue.NewMessageQueue()

	// create handlers
	handler := handlers.NewHandler(messageQueue)

	// Setup routes
	http.HandleFunc("/poll", handler.LongPollingHandler)
	http.HandleFunc("/send", handler.SendMessageHandler)

	// Start server in goroutine
	go func() {
		fmt.Println("🚀 Server starting on http://localhost:8080")
		fmt.Println("\n📡 Endpoints:")
		fmt.Println("  GET  /poll?lastId=X  - Long poll for new messages")
		fmt.Println("  POST /send          - Send a new message")
		fmt.Println()

		if err := http.ListenAndServe(":8080", nil); err != nil {
			log.Fatal(err)
		}
	}()

	// wait for server to start
	time.Sleep(1 * time.Second)

	// run demo
	runDemo(messageQueue)
}

func runDemo(messageQueue *queue.MessageQueue) {
	baseURL := "http://localhost:8080"

	// Start multiple clients
	fmt.Println("👥 Starting clients...")
	go client.NewClient(1, baseURL).StartPolling(5)
	go client.NewClient(2, baseURL).StartPolling(5)

	// Wait for clients to start polling
	time.Sleep(2 * time.Second)

	// Send messages at intervals
	fmt.Println("\n📨 Sending messages from server...")

	time.Sleep(3 * time.Second)
	messageQueue.AddMessage("Hello from server! This is message 1")
	fmt.Println("✅ Sent message 1")

	time.Sleep(5 * time.Second)
	messageQueue.AddMessage("Another important update - message 2")
	fmt.Println("✅ Sent message 2")

	time.Sleep(4 * time.Second)
	messageQueue.AddMessage("Final message from the demo - message 3")
	fmt.Println("✅ Sent message 3")

	// Keep server running to complete all polls
	time.Sleep(25 * time.Second)
	fmt.Println("\n✨ Demo completed!")
}
