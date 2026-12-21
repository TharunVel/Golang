package main

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// Store is an in-memory database for cards and transaction history.
// It uses a RWMutex so multiple readers (balance/history queries) can run concurrently,
// while writers (transactions) get exclusive access to prevent race conditions on balances.
type Store struct {
	mu           sync.RWMutex
	cards        map[string]*Card
	transactions []Transaction
}

// NewStore creates an empty in-memory Store.
func NewStore() *Store {
	return &Store{
		cards:        make(map[string]*Card),
		transactions: make([]Transaction, 0),
	}
}

// HashPIN computes the SHA-256 hex digest of a plaintext PIN.
// Plaintext PINs are never stored or logged.
func HashPIN(pin string) string {
	sum := sha256.Sum256([]byte(pin))
	return hex.EncodeToString(sum[:])
}

// SeedCard adds a card to the in-memory store (used at startup or in tests).
func (s *Store) SeedCard(card *Card) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cards[card.CardNumber] = card
}

// generateTransactionID creates a unique, readable transaction ID using crypto/rand.
func generateTransactionID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("TXN-%d", time.Now().UnixNano())
	}
	return fmt.Sprintf("TXN-%s", hex.EncodeToString(b))
}

// logTransaction appends a transaction record to the in-memory history.
// Caller must hold s.mu.Lock().
func (s *Store) logTransaction(req TransactionRequest, status TransactionStatus) {
	s.transactions = append(s.transactions, Transaction{
		TransactionID: generateTransactionID(),
		CardNumber:    req.CardNumber,
		Type:          req.Type,
		Amount:        req.Amount,
		Status:        status,
		Timestamp:     time.Now().UTC(),
	})
}

// ProcessTransaction validates the card, PIN, and transaction rules, updates the balance,
// logs the attempt, and returns the HTTP status code alongside the TransactionResponse.
func (s *Store) ProcessTransaction(req TransactionRequest) (int, TransactionResponse) {
	// Validate transaction type and amount before acquiring the lock.
	if req.Type != TxTypeWithdraw && req.Type != TxTypeTopup {
		return http.StatusBadRequest, TransactionResponse{
			Status:   TxStatusFailed,
			RespCode: "12",
			Message:  "Invalid transaction type; allowed: withdraw, topup",
		}
	}
	if req.Amount <= 0 {
		return http.StatusBadRequest, TransactionResponse{
			Status:   TxStatusFailed,
			RespCode: "13",
			Message:  "Amount must be greater than 0",
		}
	}

	// Acquire write lock so balance check + update + logging happen atomically.
	s.mu.Lock()
	defer s.mu.Unlock()

	card, exists := s.cards[req.CardNumber]
	if !exists || card.Status != CardStatusActive {
		s.logTransaction(req, TxStatusFailed)
		return http.StatusOK, TransactionResponse{
			Status:   TxStatusFailed,
			RespCode: "05",
			Message:  "Invalid card",
		}
	}

	// Hash the incoming PIN and compare in constant time to avoid timing attacks.
	inputHash := HashPIN(req.Pin)
	if subtle.ConstantTimeCompare([]byte(inputHash), []byte(card.PinHash)) != 1 {
		s.logTransaction(req, TxStatusFailed)
		return http.StatusOK, TransactionResponse{
			Status:   TxStatusFailed,
			RespCode: "06",
			Message:  "Invalid PIN",
		}
	}

	// Apply balance change.
	if req.Type == TxTypeWithdraw {
		if card.Balance < req.Amount {
			s.logTransaction(req, TxStatusFailed)
			return http.StatusOK, TransactionResponse{
				Status:   TxStatusFailed,
				RespCode: "99",
				Message:  "Insufficient balance",
			}
		}
		card.Balance -= req.Amount
	} else {
		card.Balance += req.Amount
	}

	s.logTransaction(req, TxStatusSuccess)
	newBalance := card.Balance
	return http.StatusOK, TransactionResponse{
		Status:   TxStatusSuccess,
		RespCode: "00",
		Balance:  &newBalance,
	}
}

// GetBalance returns the current balance and status for a card.
func (s *Store) GetBalance(cardNumber string) (BalanceResponse, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	card, exists := s.cards[cardNumber]
	if !exists {
		return BalanceResponse{}, false
	}
	return BalanceResponse{
		CardNumber: card.CardNumber,
		CardHolder: card.CardHolder,
		Balance:    card.Balance,
		Status:     card.Status,
	}, true
}

// GetTransactions returns all logged transactions for a given card number.
func (s *Store) GetTransactions(cardNumber string) ([]Transaction, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if _, exists := s.cards[cardNumber]; !exists {
		return nil, false
	}

	history := make([]Transaction, 0)
	for _, tx := range s.transactions {
		if tx.CardNumber == cardNumber {
			history = append(history, tx)
		}
	}
	return history, true
}
