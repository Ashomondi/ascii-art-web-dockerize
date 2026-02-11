# ASCII Art Web

## Description

This is a lightweight, modular HTTP web ASCII art text generator written in
Go (Golang), that converts provided text to an ascii art styled banner. It
demonstrates the creation of a web application without relying on external
frameworks (using only the Go Standard Library).

The project adheres to strict coding standards and best practices, focusing
on **separation of concerns**, **secure template handling**, and **robust error
management**. It serves dynamic HTML templates alongside static Assets
(CSS/JS) using a clean, idiomatic project structure.

## Authors

1. **[Haji Ibrahim](https://github.com/hajisml)**
1. **[Margaret Kerubo](https://github.com/margaretkerubo)**
1. **[Faisal Imali](https://github.com/faimali)**
1. **[Ashley Omondi](https://github.com/ashomondi)**

## Usage: How to run

### Prerequisites

- **Go**: Ensure Go is installed (version 1.20+ recommended).

### Steps to Run

1. **Clone or Navigate** to the project root directory.
1. **Initialize the module** (if not already done):

    ```bash
    go mod init ascii-art-web
    ```

1. **Run the server**:
    Use the entry point defined in the `cmd` directory.

    ```bash
    go run cmd/main.go
    ```

1. **Access the Application**:
    Open your web browser and navigate to:

    `http://localhost:8080`

### Stopping the Server

Press `Ctrl + C` in your terminal to gracefully shut down the application.

## Implementation Details: Algorithm

The application logic follows a **Model-View-Controller (MVC)** inspired
architecture, adapted for idiomatic Go. The "algorithm" here refers to
the **Request-Response Life-cycle** and the **Initialization Strategy**.

### 1. Initialization Phase (Startup)

- **Template Caching**: Upon startup (`main.go`), the application initializes
a custom `Application` struct. This triggers a `ParseGlob` function that scans
the `templates/` directory and compiles all HTML files into memory immediately.
This ensures that templates are not re-parsed for every request, significantly
improving performance (O(1) access time during runtime).
- **Server Configuration**: An `http.Server` struct is instantiated with strict
timeouts (`ReadTimeout`, `WriteTimeout`, `IdleTimeout`) to prevent resource
exhaustion attacks (e.g., Slowloris).

### 2. Routing Algorithm

- **Multiplexing**: The `net/http` ServeMux is used to route requests.
  - **Static Assets**: Requests starting with `/static/` are stripped of the
  prefix and served directly from the file system.
  - **Application Routes**: The root path `/` is mapped to the `Home` handler.

### 3. Request Handling Logic

- When a request hits the `Home` handler:
  1. **Path Validation**: The handler strictly checks `if r.URL.Path != "/"`.
  Since Go's default ServeMux acts as a catch-all for the root pattern, this check
  is required to return a `404 Not Found` for undefined routes (e.g., `/random-page`).
  1. **Data Modeling**: A `PageData` struct is instantiated from the
  `internal/models` package. This separates the data layer from the logic layer.
  1. **Template Execution**: The handler retrieves the pre-cached template by name
  (`index.html`) and executes it, injecting the `PageData`.
  1. **Response**: The final HTML is written to the `http.ResponseWriter`.

- When a request hits the `Ascii` handler:
  1. The post data...  

### 4. Frontend

- Formatting:
  - `<pre>` This tag preserves the formatting of the banner.
  - CSS: To style the layout.
  - JS: To colorize the output on demand.
