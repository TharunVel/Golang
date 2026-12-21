package main

import (
	"net/http"
	"testing"
)

func setupTestStore() *Store {
	s := NewStore()
	s.SeedCard(&Card{
		CardNumber: "4123456789012345",
		CardHolder: "John Doe",
		PinHash:    HashPIN("1234"),
		Balance:    1000,
		Status:     CardStatusActive,
	})
	s.SeedCard(&Card{
		CardNumber: "4123456789019999",
		CardHolder: "Jane Smith",
		PinHash:    HashPIN("5678"),
		Balance:    500,
		Status:     CardStatusBlocked,
	})
	return s
}

func TestWithdrawSuccess(t *testing.T) {
	s := setupTestStore()
	code, resp := s.ProcessTransaction(TransactionRequest{
		CardNumber: "4123456789012345",
		Pin:        "1234",
		Type:       TxTypeWithdraw,
		Amount:     200,
	})
	if code != http.StatusOK || resp.Status != TxStatusSuccess || resp.RespCode != "00" {
		t.Fatalf("expected success 00, got code=%d resp=%+v", code, resp)
	}
	if resp.Balance == nil || *resp.Balance != 800 {
		t.Fatalf("expected balance 800, got %v", resp.Balance)
	}
}

func TestTopupSuccess(t *testing.T) {
	s := setupTestStore()
	code, resp := s.ProcessTransaction(TransactionRequest{
		CardNumber: "4123456789012345",
		Pin:        "1234",
		Type:       TxTypeTopup,
		Amount:     300,
	})
	if code != http.StatusOK || resp.Status != TxStatusSuccess || resp.RespCode != "00" {
		t.Fatalf("expected success 00, got code=%d resp=%+v", code, resp)
	}
	if resp.Balance == nil || *resp.Balance != 1300 {
		t.Fatalf("expected balance 1300, got %v", resp.Balance)
	}
}

func TestInvalidCard(t *testing.T) {
	s := setupTestStore()
	_, resp := s.ProcessTransaction(TransactionRequest{
		CardNumber: "0000000000000000",
		Pin:        "1234",
		Type:       TxTypeWithdraw,
		Amount:     100,
	})
	if resp.Status != TxStatusFailed || resp.RespCode != "05" {
		t.Fatalf("expected failed 05, got %+v", resp)
	}
}

func TestBlockedCard(t *testing.T) {
	s := setupTestStore()
	_, resp := s.ProcessTransaction(TransactionRequest{
		CardNumber: "4123456789019999",
		Pin:        "5678",
		Type:       TxTypeWithdraw,
		Amount:     100,
	})
	if resp.Status != TxStatusFailed || resp.RespCode != "05" {
		t.Fatalf("expected failed 05 for blocked card, got %+v", resp)
	}
}

func TestInvalidPIN(t *testing.T) {
	s := setupTestStore()
	_, resp := s.ProcessTransaction(TransactionRequest{
		CardNumber: "4123456789012345",
		Pin:        "9999",
		Type:       TxTypeWithdraw,
		Amount:     100,
	})
	if resp.Status != TxStatusFailed || resp.RespCode != "06" {
		t.Fatalf("expected failed 06, got %+v", resp)
	}
}

func TestInsufficientBalance(t *testing.T) {
	s := setupTestStore()
	_, resp := s.ProcessTransaction(TransactionRequest{
		CardNumber: "4123456789012345",
		Pin:        "1234",
		Type:       TxTypeWithdraw,
		Amount:     5000,
	})
	if resp.Status != TxStatusFailed || resp.RespCode != "99" {
		t.Fatalf("expected failed 99, got %+v", resp)
	}
}

func TestInvalidAmountAndType(t *testing.T) {
	s := setupTestStore()
	code, resp := s.ProcessTransaction(TransactionRequest{
		CardNumber: "4123456789012345",
		Pin:        "1234",
		Type:       TxTypeWithdraw,
		Amount:     0,
	})
	if code != http.StatusBadRequest || resp.Status != TxStatusFailed {
		t.Fatalf("expected 400 for zero amount, got code=%d resp=%+v", code, resp)
	}

	code, resp = s.ProcessTransaction(TransactionRequest{
		CardNumber: "4123456789012345",
		Pin:        "1234",
		Type:       "transfer",
		Amount:     100,
	})
	if code != http.StatusBadRequest || resp.Status != TxStatusFailed {
		t.Fatalf("expected 400 for invalid type, got code=%d resp=%+v", code, resp)
	}
}

func TestTransactionHistoryLogged(t *testing.T) {
	s := setupTestStore()
	s.ProcessTransaction(TransactionRequest{
		CardNumber: "4123456789012345",
		Pin:        "1234",
		Type:       TxTypeWithdraw,
		Amount:     200,
	})
	s.ProcessTransaction(TransactionRequest{
		CardNumber: "4123456789012345",
		Pin:        "wrong",
		Type:       TxTypeWithdraw,
		Amount:     50,
	})

	history, found := s.GetTransactions("4123456789012345")
	if !found || len(history) != 2 {
		t.Fatalf("expected 2 logged transactions, got found=%v len=%d", found, len(history))
	}
	if history[0].Status != TxStatusSuccess || history[1].Status != TxStatusFailed {
		t.Fatalf("unexpected statuses in history: %+v", history)
	}
}
