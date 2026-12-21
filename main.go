package main

import (
	"log"
	"net/http"
)

func main() {
	store := NewStore()

	// Seed the example card from the assessment specification.
	store.SeedCard(&Card{
		CardNumber: "4123456789012345",
		CardHolder: "John Doe",
		PinHash:    HashPIN("1234"),
		Balance:    1000,
		Status:     CardStatusActive,
	})

	// Seed a second blocked card so blocked-card validation can be tested easily.
	store.SeedCard(&Card{
		CardNumber: "4123456789019999",
		CardHolder: "Jane Smith",
		PinHash:    HashPIN("5678"),
		Balance:    500,
		Status:     CardStatusBlocked,
	})

	srv := NewServer(store)

	// Go 1.22+ ServeMux supports HTTP method + path parameter routing out of the box.
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/transaction", srv.HandleTransaction)
	mux.HandleFunc("GET /api/card/balance/{cardNumber}", srv.HandleGetBalance)
	mux.HandleFunc("GET /api/card/transactions/{cardNumber}", srv.HandleGetTransactions)

	addr := ":8080"
	log.Printf("Transaction Processing Engine listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
