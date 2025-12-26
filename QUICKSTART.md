# Quick Start Guide

## Running the Application

```bash
# Option 1: Run directly with go run
go run main.go

# Option 2: Run the compiled binary
./money-management
```

## Navigation

- **Tab**: Move between form fields
- **Enter**: Submit form or activate button
- **Space**: Toggle checkboxes
- **Ctrl+C**: Exit the application

## Adding a Transaction

1. Fill in the date (YYYY-MM-DD format)
2. Enter the price (numbers only)
3. Add a description
4. Select either Income or Outcome
5. Press Submit or use Enter

## SOLID Principles Applied

1. **Single Responsibility**: Each component has one clear job
   - Models: Data structures and storage
   - Handlers: Business logic
   - Panels: UI components
   - Utils: Helper functions

2. **Open/Closed**: Extensible through interfaces (TransactionRepository)

3. **Liskov Substitution**: Any repository implementation works

4. **Interface Segregation**: Minimal, focused interfaces

5. **Dependency Inversion**: Components depend on abstractions (interfaces)

## Project Structure

```
handlers/    - Business logic (transaction operations)
models/      - Data models and repository interface
panels/      - UI components (banner, form, list)
utils/       - Layout manager and validators
main.go      - Application entry point
```
