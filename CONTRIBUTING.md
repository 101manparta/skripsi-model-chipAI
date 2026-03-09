# Contributing to Nephro-Detect

Thank you for your interest in contributing to Nephro-Detect, a medical IoT system for early detection of kidney stones.

## ⚠️ Important Notice

This software is intended for **research and educational purposes**. Any clinical use requires:
- Proper regulatory approval (FDA, CE marking, etc.)
- Clinical validation studies
- Compliance with local healthcare regulations

## 📋 Table of Contents

1. [Code of Conduct](#code-of-conduct)
2. [Getting Started](#getting-started)
3. [Development Workflow](#development-workflow)
4. [Coding Standards](#coding-standards)
5. [Testing Requirements](#testing-requirements)
6. [Pull Request Process](#pull-request-process)
7. [Security Considerations](#security-considerations)

## Code of Conduct

### Our Pledge

We pledge to make participation in our project a harassment-free experience for everyone.

### Expected Behavior

- Be respectful and inclusive
- Accept constructive criticism
- Focus on what is best for the community
- Show empathy towards others

### Unacceptable Behavior

- Harassment or discrimination
- Trolling or insulting comments
- Publishing others' private information
- Other unethical conduct

## Getting Started

### Prerequisites

- Go 1.21 or higher
- PostgreSQL 14+
- Git

### Fork and Clone

```bash
# 1. Fork the repository on GitHub
# 2. Clone your fork
git clone https://github.com/YOUR_USERNAME/skripsi-model-chipAI.git
cd skripsi-model-chipAI

# 3. Add upstream remote
git remote add upstream https://github.com/ORIGINAL_OWNER/skripsi-model-chipAI.git

# 4. Create a branch
git checkout -b feature/your-feature-name
```

### Setup Development Environment

```bash
# Install dependencies
go mod download

# Run database migrations
createdb nephro_detect
psql -d nephro_detect -f migrations/001_init_schema.sql

# Set environment variables
export DATABASE_URL="postgres://..."
export ENCRYPTION_KEY="your-test-key"

# Run tests
go test ./...

# Run the application
go run ./cmd/api
```

## Development Workflow

### Branch Naming Convention

```
feature/add-new-feature
bugfix/fix-issue-description
hotfix/critical-fix
docs/update-documentation
refactor/code-refactoring
test/add-tests
```

### Commit Message Format

We follow the [Conventional Commits](https://www.conventionalcommits.org/) specification:

```
<type>(<scope>): <description>

[optional body]

[optional footer]
```

**Types:**
- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation changes
- `style`: Code style changes (formatting)
- `refactor`: Code refactoring
- `test`: Adding tests
- `chore`: Build/config changes

**Example:**
```
feat(auth): add JWT refresh token rotation

Implemented automatic refresh token rotation for enhanced security.
- Added token blacklist table
- Implemented rotation logic in auth handler
- Added tests for token rotation

Closes #123
```

## Coding Standards

### Go Code Style

We follow the [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments):

```go
// ✅ Good: Clear variable names
func CalculateCalciumConcentration(deltaE float64) float64 {
    // ...
}

// ❌ Bad: Unclear abbreviations
func CalcCalc(dE float64) float64 {
    // ...
}
```

### Code Organization

- Keep functions small and focused (< 50 lines preferred)
- Use meaningful variable names
- Add comments for complex logic (not obvious code)
- Follow Clean Architecture principles

### Error Handling

```go
// ✅ Good: Proper error handling with context
if err := repo.Create(ctx, result); err != nil {
    return fmt.Errorf("failed to save test result: %w", err)
}

// ❌ Bad: Ignoring errors
repo.Create(ctx, result) // Don't do this!
```

## Testing Requirements

### Test Coverage

- Minimum 70% coverage for new code
- Critical modules (security, encryption): Minimum 90%

### Running Tests

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run specific package tests
go test ./pkg/colorconverter/...

# Run with race detector
go test -race ./...
```

### Writing Tests

```go
func TestCalculateConcentration(t *testing.T) {
    tests := []struct {
        name     string
        deltaE   float64
        expected float64
    }{
        {"normal range", 5.0, 6.5},
        {"high concentration", 10.0, 12.5},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := calculator.CalculateFromDeltaE(tt.deltaE)
            if result != tt.expected {
                t.Errorf("expected %f, got %f", tt.expected, result)
            }
        })
    }
}
```

## Pull Request Process

### Before Submitting

1. **Update documentation** if behavior changes
2. **Add tests** for new functionality
3. **Run all tests** and ensure they pass
4. **Check code style** with `gofmt` and `go vet`
5. **Update CHANGELOG.md** if applicable

### PR Checklist

```markdown
## PR Checklist

- [ ] Tests added/updated
- [ ] Documentation updated
- [ ] No linting errors
- [ ] Security review completed (if applicable)
- [ ] Changelog updated

## Testing Done

- [ ] Unit tests pass
- [ ] Integration tests pass
- [ ] Manual testing completed
```

### Review Process

1. **Automated Checks:** CI/CD pipeline must pass
2. **Code Review:** At least 1 approval required
3. **Security Review:** Required for security-sensitive changes
4. **Merge:** Squash and merge preferred

## Security Considerations

### Mandatory Security Review

The following changes require security review:
- Authentication/authorization changes
- Encryption algorithm modifications
- Database schema changes affecting sensitive data
- API endpoint changes
- Input validation changes

### Security Checklist

- [ ] No hardcoded credentials
- [ ] Input validation implemented
- [ ] SQL injection prevention (parameterized queries)
- [ ] XSS prevention (output encoding)
- [ ] CSRF protection for state-changing operations
- [ ] Rate limiting for public endpoints
- [ ] Audit logging for sensitive operations

## Documentation

### README Updates

Update README.md when:
- Adding new features
- Changing installation steps
- Modifying API endpoints
- Adding configuration options

### API Documentation

Document all API endpoints in `docs/API_SPEC.md`:
- Request/response format
- Authentication requirements
- Error codes
- Rate limits

## Questions?

- **General questions:** Open a GitHub Discussion
- **Bug reports:** Use GitHub Issues
- **Security issues:** See SECURITY.md

---

**Last Updated:** March 2026
