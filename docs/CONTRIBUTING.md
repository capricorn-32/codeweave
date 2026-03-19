# Contributing to CodeWeave

## Development Workflow

1. **Fork and Clone**
   ```bash
   git clone https://github.com/yourusername/codeweave.git
   cd codeweave1
   ```

2. **Setup Development Environment**
   ```bash
   ./setup.sh
   # OR manually setup backend and frontend
   ```

3. **Create Feature Branch**
   ```bash
   git checkout -b feature/your-feature
   ```

4. **Make Changes**
   - Follow code style guidelines
   - Write tests for new features
   - Update documentation

5. **Test**
   ```bash
   # Backend tests
   cd backend && go test ./...
   
   # Frontend tests
   cd frontend && npm test
   ```

6. **Commit with Clear Messages**
   ```bash
   git commit -m "feat: add feature description"
   ```

7. **Push and Create Pull Request**
   ```bash
   git push origin feature/your-feature
   ```

## Code Style

### Go Backend
- Follow standard Go conventions
- Use `gofmt` for formatting
- Place interfaces before implementations
- Write meaningful variable/function names

### React Frontend
- Use TypeScript for type safety
- Use functional components with hooks
- One component per file
- Use meaningful prop names

## Testing

### Backend
```bash
cd backend
go test ./...
go test -v -cover ./...
```

### Frontend
```bash
cd frontend
npm test
npm test -- --coverage
```

## Documentation

- Update README.md for major changes
- Add JSDoc/godoc comments for public functions
- Update API.md for endpoint changes
- Add architecture diagrams if needed

## Reporting Issues

- Use GitHub Issues
- Include reproduction steps
- Attach screenshots/logs for UI issues
- Specify OS, Go version, Node version

## Feature Requests

- Open GitHub Discussion
- Describe use case and expected behavior
- Link to related issues/discussions

## Code Review Process

- At least 2 approvals required
- CI/CD must pass
- No conflicts with main branch
- Documentation must be complete
