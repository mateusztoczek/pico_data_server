package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
)

const httpAddr = ":8090"
const udpAddr = ":40001"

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

func runHTTPServer() {
	http.HandleFunc("/hello", hello)
	http.HandleFunc("/measurement", measurement)
	http.HandleFunc("/headers", headers)

	log.Printf("HTTP server listening on %s\n", httpAddr)

	if err := http.ListenAndServe(httpAddr, nil); err != nil {
		log.Fatal(err)
	}
}

func runUDPDiscoveryServer() {
	addr, err := net.ResolveUDPAddr("udp", udpAddr)
	if err != nil {
		log.Fatalf("UDP resolve error: %v", err)
	}

	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		log.Fatalf("UDP listen error: %v", err)
	}
	defer conn.Close()

	log.Printf("UDP discovery listening on %s\n", udpAddr)

	buffer := make([]byte, 1024)

	for {
		n, clientAddr, err := conn.ReadFromUDP(buffer)
		if err != nil {
			log.Printf("UDP read error: %v", err)
			continue
		}

		message := string(buffer[:n])
		log.Printf("UDP from %s: %s\n", clientAddr, message)

		response := "CONFIG freezer_sensor_v1 device_id=freezer-test-001 server_ip=192.168.1.100 server_port=8090 http_path=/measurement interval_s=10"

		_, err = conn.WriteToUDP([]byte(response), clientAddr)
		if err != nil {
			log.Printf("UDP write error: %v", err)
		}
	}
}

func main() {
	go runUDPDiscoveryServer()
	runHTTPServer()
}
