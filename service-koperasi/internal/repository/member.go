package repository

import (
	"database/sql"
	"fmt"
)

type MemberRepository interface {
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
	Grade       int
}

type MemberResult struct {
	ID          string `json:"id"`
	PhoneNumber string `json:"phoneNumber"`
	Grade       int    `json:"grade"`
}

func (r *memberRepository) GetByPhone(phoneNumber string) (*MemberResult, error) {
	var member MemberResult
	err := r.db.QueryRow("SELECT id, phone_number, grade FROM koperasi_members WHERE phone_number = $1",
		phoneNumber).Scan(&member.ID, &member.PhoneNumber, &member.Grade)

	if err != nil {
		return nil, fmt.Errorf("failed to query members: %w", err)
	}

	return &member, err
}
