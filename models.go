package main

import "time"

// CardStatus represents whether a card can be used for transactions.
type CardStatus string

const (
	CardStatusActive  CardStatus = "ACTIVE"
	CardStatusBlocked CardStatus = "BLOCKED"
)

// TransactionType represents the allowed operations on a card.
type TransactionType string

const (
	TxTypeWithdraw TransactionType = "withdraw"
	TxTypeTopup    TransactionType = "topup"
)

// TransactionStatus represents the outcome of a transaction attempt.
type TransactionStatus string

const (
	TxStatusSuccess TransactionStatus = "SUCCESS"
	TxStatusFailed  TransactionStatus = "FAILED"
)

// Card holds the state of a payment card in memory.
// Note: Balance uses int64 (whole currency units) to avoid floating-point rounding errors.
type Card struct {
	CardNumber string     `json:"cardNumber"`
	CardHolder string     `json:"cardHolder"`
	PinHash    string     `json:"-"` // Never serialize the PIN hash in API responses.
	Balance    int64      `json:"balance"`
	Status     CardStatus `json:"status"`
}

// Transaction represents a single logged transaction attempt (both SUCCESS and FAILED).
type Transaction struct {
	TransactionID string            `json:"transactionId"`
	CardNumber    string            `json:"cardNumber"`
	Type          TransactionType   `json:"type"`
	Amount        int64             `json:"amount"`
	Status        TransactionStatus `json:"status"`
	Timestamp     time.Time         `json:"timestamp"`
}

// TransactionRequest is the JSON payload for POST /api/transaction.
type TransactionRequest struct {
	CardNumber string          `json:"cardNumber"`
	Pin        string          `json:"pin"`
	Type       TransactionType `json:"type"`
	Amount     int64           `json:"amount"`
}

// TransactionResponse is the JSON response for POST /api/transaction.
type TransactionResponse struct {
	Status   TransactionStatus `json:"status"`
	RespCode string            `json:"respCode"`
	Balance  *int64            `json:"balance,omitempty"`
	Message  string            `json:"message,omitempty"`
}

// BalanceResponse is the JSON response for GET /api/card/balance/{cardNumber}.
type BalanceResponse struct {
	CardNumber string     `json:"cardNumber"`
	CardHolder string     `json:"cardHolder"`
	Balance    int64      `json:"balance"`
	Status     CardStatus `json:"status"`
}
