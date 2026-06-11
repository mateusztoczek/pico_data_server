package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
)

const httpAddr = ":8090"
const udpAddr = "0.0.0.0:40001"

type DeviceInfo struct {
	MAC        string
	DeviceID   string
	Firmware   string
	Hardware   string
	RemoteAddr string
}

var (
	devicesMu sync.Mutex
	devices   = make(map[string]DeviceInfo)
)

func parseRequest(msg string) map[string]string {
	result := make(map[string]string)

	msgParts := strings.Fields(msg)
	for _, part := range msgParts {
		key, value, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		result[key] = value
	}

	return result
}

func rememberDevice(message string, clientAddr *net.UDPAddr) DeviceInfo {
	values := parseRequest(message)

	mac := values["mac"]
	if mac == "" {
		mac = "unknown"
	}

	deviceID := "freezer-test-001"

	device := DeviceInfo{
		MAC:        mac,
		DeviceID:   deviceID,
		Firmware:   values["fw"],
		Hardware:   values["hw"],
		RemoteAddr: clientAddr.String(),
	}

	devicesMu.Lock()
	devices[mac] = device
	devicesMu.Unlock()

	log.Printf("Device remembered: mac=%s device_id=%s fw=%s hw=%s remote=%s\n", device.MAC, device.DeviceID,
		device.Firmware, device.Hardware, device.RemoteAddr)

	return device
}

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

func handleDiscovery(msg string, clientAddr *net.UDPAddr) (string, bool) {
	if !strings.HasPrefix(msg, "DISCOVER ") {
		return "", false
	}

	if !strings.Contains(msg, "freezer_sensor_v1") {
		return "", false
	}

	device := rememberDevice(msg, clientAddr)
	resp := buildDiscoveryResponse(device)

	return resp, true
}

func buildDiscoveryResponse(device DeviceInfo) string {
	return fmt.Sprintf(
		"CONFIG freezer_sensor_v1 device_id=%s server_ip=192.168.1.100 server_port=8090 http_path=/measurement interval_s=10",
		device.DeviceID,
	)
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

		response, ok := handleDiscovery(message, clientAddr)
		if !ok {
			continue
		}

		written, err := conn.WriteToUDP([]byte(response), clientAddr)
		if err != nil {
			log.Printf("UDP write error: %v", err)
			continue
		}

		log.Printf("UDP response sent to %s, bytes=%d\n", clientAddr, written)
	}
}

func main() {
	go runUDPDiscoveryServer()
	runHTTPServer()
}
