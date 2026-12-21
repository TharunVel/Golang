package main

import (
	"encoding/json"
	"log"
	"net/http"
)

// Server wraps the in-memory Store and exposes HTTP handlers.
type Server struct {
	store *Store
}

// NewServer creates a Server backed by the given Store.
func NewServer(store *Store) *Server {
	return &Server{store: store}
}

// writeJSON serializes v as JSON and writes it with the given HTTP status code.
func writeJSON(w http.ResponseWriter, statusCode int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("failed to encode JSON response: %v", err)
	}
}

// HandleTransaction processes POST /api/transaction.
// Security: Never logs the request body or PIN.
func (s *Server) HandleTransaction(w http.ResponseWriter, r *http.Request) {
	var req TransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, TransactionResponse{
			Status:   TxStatusFailed,
			RespCode: "12",
			Message:  "Invalid JSON request body",
		})
		return
	}

	statusCode, resp := s.store.ProcessTransaction(req)
	// Log only non-sensitive metadata (never log req.Pin).
	log.Printf("transaction processed: card=%s type=%s amount=%d status=%s respCode=%s",
		req.CardNumber, req.Type, req.Amount, resp.Status, resp.RespCode)
	writeJSON(w, statusCode, resp)
}

// HandleGetBalance processes GET /api/card/balance/{cardNumber}.
func (s *Server) HandleGetBalance(w http.ResponseWriter, r *http.Request) {
	cardNumber := r.PathValue("cardNumber")
	bal, found := s.store.GetBalance(cardNumber)
	if !found {
		writeJSON(w, http.StatusNotFound, TransactionResponse{
			Status:   TxStatusFailed,
			RespCode: "05",
			Message:  "Invalid card",
		})
		return
	}
	writeJSON(w, http.StatusOK, bal)
}

// HandleGetTransactions processes GET /api/card/transactions/{cardNumber}.
func (s *Server) HandleGetTransactions(w http.ResponseWriter, r *http.Request) {
	cardNumber := r.PathValue("cardNumber")
	history, found := s.store.GetTransactions(cardNumber)
	if !found {
		writeJSON(w, http.StatusNotFound, TransactionResponse{
			Status:   TxStatusFailed,
			RespCode: "05",
			Message:  "Invalid card",
		})
		return
	}
	writeJSON(w, http.StatusOK, history)
}
