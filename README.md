# KRA Mock Server

A mock server that simulates the Kenya Revenue Authority (KRA) GavaConnect API for development and testing purposes.

## Features

- ✅ **All KRA API Endpoints** - Complete implementation of 16+ GavaConnect endpoints
- ⚡ **Fast & Lightweight** - Built with Go and Gin framework
- 🎛️ **Configurable** - Adjust delays, error rates, and logging
- 🐳 **Docker Ready** - Easy deployment with Docker and docker-compose
- 🔧 **Testing Friendly** - Simulate network delays, errors, and edge cases
- 📝 **Realistic Responses** - Generate consistent, realistic mock data

## Quick Start

### Using Docker (Recommended)

```bash
# Start the server
docker-compose up

# Or build and run manually
docker build -t kra-mock-server .
docker run -p 8080:8080 kra-mock-server
```

### Using Go

```bash
# Install dependencies
go mod download

# Run the server
go run .

# Or build and run
go build -o kra-mock-server
./kra-mock-server
```

The server will start on `http://localhost:8080`

## Configuration

Configure the server using command-line flags:

```bash
./kra-mock-server \
  --port 8080 \
  --delay-min 100 \
  --delay-max 500 \
  --error-rate 0.05 \
  --log true
```

### Available Flags

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--port` | int | 8080 | Server port |
| `--delay-min` | int | 0 | Minimum response delay (milliseconds) |
| `--delay-max` | int | 0 | Maximum response delay (milliseconds) |
| `--error-rate` | float | 0.0 | Random error rate (0.0 to 1.0) |
| `--log` | bool | true | Enable request logging |

### Examples

**Standard development server:**
```bash
./kra-mock-server --port 8080
```

**Simulate slow network (100-500ms delay):**
```bash
./kra-mock-server --delay-min 100 --delay-max 500
```

**Test error handling (10% error rate):**
```bash
./kra-mock-server --error-rate 0.1
```

**Silent mode (no logging):**
```bash
./kra-mock-server --log false
```

## API Endpoints

### Health Check

```bash
GET /health
GET /
```

**Response:**
```json
{
  "status": "healthy",
  "service": "KRA Mock Server",
  "version": "1.0.0",
  "time": "2024-01-15T10:30:00Z"
}
```

### PIN Verification

**Single PIN:**
```bash
POST /api/v1/verify-pin
Content-Type: application/json

{
  "pin": "P051234567A"
}
```

**Response:**
```json
{
  "pin": "P051234567A",
  "isValid": true,
  "taxpayerName": "Acme Corporation Ltd",
  "taxpayerType": "Company",
  "status": "Active",
  "verifiedAt": "2024-01-15T10:30:00Z"
}
```

**Batch PINs:**
```bash
POST /api/v1/verify-pins
Content-Type: application/json

{
  "pins": ["P051234567A", "P051234567B", "P051234567C"]
}
```

**Response:**
```json
{
  "results": [
    {
      "pin": "P051234567A",
      "isValid": true,
      "taxpayerName": "Acme Corporation Ltd",
      "taxpayerType": "Company",
      "status": "Active",
      "verifiedAt": "2024-01-15T10:30:00Z"
    }
  ],
  "total": 3
}
```

### TCC Verification

**Single TCC:**
```bash
POST /api/v1/check-tcc
Content-Type: application/json

{
  "tccNumber": "TCC123456"
}
```

**Response:**
```json
{
  "tccNumber": "TCC123456",
  "isValid": true,
  "pin": "P051234567A",
  "taxpayerName": "Acme Corporation Ltd",
  "issueDate": "2023-07-15",
  "expiryDate": "2024-07-15",
  "status": "Valid",
  "verifiedAt": "2024-01-15T10:30:00Z"
}
```

**Batch TCCs:**
```bash
POST /api/v1/check-tccs
Content-Type: application/json

{
  "tccs": ["TCC123456", "TCC789012"]
}
```

### E-slip Validation

```bash
POST /api/v1/validate-eslip
Content-Type: application/json

{
  "eslip": "ESLIP123456789"
}
```

**Response:**
```json
{
  "eslip": "ESLIP123456789",
  "isValid": true,
  "amount": 125000.50,
  "payerPin": "P051234567A",
  "paymentDate": "2024-01-10",
  "taxType": "VAT",
  "status": "Verified",
  "verifiedAt": "2024-01-15T10:30:00Z"
}
```

### NIL Return Filing

```bash
POST /api/v1/file-nil-return
Content-Type: application/json

{
  "pin": "P051234567A",
  "obligationId": "OBL001",
  "period": "202401"
}
```

**Response:**
```json
{
  "referenceNumber": "NIL-1705318200",
  "status": "Accepted",
  "message": "NIL return has been successfully filed and accepted",
  "pin": "P051234567A",
  "obligationId": "OBL001",
  "period": "202401",
  "filedAt": "2024-01-15T10:30:00Z"
}
```

### Taxpayer Details

```bash
GET /api/v1/taxpayer/P051234567A
```

**Response:**
```json
{
  "pin": "P051234567A",
  "businessName": "Acme Corporation Ltd",
  "taxpayerType": "Company",
  "status": "Active",
  "email": "taxpayer51234@example.com",
  "phoneNumber": "+254712345678",
  "address": "Nairobi, Kenya",
  "obligations": [
    {
      "obligationId": "OBL001",
      "obligationType": "VAT",
      "description": "Value Added Tax",
      "status": "Active",
      "dueDate": "2024-02-20"
    }
  ],
  "retrievedAt": "2024-01-15T10:30:00Z"
}
```

### Tax Obligations

```bash
GET /api/v1/taxpayer/P051234567A/obligations
```

**Response:**
```json
{
  "pin": "P051234567A",
  "obligations": [
    {
      "obligationId": "OBL001",
      "obligationType": "VAT",
      "description": "Value Added Tax",
      "status": "Active",
      "dueDate": "2024-02-20"
    },
    {
      "obligationId": "OBL002",
      "obligationType": "PAYE",
      "description": "Pay As You Earn",
      "status": "Active",
      "dueDate": "2024-02-09"
    }
  ],
  "total": 2
}
```

### Admin Endpoints

**Get Configuration:**
```bash
GET /admin/config
```

**Response:**
```json
{
  "port": 8080,
  "delayMin": 100,
  "delayMax": 500,
  "errorRate": 0.05,
  "enableLogging": true
}
```

## Error Simulation

When `--error-rate` is set above 0, the server will randomly return errors:

### Internal Server Error (500)
```json
{
  "error": "Internal server error",
  "code": "INTERNAL_ERROR"
}
```

### Service Unavailable (503)
```json
{
  "error": "Service temporarily unavailable",
  "code": "SERVICE_UNAVAILABLE"
}
```

### Rate Limit Exceeded (429)
```json
{
  "error": "Rate limit exceeded",
  "code": "RATE_LIMIT_EXCEEDED",
  "retryAfter": 60
}
```

### Invalid Request (400)
```json
{
  "error": "Invalid PIN format",
  "code": "INVALID_PIN_FORMAT"
}
```

## Using with SDKs

### Python SDK

```python
from kra_connect import KRAClient

# Point to mock server
client = KRAClient(
    api_key="test-key",
    base_url="http://localhost:8080/api/v1"
)

result = client.verify_pin("P051234567A")
print(result.taxpayer_name)
```

### Node.js SDK

```javascript
const { KRAClient } = require('@kra-connect/node');

const client = new KRAClient({
  apiKey: 'test-key',
  baseUrl: 'http://localhost:8080/api/v1'
});

const result = await client.verifyPin('P051234567A');
console.log(result.taxpayerName);
```

### PHP SDK

```php
use KraConnect\KRAClient;

$client = new KRAClient([
    'api_key' => 'test-key',
    'base_url' => 'http://localhost:8080/api/v1'
]);

$result = $client->verifyPin('P051234567A');
echo $result->taxpayerName;
```

### Go SDK

```go
import "github.com/kra-connect/go-sdk"

client := kra.NewClient(&kra.Config{
    APIKey:  "test-key",
    BaseURL: "http://localhost:8080/api/v1",
})

result, err := client.VerifyPIN(ctx, "P051234567A")
if err != nil {
    log.Fatal(err)
}
fmt.Println(result.TaxpayerName)
```

### Flutter SDK

```dart
import 'package:kra_connect/kra_connect.dart';

final client = KRAClient(
  apiKey: 'test-key',
  baseUrl: 'http://localhost:8080/api/v1',
);

final result = await client.verifyPin('P051234567A');
print(result.taxpayerName);
```

## CI/CD Integration

### GitHub Actions

```yaml
name: Test

on: [push, pull_request]

jobs:
  test:
    runs-on: ubuntu-latest

    services:
      kra-mock:
        image: kra-mock-server:latest
        ports:
          - 8080:8080
        options: >-
          --health-cmd "wget --no-verbose --tries=1 --spider http://localhost:8080/health"
          --health-interval 10s
          --health-timeout 5s
          --health-retries 5

    steps:
      - uses: actions/checkout@v3

      - name: Run tests
        env:
          KRA_API_URL: http://localhost:8080/api/v1
          KRA_API_KEY: test-key
        run: |
          npm test
```

### Docker Compose for Testing

```yaml
version: '3.8'

services:
  kra-mock:
    build: ./packages/kra-mock-server
    ports:
      - "8080:8080"

  test-runner:
    build: ./tests
    depends_on:
      - kra-mock
    environment:
      KRA_API_URL: http://kra-mock:8080/api/v1
      KRA_API_KEY: test-key
    command: npm test
```

## Testing Scenarios

### 1. Normal Operation
```bash
./kra-mock-server --port 8080
```

### 2. Slow Network
```bash
./kra-mock-server --delay-min 1000 --delay-max 3000
```

### 3. Unreliable Network (20% errors)
```bash
./kra-mock-server --error-rate 0.2
```

### 4. Realistic Production Simulation
```bash
./kra-mock-server --delay-min 100 --delay-max 300 --error-rate 0.01
```

## Development

### Project Structure

```
kra-mock-server/
├── main.go           # Entry point and server setup
├── handlers.go       # API endpoint handlers
├── go.mod            # Go module definition
├── go.sum            # Go module checksums
├── Dockerfile        # Docker build configuration
├── docker-compose.yml # Docker Compose configuration
├── .gitignore        # Git ignore rules
└── README.md         # This file
```

### Adding New Endpoints

1. Define request/response types in `handlers.go`
2. Create handler function
3. Register route in `main.go`
4. Update README with examples

### Running Tests

```bash
go test -v ./...
```

### Building

```bash
# Local binary
go build -o kra-mock-server

# Cross-compile for Linux
GOOS=linux GOARCH=amd64 go build -o kra-mock-server-linux

# Cross-compile for Windows
GOOS=windows GOARCH=amd64 go build -o kra-mock-server.exe

# Docker image
docker build -t kra-mock-server:latest .
```

## Troubleshooting

### Port Already in Use

```bash
# Use a different port
./kra-mock-server --port 8081

# Or find and kill the process using port 8080
# On Linux/Mac:
lsof -i :8080
kill -9 <PID>

# On Windows:
netstat -ano | findstr :8080
taskkill /PID <PID> /F
```

### Cannot Connect from Docker Container

Use host networking or use the service name defined in docker-compose.yml:

```bash
# From another container in the same docker-compose network
http://kra-mock-server:8080/api/v1/verify-pin

# Or use host.docker.internal on Mac/Windows
http://host.docker.internal:8080/api/v1/verify-pin
```

## License

MIT License - see LICENSE file for details

## Contributing

Contributions are welcome! Please:

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## Support

- GitHub Issues: https://github.com/kra-connect/kra-mock-server/issues
- Documentation: https://docs.kra-connect.dev
- Email: support@kra-connect.dev

## Related Projects

- [KRA Python SDK](../kra-connect-python-sdk)
- [KRA Node.js SDK](../kra-connect-node-sdk)
- [KRA PHP SDK](../kra-connect-php-sdk)
- [KRA Go SDK](../kra-connect-go-sdk)
- [KRA Flutter SDK](../kra-connect-flutter-sdk)
- [KRA CLI](../kra-cli)
