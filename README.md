# Go Load Tester 

![Go Version](https://img.shields.io/badge/go-%3E%3D1.20-00ADD8?style=flat-square&logo=go)
![License](https://img.shields.io/badge/license-MIT-green?style=flat-square)

**Go Load Tester** is a lightweight, high-performance HTTP load testing tool written in Go. It is designed to simulate concurrent traffic against a target server and generate visual latency reports, helping developers identify performance bottlenecks with precision.

## Features

- **Concurrent Load Generation**: Simulates multiple users using Go routines for high efficiency.
- **Visual Reporting**: Generates an interactive HTML graph showing request latency over time.
- **Mock Server Included**: Comes with a built-in server to test the tool safely locally.
- **Customizable**: Easily configure the number of requests, concurrency level, and target URL.

## Installation

Ensure you have [Go installed](https://go.dev/dl/) on your machine.

1. **Clone the repository:**
   ```bash
   git clone [https://github.com/Yashaswi0413/go-load-tester.git](https://github.com/Yashaswi0413/go-load-tester.git)
   cd go-load-tester
   go mod tidy

2. **Usage**: If you don't have a live target, use the included mock server which simulates random latency and errors.
    ```bash 
    go run server/main.go
    # Server will start on http://localhost:8080

3. **Run the Load Tester**: Open a new terminal and run the tester against your target URL.
    ```bash 
    go run tester/main.go -url=http://localhost:8080 -n=200 -c=20

| Flag | Description                         | Default                  |
|------|-------------------------------------|--------------------------|
| -url | The target HTTP URL to test         | http://localhost:8080    |
| -n   | Total number of requests to send    | 100                      |
| -c   | Number of concurrent workers        | 10                       |


4.**View the Report**: After the test completes, an HTML file (e.g., report.html) will be generated in the root directory. Open it in your browser to view the latency graph.

## Screenshots
![alt text](image.png)