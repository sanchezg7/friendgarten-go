# Thinking-of-u-go

A Go server that provides REST endpoints for managing users and sending notifications to Expo, with PostgreSQL database support.

## Features

- PostgreSQL database integration using GORM
- Repository pattern for clean separation of concerns
- User management with Expo token storage
- Notification tracking with read status
- REST API endpoints for user and notification management
- Built with the popular Gin web framework

## Getting Started

### Prerequisites

- Go 1.20 or higher
- PostgreSQL 12 or higher

### Installation

1. Clone the repository
2. Install dependencies:
   ```
   go mod tidy
   ```
3. Set up PostgreSQL database:
   - Create a new database (e.g., `thinkingofudb`)
   - Configure database connection in `.env` file (see Configuration section)

### Configuration

1. Copy the sample environment file:
   ```
   cp .env.sample .env
   ```
2. Edit the `.env` file with your PostgreSQL credentials:
   ```
   # Database Configuration
   DB_HOST=localhost
   DB_PORT=5432
   DB_USER=your_postgres_user
   DB_PASSWORD=your_postgres_password
   DB_NAME=thinkingofudb
   DB_SSLMODE=disable

   # Server Configuration
   PORT=8080
   ```

### Running the Server

Start the server with:

```
go run main.go
```

The server will start on the port specified in your `.env` file (default: 8080).

## Data Models

### User Model

Stores user information with their Expo push notification token.

```go
type User struct {
    ID        uint      // Primary key
    ExpoToken string    // Expo push notification token
    CreatedAt time.Time // Creation timestamp
    UpdatedAt time.Time // Last update timestamp
    DeletedAt gorm.DeletedAt // Soft delete support
}
```

### Notification Model

Tracks notifications sent to users with read status.

```go
type Notification struct {
    ID        uint      // Primary key
    UserID    uint      // Foreign key to User
    Title     string    // Notification title
    Body      string    // Notification body
    SentAt    time.Time // When the notification was sent
    ReadAt    *time.Time // When the notification was read (null if unread)
    CreatedAt time.Time // Creation timestamp
    UpdatedAt time.Time // Last update timestamp
    DeletedAt gorm.DeletedAt // Soft delete support
}
```

## API Documentation

### User Endpoints

#### Register User

Registers a new user with an Expo token.

**URL**: `/users/register`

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
    "message": "User registered successfully",
    "user": {
      "id": 1,
      "expo_token": "ExpoTokenHere",
      "created_at": "2025-07-29T13:30:00Z",
      "updated_at": "2025-07-29T13:30:00Z"
    }
  }
  ```

#### Get User

Retrieves a user by ID.

**URL**: `/users/:id`

**Method**: `GET`

**Success Response**:
- **Code**: 200 OK
- **Content**: User object

#### Find User by Token

Finds a user by their Expo token.

**URL**: `/users/find`

**Method**: `POST`

**Request Body**:
```json
{
  "token": "ExpoTokenHere"
}
```

**Success Response**:
- **Code**: 200 OK
- **Content**: User object

### Notification Endpoints

#### Send Notification

Sends a notification to a user.

**URL**: `/notifications/send`

**Method**: `POST`

**Request Body**:
```json
{
  "user_id": 1,
  "title": "Notification Title",
  "body": "Notification Body"
}
```

**Success Response**:
- **Code**: 200 OK
- **Content**:
  ```json
  {
    "message": "Notification sent successfully",
    "notification": {
      "id": 1,
      "user_id": 1,
      "title": "Notification Title",
      "body": "Notification Body",
      "sent_at": "2025-07-29T13:35:00Z",
      "read_at": null,
      "created_at": "2025-07-29T13:35:00Z",
      "updated_at": "2025-07-29T13:35:00Z"
    }
  }
  ```

#### Get User Notifications

Retrieves all notifications for a user.

**URL**: `/notifications/user/:user_id`

**Method**: `GET`

**Success Response**:
- **Code**: 200 OK
- **Content**: Array of notification objects

#### Get Unread Notifications

Retrieves all unread notifications for a user.

**URL**: `/notifications/user/:user_id/unread`

**Method**: `GET`

**Success Response**:
- **Code**: 200 OK
- **Content**: Array of unread notification objects

#### Mark Notification as Read

Marks a notification as read.

**URL**: `/notifications/:id/read`

**Method**: `PUT`

**Success Response**:
- **Code**: 200 OK
- **Content**:
  ```json
  {
    "message": "Notification marked as read"
  }
  ```

### Legacy Endpoint

The original endpoint is maintained for backward compatibility:

**URL**: `/send-to-expo`

**Method**: `POST`

**Request Body**:
```json
{
  "token": "ExpoTokenHere"
}
```

This endpoint now registers the user if needed and stores the notification in the database.

## Example Usage

### Register a User

```bash
curl -X POST http://localhost:8080/users/register \
  -H "Content-Type: application/json" \
  -d '{"token": "ExpoTokenHere"}'
```

### Send a Notification

```bash
curl -X POST http://localhost:8080/notifications/send \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1,
    "title": "Hello",
    "body": "This is a test notification"
  }'
```

### Get User Notifications

```bash
curl -X GET http://localhost:8080/notifications/user/1
```

### Mark Notification as Read

```bash
curl -X PUT http://localhost:8080/notifications/1/read
```

## Development

The project follows a clean architecture with the following structure:

- `internal/models`: Data models
- `internal/repositories`: Database operations
- `internal/services`: Business logic
- `internal/handlers`: HTTP handlers
- `internal/config`: Configuration and database setup