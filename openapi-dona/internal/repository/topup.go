package repository

import (
	"database/sql"
	"errors"
	"fmt"
)

var ErrInsufficientBalance = errors.New("insufficient balance")

type TopupRepository interface {
	Process(req *TopupRequest, partnerID string) error
}

type topupRepository struct {
	DB *sql.DB
}

func NewTopupRepository(db *sql.DB) TopupRepository {
	return &topupRepository{DB: db}
}

type TopupRequest struct {
	PartnerReferenceNo string `json:"partnerReferenceNo"`
	CustomerNumber     string `json:"customerNumber"`
	Amount             struct {
		Value    float64 `json:"value"`
		Currency string  `json:"currency"`
	} `json:"amount"`
}

func (req *TopupRequest) Validate() error {
	if req.PartnerReferenceNo == "" {
		return fmt.Errorf("partnerReferenceNo is required")
	}
	if req.CustomerNumber == "" {
		return fmt.Errorf("customerNumber is required")
	}
	if req.Amount.Value == 0 {
		return fmt.Errorf("amount.value is required")
	}
	return nil
}

func (r *topupRepository) Process(req *TopupRequest, partnerID string) error {
	// Start a database transaction
	tx, err := r.DB.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Get current partner deposit balance with row lock to prevent race conditions
	var currentBalance float64
	err = tx.QueryRow("SELECT deposit_balance FROM dona_partners WHERE partner_id = $1 FOR UPDATE", partnerID).Scan(&currentBalance)
	if err != nil {
		return fmt.Errorf("failed to get partner balance: %w", err)
	}

	// Check if partner has sufficient balance
	if currentBalance < req.Amount.Value {
		return ErrInsufficientBalance
	}

	// Calculate new balance
	newBalance := currentBalance - req.Amount.Value

	// Update partner's deposit balance
	_, err = tx.Exec("UPDATE dona_partners SET deposit_balance = $1 WHERE partner_id = $2",
		newBalance, partnerID)
	if err != nil {
		return fmt.Errorf("failed to update partner balance: %w", err)
	}

	// Insert topup record
	_, err = tx.Exec("INSERT INTO dona_topup (partner_reference_no, customer_number, amount_value, amount_currency, partner_id) VALUES ($1, $2, $3, $4, $5)",
		req.PartnerReferenceNo, req.CustomerNumber, req.Amount.Value, req.Amount.Currency, partnerID)
	if err != nil {
		return fmt.Errorf("failed to insert topup record: %w", err)
	}

	// Calculate member balance
	var memberBalance float64
	err = tx.QueryRow("SELECT dona_members.balance FROM dona_members WHERE phone_number = $1", req.CustomerNumber).Scan(&memberBalance)
	if err != nil {
		return fmt.Errorf("failed to get member balance: %w", err)
	}
	newMemberBalance := memberBalance + req.Amount.Value

	// Update member balance
	_, err = tx.Exec("UPDATE dona_members SET balance = $1 WHERE phone_number = $2", newMemberBalance, req.CustomerNumber)
	if err != nil {
		return fmt.Errorf("failed to tupdate member balance")
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}
