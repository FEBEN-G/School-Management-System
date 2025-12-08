# Testing

## Test Structure

Tests will be organized by module and type:

- **Unit Tests**: Test individual functions and methods
- **Integration Tests**: Test module interactions and database operations
- **E2E Tests**: Test complete user flows

## Running Tests

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run tests for specific module
go test ./internal/auth/...

# Run tests with verbose output
go test -v ./...
```

## Test Coverage Goals

- Unit tests: 80%+ coverage
- Integration tests: Critical flows covered
- E2E tests: Major user journeys covered

## Test Phases

- **Phase 2**: Unit tests for auth routes, role permission validation, 2FA tests
- **Phase 3**: Unit and integration tests for core modules, offline → online sync tests
- **Phase 4**: Grade calculation and PDF generation tests, performance tests
- **Phase 5**: API tests for payment gateways, accountant role validation, reconciliation tests
- **Phase 6**: Sync engine tests, load tests, backup & restore tests, security audit



