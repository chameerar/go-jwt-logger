# JWT Logger

A simple Go application that receives GET requests with JWT authentication headers and logs the decoded JWT payload contents.

## Features

- Accepts GET requests with JWT tokens in the Authorization header
- Decodes and logs JWT payload (claims) in formatted JSON
- Handles invalid tokens and missing headers with appropriate error responses
- No external dependencies required

## Installation

Make sure you have Go installed on your system.

## Usage

### Start the server

```bash
go run main.go
```

The server will start on port 8080.

### Send a request

Send a GET request with a JWT token in the Authorization header:

```bash
curl -X GET http://localhost:8080 \
  -H "Authorization: Bearer <your-jwt-token>"
```

## Response

On success, the server will:
- Log the decoded JWT claims to the console
- Return a 200 OK status with "JWT logged successfully"

## Error Handling

- **405 Method Not Allowed**: Non-GET requests
- **401 Unauthorized**: Missing or invalid Authorization header
- **400 Bad Request**: Invalid JWT format or decoding failure

## Note

This application decodes JWTs without signature verification. It's designed for logging and debugging purposes only. Do not use in production for authentication or authorization.
