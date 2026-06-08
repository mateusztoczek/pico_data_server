package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
)

const httpPort = ":8090"

func hello(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	fmt.Fprintln(w, "server working")
}

func measurement(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(req.Body)
	if err != nil {
		http.Error(w, "failed to read body", http.StatusBadRequest)
		return
	}
	defer req.Body.Close()

	fmt.Println("=== POMIAR ===")
	fmt.Printf("Path: %s\n", req.URL.Path)
	fmt.Printf("Remote: %s\n", req.RemoteAddr)
	fmt.Println(string(body))
	fmt.Println("=============================")

	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("OK\n"))
}

func headers(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "text/plain")

	for name, values := range req.Header {
		for _, value := range values {
			fmt.Fprintf(w, "%s: %s\n", name, value)
		}
	}
}

func main() {

	http.HandleFunc("/hello", hello)
	http.HandleFunc("/measurement", measurement)
	http.HandleFunc("/headers", headers)

	log.Printf("HTTP server listening on %s\n", httpPort)

	if err := http.ListenAndServe(httpPort, nil); err != nil {
		log.Fatal(err)
	}
}
