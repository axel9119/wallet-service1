package service

import (
	"errors"
	"wallet-service/internal/repository"

	"github.com/google/uuid"
)

type WalletService struct {
	repo *repository.WalletRepo
}

func NewWalletService(repo *repository.WalletRepo) *WalletService {
	return &WalletService{repo: repo}
}

func (s *WalletService) Deposit(id uuid.UUID, amount int64) error {
	if amount <= 0 {
		return errors.New("amount must be positive")
	}
	return s.repo.UpdateBalance(id, amount)
}

func (s *WalletService) Withdraw(id uuid.UUID, amount int64) error {
	if amount <= 0 {
		return errors.New("amount must be positive")
	}

	balance, err := s.repo.GetBalance(id)
	if err != nil {
		return err
	}

	if balance < amount {
		return errors.New("insufficient funds")
	}

	return s.repo.UpdateBalance(id, -amount)
}

func (s *WalletService) GetBalance(id uuid.UUID) (int64, error) {
	return s.repo.GetBalance(id)
}

