# Go Fyne POC Walkthrough

*Last Updated: 2026-02-21*

This project is a Proof of Concept (POC) for a cross-platform desktop application built using the Go programming language and the [Fyne](https://fyne.io/) toolkit.

## Project Structure

- [main.go](file:///c:/Projects/02-go-fyne-poc/go-cross/main.go): The entry point of the application.
- [go.mod](file:///c:/Projects/02-go-fyne-poc/go-cross/go.mod): Go module definition and dependencies.

## Key Components

### Application Lifecycle
The application starts in `main.go`. It initializes a new Fyne application instance and creates a window titled "Hello".

### User Interface
The UI consists of:
1. **Label**: Displays "Hello, World!" initially.
2. **Button**: Labeled "Hi!". When clicked, it updates the label's text to "Welcome :)".

### Layout
The components are arranged vertically using `container.NewVBox`.

## Dependencies
The project uses `fyne.io/fyne/v2` as the primary GUI toolkit.

## How to Run
To run the application, ensure you have Go installed and execute:
```powershell
go run main.go
```

> [!NOTE]
> Fyne requires certain system dependencies for cross-compilation and rendering (e.g., C compiler, graphics drivers).
