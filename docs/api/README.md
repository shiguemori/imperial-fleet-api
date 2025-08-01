# Imperial Fleet API Documentation

## Overview

The Imperial Fleet API is a RESTful web service designed to manage the Imperial Fleet's spaceship operations. This API provides comprehensive endpoints for managing spaceships, users, authentication, and fleet statistics.

## Base URL

- **Development**: `http://localhost:8081/api/v1`
- **Production**: `https://api.imperial-fleet.com/api/v1`

## Authentication

The API uses JWT (JSON Web Tokens) for authentication. Most endpoints require a valid JWT token in the Authorization header.

### Authentication Flow

1. **Register** or **Login** to obtain access and refresh tokens
2. **Include** the access token in the Authorization header for subsequent requests
3. **Refresh** the access token when it expires using the refresh token

### Headers

```
Authorization: Bearer <access_token>
Content-Type: application/json
```

## Endpoints

### Authentication Endpoints

#### POST /auth/register

Register a new user account.

**Request Body:**
```json
{
  "email": "user@empire.com",
  "name": "Imperial Officer",
  "rank": "captain",
  "password": "securepassword123"
}
```

**Response:**
```json
{
  "user": {
    "id": 1,
    "email": "user@empire.com",
    "name": "Imperial Officer",
    "rank": "captain",
    "is_active": true,
    "created_at": "2024-01-15T10:30:00Z"
  },
  "tokens": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "expires_at": "2024-01-15T11:30:00Z"
  }
}
```

#### POST /auth/login

Authenticate user and obtain tokens.

**Request Body:**
```json
{
  "email": "user@empire.com",
  "password": "securepassword123"
}
```

**Response:**
```json
{
  "user": {
    "id": 1,
    "email": "user@empire.com",
    "name": "Imperial Officer",
    "rank": "captain",
    "is_active": true
  },
  "tokens": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "expires_at": "2024-01-15T11:30:00Z"
  }
}
```

#### POST /auth/refresh

Refresh access token using refresh token.

**Request Body:**
```json
{
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

**Response:**
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "expires_at": "2024-01-15T12:30:00Z"
}
```

#### POST /auth/logout

Logout user and invalidate tokens.

**Headers:**
```
Authorization: Bearer <access_token>
```

**Response:**
```json
{
  "message": "Successfully logged out"
}
```

### Spaceship Endpoints

#### GET /spaceships

Retrieve a list of spaceships with optional filtering and pagination.

**Query Parameters:**
- `page` (int): Page number (default: 1)
- `limit` (int): Items per page (default: 10, max: 100)
- `status` (string): Filter by status (operational, maintenance, damaged, destroyed, decommissioned)
- `class` (string): Filter by spaceship class
- `search` (string): Search in name and class
- `sort` (string): Sort field (name, class, value, created_at)
- `order` (string): Sort order (asc, desc)

**Example Request:**
```
GET /spaceships?page=1&limit=10&status=operational&sort=value&order=desc
```

**Response:**
```json
{
  "data": [
    {
      "id": 1,
      "name": "Imperial Star Destroyer",
      "class": "Star Destroyer",
      "crew": 37000,
      "image": "https://example.com/star-destroyer.jpg",
      "value": 150000000.00,
      "status": "operational",
      "armaments": [
        {
          "id": 1,
          "title": "Turbolaser Battery",
          "quantity": 60
        }
      ],
      "creator": {
        "id": 1,
        "name": "Imperial Administrator",
        "rank": "admiral"
      },
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T10:30:00Z"
    }
  ],
  "pagination": {
    "page": 1,
    "limit": 10,
    "total": 1,
    "total_pages": 1,
    "has_next": false,
    "has_prev": false
  }
}
```

#### GET /spaceships/{id}

Retrieve a specific spaceship by ID.

**Path Parameters:**
- `id` (int): Spaceship ID

**Response:**
```json
{
  "id": 1,
  "name": "Imperial Star Destroyer",
  "class": "Star Destroyer",
  "crew": 37000,
  "image": "https://example.com/star-destroyer.jpg",
  "value": 150000000.00,
  "status": "operational",
  "armaments": [
    {
      "id": 1,
      "title": "Turbolaser Battery",
      "quantity": 60
    },
    {
      "id": 2,
      "title": "Ion Cannon",
      "quantity": 60
    }
  ],
  "creator": {
    "id": 1,
    "name": "Imperial Administrator",
    "rank": "admiral"
  },
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

#### POST /spaceships

Create a new spaceship.

**Headers:**
```
Authorization: Bearer <access_token>
Content-Type: application/json
```

**Request Body:**
```json
{
  "name": "Imperial Star Destroyer",
  "class": "Star Destroyer",
  "crew": 37000,
  "image": "https://example.com/star-destroyer.jpg",
  "value": 150000000.00,
  "status": "operational",
  "armaments": [
    {
      "title": "Turbolaser Battery",
      "quantity": 60
    },
    {
      "title": "Ion Cannon",
      "quantity": 60
    }
  ]
}
```

**Response:**
```json
{
  "id": 1,
  "name": "Imperial Star Destroyer",
  "class": "Star Destroyer",
  "crew": 37000,
  "image": "https://example.com/star-destroyer.jpg",
  "value": 150000000.00,
  "status": "operational",
  "armaments": [
    {
      "id": 1,
      "title": "Turbolaser Battery",
      "quantity": 60
    },
    {
      "id": 2,
      "title": "Ion Cannon",
      "quantity": 60
    }
  ],
  "creator": {
    "id": 1,
    "name": "Imperial Administrator",
    "rank": "admiral"
  },
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

#### PUT /spaceships/{id}

Update an existing spaceship.

**Path Parameters:**
- `id` (int): Spaceship ID

**Headers:**
```
Authorization: Bearer <access_token>
Content-Type: application/json
```

**Request Body:**
```json
{
  "name": "Updated Star Destroyer",
  "class": "Star Destroyer",
  "crew": 38000,
  "image": "https://example.com/updated-star-destroyer.jpg",
  "value": 160000000.00,
  "status": "maintenance",
  "armaments": [
    {
      "id": 1,
      "title": "Turbolaser Battery",
      "quantity": 65
    },
    {
      "title": "Proton Torpedo Launcher",
      "quantity": 10
    }
  ]
}
```

**Response:**
```json
{
  "id": 1,
  "name": "Updated Star Destroyer",
  "class": "Star Destroyer",
  "crew": 38000,
  "image": "https://example.com/updated-star-destroyer.jpg",
  "value": 160000000.00,
  "status": "maintenance",
  "armaments": [
    {
      "id": 1,
      "title": "Turbolaser Battery",
      "quantity": 65
    },
    {
      "id": 3,
      "title": "Proton Torpedo Launcher",
      "quantity": 10
    }
  ],
  "creator": {
    "id": 1,
    "name": "Imperial Administrator",
    "rank": "admiral"
  },
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T11:45:00Z"
}
```

#### DELETE /spaceships/{id}

Delete a spaceship.

**Path Parameters:**
- `id` (int): Spaceship ID

**Headers:**
```
Authorization: Bearer <access_token>
```

**Response:**
```json
{
  "message": "Spaceship deleted successfully"
}
```

#### GET /spaceships/stats

Get fleet statistics.

**Headers:**
```
Authorization: Bearer <access_token>
```

**Response:**
```json
{
  "total_spaceships": 150,
  "total_crew": 5500000,
  "total_value": 75000000000.00,
  "average_crew": 36666,
  "average_value": 500000000.00,
  "by_status": {
    "operational": 120,
    "maintenance": 20,
    "damaged": 8,
    "destroyed": 1,
    "decommissioned": 1
  },
  "by_class": {
    "Star Destroyer": 50,
    "TIE Fighter": 80,
    "Death Star": 1,
    "Super Star Destroyer": 5,
    "Interdictor": 14
  },
  "top_valuable": [
    {
      "id": 1,
      "name": "Death Star",
      "value": 1000000000000.00
    },
    {
      "id": 2,
      "name": "Executor",
      "value": 1000000000.00
    }
  ]
}
```

### User Endpoints

#### GET /users/profile

Get current user profile.

**Headers:**
```
Authorization: Bearer <access_token>
```

**Response:**
```json
{
  "id": 1,
  "email": "user@empire.com",
  "name": "Imperial Officer",
  "rank": "captain",
  "is_active": true,
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

#### PUT /users/profile

Update current user profile.

**Headers:**
```
Authorization: Bearer <access_token>
Content-Type: application/json
```

**Request Body:**
```json
{
  "name": "Updated Imperial Officer",
  "rank": "commander"
}
```

**Response:**
```json
{
  "id": 1,
  "email": "user@empire.com",
  "name": "Updated Imperial Officer",
  "rank": "commander",
  "is_active": true,
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T11:45:00Z"
}
```

## Data Models

### User

```json
{
  "id": "integer",
  "email": "string (unique, required)",
  "name": "string (required)",
  "rank": "string (enum: admiral, captain, commander, lieutenant, ensign)",
  "is_active": "boolean",
  "created_at": "datetime",
  "updated_at": "datetime"
}
```

### Spaceship

```json
{
  "id": "integer",
  "name": "string (unique, required)",
  "class": "string (required)",
  "crew": "integer (required, min: 1)",
  "image": "string (url)",
  "value": "decimal (required, min: 0)",
  "status": "string (enum: operational, maintenance, damaged, destroyed, decommissioned)",
  "created_by": "integer (user_id)",
  "created_at": "datetime",
  "updated_at": "datetime"
}
```

### Armament

```json
{
  "id": "integer",
  "spaceship_id": "integer (required)",
  "title": "string (required)",
  "quantity": "integer (required, min: 1)",
  "created_at": "datetime",
  "updated_at": "datetime"
}
```

## Error Responses

The API uses standard HTTP status codes and returns error responses in a consistent format.

### Error Format

```json
{
  "error": {
    "code": "ERROR_CODE",
    "message": "Human readable error message",
    "details": "Additional error details (optional)",
    "timestamp": "2024-01-15T10:30:00Z",
    "path": "/api/v1/spaceships"
  }
}
```

### Common Error Codes

| Status Code | Error Code | Description |
|-------------|------------|-------------|
| 400 | VALIDATION_ERROR | Request validation failed |
| 401 | UNAUTHORIZED | Authentication required |
| 403 | FORBIDDEN | Insufficient permissions |
| 404 | NOT_FOUND | Resource not found |
| 409 | CONFLICT | Resource already exists |
| 422 | UNPROCESSABLE_ENTITY | Invalid request data |
| 429 | RATE_LIMIT_EXCEEDED | Too many requests |
| 500 | INTERNAL_ERROR | Internal server error |

### Example Error Responses

#### Validation Error (400)

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Request validation failed",
    "details": {
      "name": ["Name is required"],
      "crew": ["Crew must be at least 1"]
    },
    "timestamp": "2024-01-15T10:30:00Z",
    "path": "/api/v1/spaceships"
  }
}
```

#### Unauthorized (401)

```json
{
  "error": {
    "code": "UNAUTHORIZED",
    "message": "Authentication required",
    "timestamp": "2024-01-15T10:30:00Z",
    "path": "/api/v1/spaceships"
  }
}
```

#### Not Found (404)

```json
{
  "error": {
    "code": "NOT_FOUND",
    "message": "Spaceship not found",
    "timestamp": "2024-01-15T10:30:00Z",
    "path": "/api/v1/spaceships/999"
  }
}
```

#### Rate Limit Exceeded (429)

```json
{
  "error": {
    "code": "RATE_LIMIT_EXCEEDED",
    "message": "Too many requests. Please try again later.",
    "details": "Rate limit: 100 requests per minute",
    "timestamp": "2024-01-15T10:30:00Z",
    "path": "/api/v1/spaceships"
  }
}
```

## Rate Limiting

The API implements rate limiting to ensure fair usage and system stability.

### Rate Limits

- **Global**: 1000 requests per minute per IP
- **Authentication**: 10 requests per minute per IP
- **API Endpoints**: 100 requests per minute per authenticated user

### Rate Limit Headers

The API includes rate limit information in response headers:

```
X-RateLimit-Limit: 100
X-RateLimit-Remaining: 95
X-RateLimit-Reset: 1642248600
```

## Pagination

List endpoints support pagination using query parameters.

### Pagination Parameters

- `page`: Page number (default: 1)
- `limit`: Items per page (default: 10, max: 100)

### Pagination Response

```json
{
  "data": [...],
  "pagination": {
    "page": 1,
    "limit": 10,
    "total": 150,
    "total_pages": 15,
    "has_next": true,
    "has_prev": false
  }
}
```

## Filtering and Sorting

### Filtering

Most list endpoints support filtering using query parameters:

- `status`: Filter by status
- `class`: Filter by class
- `search`: Search in multiple fields

### Sorting

Use `sort` and `order` parameters:

- `sort`: Field to sort by
- `order`: Sort direction (`asc` or `desc`)

Example:
```
GET /spaceships?sort=value&order=desc&status=operational
```

## Webhooks

The API supports webhooks for real-time notifications of important events.

### Supported Events

- `spaceship.created`
- `spaceship.updated`
- `spaceship.deleted`
- `user.registered`
- `auth.login`

### Webhook Payload

```json
{
  "event": "spaceship.created",
  "timestamp": "2024-01-15T10:30:00Z",
  "data": {
    "spaceship": {
      "id": 1,
      "name": "Imperial Star Destroyer",
      ...
    }
  }
}
```

## SDK and Libraries

### Official SDKs

- **Go**: `go get github.com/imperial-fleet/go-sdk`
- **JavaScript**: `npm install @imperial-fleet/js-sdk`
- **Python**: `pip install imperial-fleet-sdk`

### Example Usage (JavaScript)

```javascript
import { ImperialFleetAPI } from '@imperial-fleet/js-sdk';

const api = new ImperialFleetAPI({
  baseURL: 'https://api.imperial-fleet.com',
  apiKey: 'your-api-key'
});

// Get spaceships
const spaceships = await api.spaceships.list({
  status: 'operational',
  limit: 20
});

// Create spaceship
const newSpaceship = await api.spaceships.create({
  name: 'New Star Destroyer',
  class: 'Star Destroyer',
  crew: 37000,
  value: 150000000.00
});
```

## Testing

### Postman Collection

Import the Postman collection for easy API testing:

```bash
curl -o imperial-fleet-api.postman_collection.json \
  https://api.imperial-fleet.com/docs/postman/collection.json
```

### cURL Examples

#### Login
```bash
curl -X POST https://api.imperial-fleet.com/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email": "admin@empire.com", "password": "admin123"}'
```

#### Get Spaceships
```bash
curl -X GET https://api.imperial-fleet.com/api/v1/spaceships \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"
```

#### Create Spaceship
```bash
curl -X POST https://api.imperial-fleet.com/api/v1/spaceships \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test Destroyer",
    "class": "Star Destroyer",
    "crew": 35000,
    "value": 140000000.00,
    "status": "operational"
  }'
```

## Support

For API support and questions:

- **Documentation**: [https://docs.imperial-fleet.com](https://docs.imperial-fleet.com)
- **Support Email**: api-support@imperial-fleet.com
- **GitHub Issues**: [https://github.com/imperial-fleet/api/issues](https://github.com/imperial-fleet/api/issues)

## Changelog

### v1.0.0 (2024-01-15)
- Initial API release
- Authentication endpoints
- Spaceship management
- User management
- Fleet statistics

### v1.1.0 (2024-02-01)
- Added filtering and sorting
- Improved error handling
- Rate limiting implementation
- Webhook support

---

This documentation is automatically generated and kept up to date with the latest API changes.

