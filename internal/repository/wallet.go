package repository

import (
	"database/sql"
	"errors"

	"github.com/google/uuid"
)

type WalletRepo struct {
	db *sql.DB
}

func NewWalletRepo(db *sql.DB) *WalletRepo {
	return &WalletRepo{db: db}
}

func (r *WalletRepo) GetBalance(id uuid.UUID) (int64, error) {
	var balance int64
	err := r.db.QueryRow("SELECT balance FROM wallets WHERE id=$1", id).Scan(&balance)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil
		}
		return 0, err
	}
	return balance, nil
}

func (r *WalletRepo) UpdateBalance(id uuid.UUID, amount int64) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var current int64
	err = tx.QueryRow("SELECT balance FROM wallets WHERE id=$1 FOR UPDATE", id).Scan(&current)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			_, err := tx.Exec("INSERT INTO wallets(id, balance) VALUES($1,$2)", id, amount)
			if err != nil {
				return err
			}
		} else {
			return err
		}
	} else {
		_, err := tx.Exec("UPDATE wallets SET balance=$1 WHERE id=$2", current+amount, id)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}
