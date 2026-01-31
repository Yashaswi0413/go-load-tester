package main

import (
	"fmt"
	"math/rand"
	"net/http"
	"time"
)

func main() {
	http.HandleFunc("/", handler)
	port := ":8080"
	fmt.Printf("Mock Server Running on http://localhost%s\n", port)
	fmt.Println("   - Simulating Latency: 50ms - 500ms")
	fmt.Println("   - Simulating Errors:  10% chance")

	if err := http.ListenAndServe(port, nil); err != nil {
		fmt.Printf("Server failed to start: %v\n", err)
		panic(err)
	}
}

func handler(w http.ResponseWriter, r *http.Request) {
	// simulate latency between 50ms to 500ms
	delay := time.Duration(rand.Intn(450)+50) * time.Millisecond
	time.Sleep(delay)

	// simulate a 10% chance of error
	if rand.Intn(100) < 10 {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("500 Internal Server Error"))
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}
