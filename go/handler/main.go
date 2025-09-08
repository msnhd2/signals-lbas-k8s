package main

import (
 "context"
 "fmt"
 "net/http"
 "os"
 "os/signal"
 "syscall"
 "time"
)

func main() {
 // Define a função handler para o caminho raiz
 http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
  // Simula um delay de 5 segundos
  fmt.Println("Received request for / path. Simulating delay...")
  time.Sleep(5 * time.Second)
  fmt.Fprintln(w, "Hello World!")
 })

 // Cria o HTTP server
 server := &http.Server{Addr: ":8080"}

 // Canal para escutar sinais do OS
 signalChan := make(chan os.Signal, 1)
 signal.Notify(signalChan, syscall.SIGINT, syscall.SIGTERM)

 // Inicia o servidor
 go func() {
  fmt.Println("Starting server on port 8080...")
  if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
   fmt.Printf("Error starting server: %s\n", err)
  }
 }()

 // Espera por SIGTERM
 <-signalChan
 fmt.Println("\nSIGTERM received. Waiting 5 seconds to drain requests...")

 // Espera 5 segundos para permitir que as requisições em andamento sejam concluídas
 time.Sleep(5 * time.Second)

 // Desliga o servidor graciosamente
 ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
 defer cancel()
 if err := server.Shutdown(ctx); err != nil {
  fmt.Printf("Error during shutdown: %s\n", err)
 }

 fmt.Println("Server stopped gracefully.")
}