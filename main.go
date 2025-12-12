package main

import (
	"context"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

// Config holds server configuration
type Config struct {
	Port         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}

// FormData represents the form submission data
type FormData struct {
	Name    string
	Address string
}

// securityHeaders adds security headers to responses
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-XSS-Protection", "1; mode=block")
		w.Header().Set("Content-Security-Policy", "default-src 'self'")
		next.ServeHTTP(w, r)
	})
}

// loggingMiddleware logs HTTP requests
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s %v", r.Method, r.RequestURI, r.RemoteAddr, time.Since(start))
	})
}

// validateInput sanitizes and validates form input
func validateInput(input string) string {
	// Trim whitespace
	input = strings.TrimSpace(input)
	// Basic XSS prevention - escape HTML
	input = strings.ReplaceAll(input, "<", "&lt;")
	input = strings.ReplaceAll(input, ">", "&gt;")
	return input
}

func formHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, fmt.Sprintf("ParseForm() err: %v", err), http.StatusBadRequest)
		return
	}

	// Get and validate form values (handle both "address" and "Address" for compatibility)
	name := validateInput(r.FormValue("name"))
	address := validateInput(r.FormValue("address"))
	if address == "" {
		// Try uppercase "Address" for backward compatibility
		address = validateInput(r.FormValue("Address"))
	}

	// Validate required fields
	if name == "" {
		http.Error(w, "Name is required", http.StatusBadRequest)
		return
	}

	// Set content type
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	// Use template for better output formatting
	tmpl := `
	<!DOCTYPE html>
	<html>
	<head>
		<title>Form Submission</title>
		<meta charset="UTF-8">
	</head>
	<body>
		<h2>POST request successful!</h2>
		<p><strong>Name:</strong> {{.Name}}</p>
		<p><strong>Address:</strong> {{.Address}}</p>
		<a href="/form.html">Submit another form</a> | <a href="/">Home</a>
	</body>
	</html>
	`
	
	t, err := template.New("result").Parse(tmpl)
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		log.Printf("Template error: %v", err)
		return
	}

	data := FormData{
		Name:    name,
		Address: address,
	}

	if err := t.Execute(w, data); err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		log.Printf("Template execution error: %v", err)
		return
	}
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/hello" {
		http.Error(w, "404 Not Found", http.StatusNotFound)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return // Fixed: missing return statement
	}
	
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintf(w, "Hello!")
}

func getConfig() *Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	return &Config{
		Port:         port,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
}

func main() {
	config := getConfig()

	// Setup file server for static files
	fileServer := http.FileServer(http.Dir("./static"))
	http.Handle("/", loggingMiddleware(securityHeaders(fileServer)))
	http.HandleFunc("/form", loggingMiddleware(securityHeaders(http.HandlerFunc(formHandler))).ServeHTTP)
	http.HandleFunc("/hello", loggingMiddleware(securityHeaders(http.HandlerFunc(helloHandler))).ServeHTTP)

	// Create HTTP server with timeouts
	srv := &http.Server{
		Addr:         ":" + config.Port,
		ReadTimeout:  config.ReadTimeout,
		WriteTimeout: config.WriteTimeout,
		IdleTimeout:  config.IdleTimeout,
	}

	// Channel to listen for interrupt signals
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	// Start server in a goroutine
	go func() {
		log.Printf("Starting server at port %s\n", config.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Wait for interrupt signal
	<-stop
	log.Println("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server stopped")
}
