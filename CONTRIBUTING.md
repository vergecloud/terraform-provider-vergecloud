# Contributing to VergeCloud Terraform Provider

Thank you for your interest in contributing to the VergeCloud Terraform Provider! This document provides guidelines and information for contributors.

## Development Environment Setup

### Prerequisites

- [Go](https://golang.org/doc/install) 1.23 or later
- [Terraform](https://www.terraform.io/downloads.html) 1.0 or later
- [Git](https://git-scm.com/)

### Local Development Setup

1. Clone the repository:
   ```bash
   git clone https://github.com/vergecloud/terraform-provider-vergecloud.git
   cd terraform-provider-vergecloud
   ```

2. Install dependencies:
   ```bash
   go mod download
   ```

3. Build the provider:
   ```bash
   make build
   ```

4. Install locally for testing:
   ```bash
   make install
   ```

## Development Workflow

### Making Changes

1. Create a feature branch:
   ```bash
   git checkout -b feature/your-feature-name
   ```

2. Make your changes following the coding standards below

3. Add tests for your changes

4. Run tests:
   ```bash
   make test
   make testacc
   ```

5. Format and lint your code:
   ```bash
   make fmt
   make lint
   ```

### Coding Standards

- Follow Go best practices and conventions
- Use meaningful variable and function names
- Add comments for complex logic
- Ensure all exported functions have documentation
- Use the established patterns for resource and data source implementation

### Resource Implementation Guidelines

When implementing new resources:

1. **Resource Structure**: Follow the pattern in `internal/provider/domain_resource.go`
2. **Schema Definition**: Use appropriate schema attributes with proper validation
3. **CRUD Operations**: Implement all required operations (Create, Read, Update, Delete)
4. **Error Handling**: Provide meaningful error messages
5. **State Management**: Properly handle Terraform state

### Data Source Implementation Guidelines

When implementing new data sources:

1. **Data Source Structure**: Follow the pattern in `internal/provider/domain_data_source.go`
2. **Read Operation**: Implement the Read method to fetch data from the API
3. **Schema Definition**: Define computed attributes for the data returned

### Testing

#### Unit Tests

- Write unit tests for all new functionality
- Use table-driven tests where appropriate
- Mock external dependencies

#### Acceptance Tests

- Write acceptance tests for all resources and data sources
- Use the `TF_ACC` environment variable to enable acceptance tests
- Test both success and failure scenarios

### API Client Guidelines

When working with the API client:

1. **Error Handling**: Use structured error handling with proper HTTP status codes
2. **Retry Logic**: Implement appropriate retry logic for transient failures
3. **Rate Limiting**: Respect API rate limits
4. **Authentication**: Handle authentication tokens securely

## Pull Request Process

1. Ensure your code follows the coding standards
2. Add or update tests as needed
3. Update documentation if required
4. Ensure all tests pass
5. Create a pull request with a clear description of changes
6. Address any feedback from reviewers

## Documentation

- Update resource and data source documentation in the `docs/` directory
- Add examples for new resources and data sources
- Update the README if needed

## Release Process

Releases are handled by the maintainers. Contributors should:

1. Update CHANGELOG.md with their changes
2. Follow semantic versioning principles
3. Ensure backward compatibility when possible

## Getting Help

- Open an issue for bugs or feature requests
- Join our community discussions
- Contact the maintainers for questions

## Code of Conduct

Please follow our Code of Conduct in all interactions within the project.

## License

By contributing to this project, you agree that your contributions will be licensed under the Mozilla Public License 2.0.
