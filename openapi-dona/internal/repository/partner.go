package repository

import (
	"database/sql"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
)

type PartnerRepository interface {
	Create(depositBalance float64, publicKey, privateKey string) (*PartnerResult, error)
	GetByID(partnerID string) (*Partner, error)
	GetAll() ([]PartnerResult, error)
	UpdateBalance(partnerID string, newBalance float64) error
	GetBalance(partnerID string) (float64, error)
}

type partnerRepository struct {
	db *sql.DB
}

func NewPartnerRepository(db *sql.DB) PartnerRepository {
	return &partnerRepository{db: db}
}

type Partner struct {
	PartnerID      string
	DepositBalance float64
	PublicKey      string
	PrivateKey     string
}

type PartnerResult struct {
	PartnerID      string  `json:"partner_id"`
	DepositBalance float64 `json:"deposit_balance"`
	PublicKey      string  `json:"public_key"`
	PrivateKey     string  `json:"private_key"`
}

func (r *partnerRepository) Create(depositBalance float64, publicKey, privateKey string) (*PartnerResult, error) {
	partnerID := uuid.New().String()
	_, err := r.db.Exec("INSERT INTO dona_partners (partner_id, deposit_balance, public_key, private_key) VALUES ($1, $2, $3, $4)",
		partnerID, depositBalance, publicKey, privateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to create partner: %w", err)
	}

	response := &PartnerResult{
		PartnerID:      partnerID,
		DepositBalance: depositBalance,
		PublicKey:      publicKey,
		PrivateKey:     privateKey,
	}

	return response, nil
}

func (r *partnerRepository) GetByID(partnerID string) (*Partner, error) {
	var partner Partner
	err := r.db.QueryRow("SELECT partner_id, deposit_balance, public_key FROM dona_partners WHERE partner_id = $1",
		partnerID).Scan(&partner.PartnerID, &partner.DepositBalance, &partner.PublicKey)
	if err != nil {
		return nil, fmt.Errorf("failed to get partner: %w", err)
	}
	return &partner, nil
}

func (r *partnerRepository) GetAll() ([]PartnerResult, error) {
	rows, err := r.db.Query("SELECT partner_id, deposit_balance, public_key FROM dona_partners")
	if err != nil {
		return nil, fmt.Errorf("failed to query partners: %w", err)
	}
	defer func(rows *sql.Rows) {
		err := rows.Close()
		if err != nil {

		}
	}(rows)

	var partners []PartnerResult
	for rows.Next() {
		var partner Partner
		if err := rows.Scan(&partner.PartnerID, &partner.DepositBalance, &partner.PublicKey); err != nil {
			slog.Error("Failed to scan partner", "error", err)
			continue
		}
		partners = append(partners, PartnerResult{
			PartnerID:      partner.PartnerID,
			DepositBalance: partner.DepositBalance,
			PublicKey:      partner.PublicKey,
			PrivateKey:     partner.PrivateKey,
		})
	}

	return partners, nil
}

func (r *partnerRepository) UpdateBalance(partnerID string, newBalance float64) error {
	_, err := r.db.Exec("UPDATE dona_partners SET deposit_balance = $1 WHERE partner_id = $2",
		newBalance, partnerID)
	if err != nil {
		return fmt.Errorf("failed to update partner balance: %w", err)
	}
	return nil
}

func (r *partnerRepository) GetBalance(partnerID string) (float64, error) {
	var currentBalance float64
	err := r.db.QueryRow("SELECT deposit_balance FROM dona_partners WHERE partner_id = $1", partnerID).Scan(&currentBalance)
	if err != nil {
		return 0, fmt.Errorf("failed to get partner balance: %w", err)
	}

	return currentBalance, nil
}
