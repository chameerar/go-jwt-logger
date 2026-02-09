package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
)

func handleRequest(w http.ResponseWriter, r *http.Request) {
	// Only accept GET requests
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get Authorization header
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "Missing Authorization header", http.StatusUnauthorized)
		return
	}

	// Extract JWT token (typically "Bearer <token>")
	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
		http.Error(w, "Invalid Authorization header format. Expected: Bearer <token>", http.StatusUnauthorized)
		return
	}

	token := parts[1]

	// Parse JWT (decode without verification for logging purposes)
	claims, err := decodeJWT(token)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to decode JWT: %v", err), http.StatusBadRequest)
		return
	}

	// Log JWT contents
	log.Println("=== JWT Contents ===")
	claimsJSON, _ := json.MarshalIndent(claims, "", "  ")
	log.Println(string(claimsJSON))
	log.Println("===================")

	// Send success response
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "JWT logged successfully\n")
}

func decodeJWT(token string) (map[string]interface{}, error) {
	// JWT has three parts: header.payload.signature
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("invalid JWT format")
	}

	// Decode the payload (second part)
	payload := parts[1]

	// Add padding if necessary
	if l := len(payload) % 4; l > 0 {
		payload += strings.Repeat("=", 4-l)
	}

	// Base64 decode
	decoded, err := base64.URLEncoding.DecodeString(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to decode payload: %v", err)
	}

	// Parse JSON
	var claims map[string]interface{}
	if err := json.Unmarshal(decoded, &claims); err != nil {
		return nil, fmt.Errorf("failed to parse claims: %v", err)
	}

	return claims, nil
}

func main() {
	port := ":8080"

	http.HandleFunc("/log", handleRequest)

	log.Printf("JWT Logger server starting on port %s\n", port)
	log.Printf("Send GET requests with Authorization: Bearer <jwt-token>\n")

	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
