package main

import (
    "fmt"
    "net/http"
    "time"
)

func main() {
    // Define a função do manipulador para o caminho raiz
    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        // Simula um delay de 5 segundos
        fmt.Println("Received request for / path. Simulating delay...")
        time.Sleep(5 * time.Second)

        fmt.Fprintln(w, "Hello World!")
        fmt.Println("Response sent after delay.")
    })

    // Especifica a porta para ouvir
    port := "8080"
    fmt.Printf("Starting server on port %s...\n", port)

    // Inicia o HTTP server
    if err := http.ListenAndServe(":"+port, nil); err != nil {
        fmt.Printf("Error starting server: %s\n", err)
    }
}