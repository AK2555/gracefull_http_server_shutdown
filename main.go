package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	fmt.Println("Hello World!")

	server := &http.Server{
		Addr: ":8080",
		//Use timeouts to prevent slow client attacks and aid graceful shutdown
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	http.HandleFunc("/", helloHandler)
	http.HandleFunc("/slow", slowHandler)
	http.HandleFunc("/health", healthHandler)

	// Create a channel to listen for OS signals (SIGINT, SIGTERM)
	stopChan := make(chan os.Signal, 1)
	// signal.Notify relays incoming OS signals to the 'stopChan'
	signal.Notify(stopChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Println("Server starting on http://localhost:8080")
		log.Println("Available endpoints:")
		log.Println("  -http://localhost:8080/  (Hello World)")
		log.Println("  -http://localhost:8080/slow (Simulates slow request)")
		log.Println("  -http://localhost:8080/health  (Health check)")
		log.Println("Press control+c to shut down...")

		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("HTTP server error: %v",err)
		}
		log.Println("Stopped serving new connections.")
	}()

	<-stopChan

	log.Println("Received shutdown signal , shutting down gracefully....")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server excited successfully")

}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("Received request: %s %s from %s", r.Method, r.URL.Path, r.RemoteAddr)
	fmt.Println(w, "Hello, World!")
	fmt.Println(w, "Server is running successfully!")
	fmt.Println(w, "Time:", time.Now().Format("2006-01-02 15:04:05"))
}

func slowHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("Received request: %s %s from %s", r.Method, r.URL.Path, r.RemoteAddr)
	fmt.Println(w, "Processing your request...")

	// Simulate a slow operation
	time.Sleep(3 * time.Second)

	fmt.Println(w, "Slow request completed!")
	fmt.Println(w, "Time:", time.Now().Format("2006-01-02 15:04:05"))
	log.Printf("Slow request completed for %s", r.RemoteAddr)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("Health check: %s %s from %s", r.Method, r.URL.Path, r.RemoteAddr)
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"status": "OK"}`)
}
