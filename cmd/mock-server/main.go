package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

type MockResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Time    string `json:"timestamp"`
}

func main() {
	http.HandleFunc("/api/v1", handleAPI)

	fmt.Println("Servidor Mock API iniciando na porta :8080")
	fmt.Println("Endpoint: http://localhost:8080/api/v1")
	fmt.Println("Aceita: Requisições PATCH com payload JSON")

	log.Fatal(http.ListenAndServe(":8080", nil))
}

// aqui é a um mock de api que vai receber a requisição e processar o payload
func handleAPI(w http.ResponseWriter, r *http.Request) {
	// Registra a requisição
	fmt.Printf("Recebida requisição %s de %s\n", r.Method, r.RemoteAddr)
	fmt.Printf("Cabeçalhos: %v\n", r.Header)

	var payload map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	payloadBytes, _ := json.MarshalIndent(payload, "", "  ")
	fmt.Printf("Payload recebido:\n%s\n", string(payloadBytes))

	// Simula tempo de processamento
	time.Sleep(100 * time.Millisecond)

	// Retorna resposta de sucesso
	response := MockResponse{
		Status:  "sucesso",
		Message: "Pedido processado com sucesso",
		Time:    time.Now().Format(time.RFC3339),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	responseBytes, _ := json.MarshalIndent(response, "", "  ")
	fmt.Printf("Resposta enviada:\n%s\n", string(responseBytes))

	json.NewEncoder(w).Encode(response)
}
