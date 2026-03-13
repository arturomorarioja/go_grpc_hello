# Greeter gRPC Sample App
Example of a gRPC server and client using Go. The server sends a "Hello, EK" message to the client.

### Usage

1. Create a `bin` directory
2. Generate executable files by running (sample commands for Windows)
    - `go build -o bin/hello-server.exe ./cmd/server`
    - `go build -o bin/hello-client.exe ./cmd/client`
3. Open 2 terminals
    - In one of them, run the server: `./bin/hello-server`
    - In another one, run the client: `./bin/hello-client`
    - The text "Hello, EK" will be received from the server and displayed in the standard output
4. Stop the server with `Ctrl+C`

## Tools
Go

## Author
- Nitin Gurbani, from the book *Mastering RESTful API Development with Go* (Orange Education Pvt Ltd, AVA, 2025)
- Altered by Arturo Mora-Rioja with help from ChatGPT5
- Refactored by ChatGPT 5.2, prompted by Arturo Mora-Rioja