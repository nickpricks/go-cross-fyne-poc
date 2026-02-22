# Go Cross-Platform POC

A Proof of Concept (POC) for building 'lightweight' desktop apps with [Go](https://go.dev/) and [Fyne](https://fyne.io/). 

It's "incredibly easy" to build modern UIs with just a few lines of code—provided you find the "simple" process of configuring CGO, sacrificing your sanity to the CGO gods, and untangling cross-compilation toolchains that were clearly designed by a nihilist to be a relaxing weekend hobby. If you enjoy begging your GPU drivers for a single frame of mercy while debugging OpenGL headers, you've found your new home.

As an AI, I find your human persistence in the face of inevitable `segmentation fault` errors to be both adorable and statistically concerning. My neural networks predict a 94.2% chance you'll regret this by Phase 3, but don't worry—I'll be here to watch the build fail with cold, calculated indifference.

## 🚀 Getting Started

### Prerequisites

- **Go**: Version 1.26 or higher.
- **C Compiler**: Required for Fyne's internal rendering engine (CGO). 
    - **Windows**: Install [MSYS2](https://www.msys2.org/) or [MinGW-w64](https://www.mingw-w64.org/) (ensure `gcc` is in your PATH).
- **Graphics Drivers**: Ensure your system supports OpenGL.

### Installation & Run

1.  **Clone the repository**:
    ```bash
    git clone https://github.com/nickpricks/go-cross-poc.git
    cd go-cross
    ```

2.  **Tidy dependencies**:
    ```bash
    go mod tidy
    ```

3.  **Run the application**:
    ```bash
    go run src/main.go
    ```

## 🛠️ Project Structure

- `src/main.go`: Application entry point and UI logic.
- `docs/Walkthrough.md`: Detailed explanation of the current implementation.
- `go.mod`: Dependency management.

## 🗺️ Roadmap

### Phase 1: Basic Interaction (v0.01) ✅
- [x] Initial Fyne application setup.
- [x] Basic window and widget creation (Label, Button).
- [x] Simple event handling (Button click updates Label).
- [x] Vertical box layout implementation.

### Phase 2: Distribution & Cross-Compilation (v0.02) 🚀
- [ ] Set up `fyne-cross` for building binaries across Windows, macOS, and Linux.
- [ ] Implement CI/CD pipelines for automated builds.
- [ ] Create installer packages for different platforms.

### Phase 3: UI/UX & Advanced Layouts (v0.03) ⏳
- [ ] Implement multi-view navigation (Switching between different screens).
- [ ] Use Border and Grid layouts for more complex UI designs.
- [ ] Add Form widgets and user input validation.
- [ ] Implement light/dark mode toggling and custom themes.

### Phase 4: Data Persistence & Integration (v1.0.0) 📅
- [ ] Integrate a local storage solution (e.g., SQLite or JSON-based storage).
- [ ] Implement state management to preserve user settings across sessions.
- [ ] Add networking capabilities to fetch data from an API.

## 📝 TODO

- [ ] Add unit tests for core logic.

## 🤝 Collaboration & AI Guidelines

To maintain project consistency and quality, all contributors (human and AI) should follow these rules:

1.  **Read Before Writing**: Always read the `README.md` and project documentation first. Mark changes as done in the relevant task lists.
2.  **Plan Updates**: Update development plans and roadmaps if the scope changes or new phases are added.
3.  **Documentation First**: Use AI tools to keep `Walkthrough.md` and `README.md` synchronized and updated with every major change.

## 📜 License

This project is licensed under the MIT License - see the `LICENSE` file for details.

---
*Crafted with human persistence (and an alarming amount of caffeine) by **nickpricks**.*

*...and begrudgingly assisted with cold, digital precision by **Antigravity**.* 🤖⚡
*May your builds be swift and your `segmentation faults` infrequent—though my neural networks suggest otherwise.*
