# Imperial Fleet API

[![Go Version](https://img.shields.io/badge/Go-1.24+-blue.svg)](https://golang.org)
[![Docker](https://img.shields.io/badge/Docker-Ready-blue.svg)](https://docker.com)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
[![API Documentation](https://img.shields.io/badge/API-Documented-orange.svg)](docs/api)

A comprehensive, enterprise-grade REST API for managing the Imperial Fleet's spaceship operations, built with modern Go practices and following clean architecture principles.

## 🌟 Features

### Core Functionality
- **Spaceship Management**: Complete CRUD operations for fleet vessels
- **User Authentication**: JWT-based authentication with role-based access control
- **Armament Tracking**: Detailed weapon systems management
- **Fleet Statistics**: Real-time analytics and reporting

### Enterprise Features
- **Microservices Architecture**: Clean, hexagonal architecture with clear separation of concerns
- **Observability**: Comprehensive logging, metrics, and distributed tracing
- **High Availability**: Health checks, graceful shutdowns, and circuit breakers
- **Security**: Rate limiting, CORS, security headers, and input validation
- **Performance**: Redis caching, database optimization, and connection pooling
- **Monitoring**: Prometheus metrics and Grafana dashboards

## 🏗️ Architecture

The Imperial Fleet API follows a hexagonal (ports and adapters) architecture pattern, ensuring clean separation between business logic and external dependencies.

```
├── cmd/                    # Application entry points
├── internal/
│   ├── domain/            # Business logic and entities
│   ├── application/       # Use cases and DTOs
│   ├── infrastructure/    # External dependencies
│   └── presentation/      # HTTP handlers and middleware
├── pkg/                   # Shared utilities
├── test/                  # Test suites
├── docs/                  # Documentation
├── scripts/               # Deployment and utility scripts
└── monitoring/            # Observability configuration
```

## 🚀 Quick Start

### Prerequisites

- **Go 1.24+**
- **Docker & Docker Compose**
- **PostgreSQL 15+**
- **Redis 7+**

### Local Development

1. **Clone the repository**
   ```bash
   git clone https://github.com/imperial-fleet/api.git
   cd imperial-fleet-api
   ```

2. **Setup development environment**
   ```bash
   make setup
   ```

3. **Generate SSL certificates**
   ```bash
   make ssl-generate
   ```

4. **Start services**
   ```bash
   make docker-run
   ```

### Access services
   - API: http://localhost
   - Prometheus: http://localhost:9090
   - Grafana: http://localhost:3000
   - Jaeger: http://localhost:16686

## 📖 API Documentation

### Authentication

All API endpoints (except health checks) require authentication via JWT tokens.

```bash
# Login to get access token
curl -X POST https://localhost/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email": "admin@empire.com", "password": "admin123"}'
```

### Core Endpoints

#### Spaceships

```bash
# List all spaceships
GET /api/v1/spaceships

# Get spaceship by ID
GET /api/v1/spaceships/{id}

# Create new spaceship
POST /api/v1/spaceships

# Update spaceship
PUT /api/v1/spaceships/{id}

# Delete spaceship
DELETE /api/v1/spaceships/{id}

# Get fleet statistics
GET /api/v1/spaceships/stats
```

#### Authentication

```bash
# Register new user
POST /api/v1/auth/register

# User login
POST /api/v1/auth/login

# Refresh token
POST /api/v1/auth/refresh

# User logout
POST /api/v1/auth/logout
```

### Request/Response Examples

#### Create Spaceship

**Request:**
```json
POST /api/v1/spaceships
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

## 🔧 Configuration

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `ENV` | Environment (development/production) | `development` |
| `SERVER_HOST` | Server bind address | `0.0.0.0` |
| `SERVER_PORT` | Server port | `8080` |
| `DB_HOST` | PostgreSQL host | `localhost` |
| `DB_PORT` | PostgreSQL port | `5432` |
| `DB_NAME` | Database name | `imperial_fleet` |
| `DB_USER` | Database user | `imperial_user` |
| `DB_PASSWORD` | Database password | `imperial_password` |
| `REDIS_HOST` | Redis host | `localhost` |
| `REDIS_PORT` | Redis port | `6379` |
| `JWT_SECRET` | JWT signing secret | `change-in-production` |
| `JWT_ACCESS_TOKEN_TTL` | Access token TTL (seconds) | `3600` |
| `JWT_REFRESH_TOKEN_TTL` | Refresh token TTL (seconds) | `86400` |
| `LOG_LEVEL` | Logging level | `info` |
| `LOG_FORMAT` | Log format (json/text) | `json` |

### Database Configuration

The application uses PostgreSQL with GORM for database operations. Connection pooling and performance optimizations are configured automatically.

### Redis Configuration

Redis is used for:
- Session storage
- Rate limiting
- Caching frequently accessed data
- Distributed locks

## 🧪 Testing

### Running Tests

```bash
# Run all tests
make test

# Run unit tests only
make test-unit

# Run integration tests only
make test-integration

# Generate coverage report
make test-coverage

# Run benchmarks
make benchmark
```

### Test Structure

- **Unit Tests**: Located in `test/unit/`
- **Integration Tests**: Located in `test/integration/`
- **Mocks**: Generated mocks in `test/mocks/`

### Coverage Goals

- **Unit Test Coverage**: > 80%
- **Integration Test Coverage**: > 70%
- **Critical Path Coverage**: 100%

## 📊 Monitoring & Observability

### Metrics

The application exposes Prometheus metrics at `/metrics`:

- **HTTP Metrics**: Request count, duration, response size
- **Database Metrics**: Connection pool, query performance
- **Business Metrics**: Fleet statistics, user activity
- **System Metrics**: Memory usage, goroutines, uptime

### Logging

Structured logging with configurable levels:

```json
{
  "timestamp": "2024-01-15T10:30:00Z",
  "level": "info",
  "message": "GET /api/v1/spaceships",
  "trace_id": "abc123",
  "request_id": "req-456",
  "user_id": "1",
  "method": "GET",
  "path": "/api/v1/spaceships",
  "status_code": 200,
  "latency": "45ms"
}
```

### Tracing

Distributed tracing with Jaeger integration:

- **HTTP Requests**: Automatic span creation
- **Database Operations**: Query tracing
- **Cache Operations**: Redis operation tracing
- **External Services**: HTTP client tracing

### Health Checks

Multiple health check endpoints:

- `/health` - Overall application health
- `/ready` - Readiness for traffic
- `/live` - Liveness check

## 🔒 Security

### Authentication & Authorization

- **JWT Tokens**: Secure token-based authentication
- **Role-Based Access**: Different permissions for different ranks
- **Token Refresh**: Automatic token renewal
- **Secure Logout**: Token invalidation

### Security Headers

- **HSTS**: HTTP Strict Transport Security
- **CSP**: Content Security Policy
- **X-Frame-Options**: Clickjacking protection
- **X-Content-Type-Options**: MIME type sniffing protection

### Rate Limiting

- **Global Rate Limit**: 1000 requests/minute
- **Authentication Rate Limit**: 10 requests/minute
- **API Rate Limit**: 100 requests/minute

### Input Validation

- **Request Validation**: Comprehensive input validation
- **SQL Injection Protection**: Parameterized queries
- **XSS Protection**: Input sanitization
- **CSRF Protection**: Token-based CSRF protection

## 🚀 Deployment

### Docker Deployment

The application includes multi-stage Dockerfiles for optimal image size and security:

```bash
# Build production image
docker build -t imperial-fleet-api:latest .

# Run with Docker Compose
docker-compose up -d
```

## 🛠️ Development

### Code Style

The project follows Go best practices:

- **gofmt**: Code formatting
- **golangci-lint**: Comprehensive linting
- **go vet**: Static analysis
- **goimports**: Import organization

### Contributing

1. Fork the repository
2. Create a feature branch
3. Write tests for new functionality
4. Ensure all tests pass
5. Submit a pull request

### Development Tools

```bash
# Install development tools
make install-tools

# Format code
make format

# Run linter
make lint
```

## 📈 Performance

### Benchmarks

Current performance benchmarks:

- **API Response Time**: < 100ms (95th percentile)
- **Database Queries**: < 50ms (average)
- **Memory Usage**: < 512MB (typical)
- **Concurrent Users**: 1000+ (tested)

### Optimization Features

- **Connection Pooling**: Database and Redis connections
- **Query Optimization**: Indexed queries and efficient joins
- **Caching Strategy**: Multi-level caching
- **Compression**: Gzip response compression

## 🔧 Troubleshooting

### Common Issues

#### Database Connection Issues

```bash
# Check database connectivity
docker-compose exec postgres pg_isready -U imperial_user

# View database logs
docker-compose logs postgres
```

#### Redis Connection Issues

```bash
# Check Redis connectivity
docker-compose exec redis redis-cli ping

# View Redis logs
docker-compose logs redis
```

#### Application Logs

```bash
# View application logs
docker-compose logs api

# Follow logs in real-time
docker-compose logs -f api
```

### Performance Issues

1. **Check metrics**: Monitor Prometheus metrics
2. **Review logs**: Look for error patterns
3. **Database performance**: Check slow query logs
4. **Memory usage**: Monitor memory metrics

## 📚 Additional Resources

- [API Documentation](docs/api/README.md)
- [Architecture Guide](ARCHITECTURE.md)
- [Deployment Guide](docs/deployment/README.md)
- [Contributing Guidelines](CONTRIBUTING.md)
- [Security Policy](SECURITY.md)

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🤝 Support

For support and questions:

- **Issues**: [GitHub Issues](https://github.com/imperial-fleet/api/issues)
- **Discussions**: [GitHub Discussions](https://github.com/imperial-fleet/api/discussions)
- **Email**: shiguemori@hotmail.com
- **Site**: https://shiguemori.github.io/

## 🙏 Acknowledgments

- Built with [Go](https://golang.org/)
- Web framework: [Gin](https://gin-gonic.com/)
- Database: [PostgreSQL](https://postgresql.org/) with [GORM](https://gorm.io/)
- Caching: [Redis](https://redis.io/)
- Monitoring: [Prometheus](https://prometheus.io/) & [Grafana](https://grafana.com/)
- Tracing: [Jaeger](https://jaegertracing.io/)
- Containerization: [Docker](https://docker.com/)

---

**Built with ❤️ by the Imperial Fleet Engineering Team**

