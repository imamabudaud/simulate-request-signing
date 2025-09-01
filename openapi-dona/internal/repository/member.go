package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"math/rand"

	"github.com/google/uuid"
)

type MemberRepository interface {
	Create(phoneNumber string, balance float64) (*MemberResult, error)
	GetAll() ([]MemberResult, error)
	GetByPhone(phoneNumber string) (*MemberResult, error)
}

type memberRepository struct {
	db *sql.DB
}

func NewMemberRepository(db *sql.DB) MemberRepository {
	return &memberRepository{db: db}
}

type Member struct {
	ID          string
	PhoneNumber string
	Balance     float64
}

type MemberResult struct {
	ID          string  `json:"id"`
	PhoneNumber string  `json:"phoneNumber"`
	Balance     float64 `json:"balance"`
}

var ErrMemberAlreadyExists = errors.New("member already exists")

func (r *memberRepository) Create(phoneNumber string, balance float64) (*MemberResult, error) {
	var existingID string
	err := r.db.QueryRow("SELECT id FROM dona_members WHERE phone_number = $1", phoneNumber).Scan(&existingID)
	if err == nil {
		return nil, ErrMemberAlreadyExists
	}

	id := uuid.New().String()
	_, err = r.db.Exec("INSERT INTO dona_members (id, phone_number, balance) VALUES ($1, $2, $3)",
		id, phoneNumber, balance)
	if err != nil {
		return nil, fmt.Errorf("failed to create member: %w", err)
	}

	// for simulation only, copy all members to koperasi member
	randomGrade := rand.Intn(4) + 1
	_, err = r.db.Exec("INSERT INTO koperasi_members (id, phone_number, grade) VALUES ($1, $2, $3)",
		id, phoneNumber, randomGrade)
	if err != nil {
		return nil, fmt.Errorf("failed to copy members: %w", err)
	}

	response := &MemberResult{
		ID:          id,
		PhoneNumber: phoneNumber,
		Balance:     balance,
	}

	return response, nil
}

func (r *memberRepository) GetAll() ([]MemberResult, error) {
	rows, err := r.db.Query("SELECT id, phone_number, balance FROM dona_members")
	if err != nil {
		return nil, fmt.Errorf("failed to query members: %w", err)
	}
	defer rows.Close()

	var members []MemberResult
	for rows.Next() {
		var member MemberResult
		if err := rows.Scan(&member.ID, &member.PhoneNumber, &member.Balance); err != nil {
			slog.Error("Failed to scan member", "error", err)
			continue
		}
		members = append(members, member)
	}

	return members, nil
}

func (r *memberRepository) GetByPhone(phoneNumber string) (*MemberResult, error) {
	var member MemberResult
	err := r.db.QueryRow("SELECT id, phone_number, balance FROM dona_members WHERE phone_number = $1",
		phoneNumber).Scan(&member.ID, &member.PhoneNumber, &member.Balance)
	if err != nil {
		return nil, fmt.Errorf("failed to query members: %w", err)
	}

	return &member, nil
}
