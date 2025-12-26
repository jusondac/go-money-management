# Money Management Terminal Application

A terminal-based money management application built with Go and tview, implementing SOLID principles.

Created by jusondac

## Project Structure

```
ff/
├── handlers/          # Business logic handlers
│   └── transaction_handler.go
├── models/           # Data models and repositories
│   ├── transaction.go
│   └── repository.go
├── panels/           # UI panels
│   ├── banner.go     # Y - Banner panel
│   ├── form.go       # Z - Form input panel
│   └── list.go       # X - Transaction list panel
├── utils/            # Utility functions
│   ├── layout.go
│   └── validator.go
├── main.go           # Application entry point
├── go.mod            # Go module definition
└── README.md         # This file
```

## Layout

The application follows this layout pattern:
```
YYXX
YYXX
ZZXX
ZZXX

Where:
Y = Banner panel (Money Management title)
Z = Form input panel (date, price, description, checkboxes)
X = Transaction list panel (displays all transactions)
```

## SOLID Principles Implementation

### Single Responsibility Principle (SRP)
- Each struct has one clear responsibility:
  - `BannerPanel`: Display banner
  - `FormPanel`: Handle form input
  - `ListPanel`: Display transaction list
  - `TransactionHandler`: Manage transaction business logic
  - `InMemoryRepository`: Handle data storage

### Open/Closed Principle (OCP)
- System is open for extension through interfaces
- Repository can be extended with new implementations without modifying existing code

### Liskov Substitution Principle (LSP)
- Any implementation of `TransactionRepository` can replace another
- Panels can be swapped without breaking the application

### Interface Segregation Principle (ISP)
- `TransactionRepository` interface contains only necessary methods
- No client is forced to depend on methods it doesn't use

### Dependency Inversion Principle (DIP)
- `TransactionHandler` depends on `TransactionRepository` interface, not concrete implementation
- High-level modules don't depend on low-level modules

## Features

- Add income and outcome transactions
- View all transactions in a table
- Form inputs: date, price, description
- Transaction type selection (income/outcome checkboxes)
- Real-time list updates

## Running the Application

```bash
# Run the application
go run main.go

# Build the application
go build -o money-management

# Run the built binary
./money-management
```

## Usage

1. The application starts with the form panel in focus
2. Fill in the transaction details:
   - Date (format: YYYY-MM-DD)
   - Price (numeric value)
   - Description (text)
   - Select Income or Outcome (only one can be selected)
3. Press "Submit" to add the transaction
4. Press "Clear" to reset the form
5. View all transactions in the right panel (X)
6. Press Ctrl+C to exit

## Dependencies

- [tview](https://github.com/rivo/tview) - Terminal UI library
- [tcell](https://github.com/gdamore/tcell) - Terminal handling library

## License

MIT
