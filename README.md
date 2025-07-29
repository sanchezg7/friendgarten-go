# Thinking-of-u-go

A simple Go server that provides a REST endpoint for sending notifications to Expo.

## Features

- REST API endpoint for sending push notifications to Expo
- Simple JSON interface
- Built with the popular Gin web framework

## Getting Started

### Prerequisites

- Go 1.20 or higher

### Installation

1. Clone the repository
2. Install dependencies:
   ```
   go mod tidy
   ```

### Running the Server

Start the server with:

```
go run main.go
```

The server will start on port 8080.

## API Documentation

### Send Notification to Expo

Sends a notification to Expo using the provided token.

**URL**: `/send-to-expo`

**Method**: `POST`

**Request Body**:

```json
{
  "token": "ExpoTokenHere"
}
```

**Success Response**:

- **Code**: 200 OK
- **Content**:
  ```json
  {
    "success": true,
    "message": "Request sent to Expo",
    "token": "ExpoTokenHere"
  }
  ```

**Error Responses**:

- **Code**: 400 Bad Request
  - **Content**: `{"error": "Invalid request format or missing token"}`

- **Code**: 500 Internal Server Error
  - **Content**: `{"error": "Failed to send notification to Expo", "details": "error message"}`

## Example Usage

Using curl:

```bash
curl -X POST http://localhost:8080/send-to-expo \
  -H "Content-Type: application/json" \
  -d '{"token": "ExpoTokenHere"}'
```

Using JavaScript fetch:

```javascript
fetch('http://localhost:8080/send-to-expo', {
  method: 'POST',
  headers: {
    'Content-Type': 'application/json',
  },
  body: JSON.stringify({
    token: 'ExpoTokenHere',
  }),
})
.then(response => response.json())
.then(data => console.log(data))
.catch((error) => console.error('Error:', error));
```

## Notes

- Replace `ExpoTokenHere` with your actual Expo push notification token
- The server sends a test notification with a fixed title and body
- In a production environment, you might want to use Expo's official SDK