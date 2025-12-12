# Go HTTP Server

A simple, production-ready HTTP server built with Go that serves static files and handles form submissions.

## Features

- ✅ Static file serving
- ✅ Form handling with input validation
- ✅ Security headers middleware
- ✅ Request logging
- ✅ Graceful shutdown
- ✅ Configurable via environment variables
- ✅ Proper error handling
- ✅ HTTP timeouts

## Prerequisites

- Go 1.21 or higher
- Linux/macOS/Windows

## Installation

1. Clone or navigate to the project directory:
```bash
cd src/go-server
```

2. Install dependencies (if any):
```bash
go mod download
```

## Running the Server

### Basic Usage

```bash
go run main.go
```

The server will start on port 8080 by default.

### Using Environment Variables

You can configure the port using the `PORT` environment variable:

```bash
PORT=3000 go run main.go
```

Or export it:
```bash
export PORT=3000
go run main.go
```

### Building and Running

Build the binary:
```bash
go build -o server main.go
```

Run the binary:
```bash
./server
```

## API Endpoints

- `GET /` - Serves static files from the `static/` directory
- `GET /hello` - Returns a simple "Hello!" message
- `POST /form` - Handles form submissions with name and address fields

## Project Structure

```
go-server/
├── main.go          # Main server code
├── go.mod           # Go module file
├── .gitignore       # Git ignore rules
├── README.md        # This file
└── static/          # Static files directory
    ├── index.html   # Home page
    └── form.html    # Form page
```

## Security Features

- Security headers (X-Content-Type-Options, X-Frame-Options, etc.)
- Input validation and sanitization
- XSS prevention
- HTTP method validation

## Improvements Made

1. **Fixed Critical Bugs**
   - Added missing return statement in `helloHandler`
   - Fixed form field case mismatch (handles both "address" and "Address")

2. **Code Quality**
   - Added proper error handling with HTTP status codes
   - Implemented graceful shutdown
   - Added request logging middleware
   - Added security headers middleware
   - Input validation and sanitization

3. **Configuration**
   - Environment variable support for port
   - Configurable HTTP timeouts
   - Proper server configuration

4. **Project Structure**
   - Added `go.mod` for dependency management
   - Added `.gitignore` file
   - Created comprehensive README

## Development

### Running Tests

```bash
go test ./...
```

### Code Formatting

```bash
go fmt ./...
```

### Linting

Consider using `golangci-lint`:
```bash
golangci-lint run
```



## License

This project is for educational purposes.

