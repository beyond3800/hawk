package database

import (
	"errors"
	"testing"
	"fmt"
)


func TestTransaction(t *testing.T){
	setupTestDB(t)
	createWalletTable(t)
	err := HawkDB().Transaction(func(tx *Builder) error {

		result, err := tx.Table("users").Create(map[string]any{
			"name": "Adams",
			"email": "adams@gmail.com",
		})
		if err != nil {
			t.Fatal("Unable to create user", err)
			return err
		}
		id, err := result.LastInsertId()
		if err != nil {
			t.Fatal("Unable to get last insert ID", err)
			return err
		}
		_, err = tx.Table("wallets").Create(map[string]any{
			"user_id": id,
			"balance": 0,
		})
		if err != nil {
			t.Fatal("Unable to create wallet", err)
			return err
		}
		return nil
	})
	assertCount(t, "users", 1)
	assertCount(t, "wallets", 1)
	if err != nil {
		t.Fatal("Transaction failed", err)
	}
}
func TestTransactionRollback(t *testing.T) {

	setupTestDB(t)
	createWalletTable(t)

	err := HawkDB().Transaction(func(tx *Builder) error {

		_, err := tx.Table("users").Create(map[string]any{
			"name": "Adam",
			"email": "adam@test.com",
		})

		if err != nil {
			return err
		}

		return errors.New("force rollback")
	})

	if err == nil {
		t.Fatal("expected rollback error")
	}

	assertCount(t, "users", 0)
	assertCount(t, "wallets", 0)
}
func TestTransactionRollbackOnInsertError(t *testing.T) {
	setupTestDB(t)
	createWalletTable(t)

	err := HawkDB().Transaction(func(tx *Builder) error {

		_, err := tx.Table("users").Create(map[string]any{
			"name":  "Adam",
			"email": "adam@test.com",
		})
		if err != nil {
			return err
		}

		// Intentionally use a column that does not exist.
		_, err = tx.Table("wallets").Create(map[string]any{
			"user_id":         1,
			"balance":         0,
			"invalid_column":  "this should fail",
		})

		if err != nil {
			return err
		}

		return nil
	})

	if err == nil {
		t.Fatal("expected transaction to fail")
	}

	assertCount(t, "users", 0)
	assertCount(t, "wallets", 0)
}

func TestLockedPicked(t *testing.T){
	setupTestDB(t)
	seedUser(t,10)
	type User struct{
		name string
		password string
	}
	var user User
	err := HawkDB().Transaction(func(tx *Builder) error {
		tx.Where("id",1).SkipLocked().First(&user)
		return nil
	})

	if err != nil{
		t.Fatal(err)
	}
}


func TestSkipLocked(t *testing.T) {
	setupTestDB(t)
	seedUser(t, 10)

	type User struct {
		ID       int    `json:"id"    db:"id"`
		Name     string `json:"name"  db:"name"`
		Email    string `json:"email" db:"email"`
	}

	locked := make(chan struct{})
	release := make(chan struct{})
	errCh := make(chan error, 1)

	// Transaction A locks user 1.
	go func() {
		errCh <- HawkDB().Transaction(func(tx *Builder) error {
			var user User

			if err := tx.Table("users").
				Where("id", 1).
				SkipLocked().
				First(&user); err != nil {
				return err
			}

			if user.ID != 1 {
				return fmt.Errorf("expected user 1, got %d", user.ID)
			}

			close(locked)
			<-release

			return nil
		})
	}()

	// Wait until transaction A has selected and locked user 1.
	<-locked

	// Transaction B should skip user 1 and select user 2.
	var second User
	err := HawkDB().Transaction(func(tx *Builder) error {
		return tx.Table("users").
			Where("id", 1).
			OrWhere("id", 2).
			OrderBy("id", "ASC").
			SkipLocked().
			First(&second)
	})

	close(release)

	if txErr := <-errCh; txErr != nil {
		t.Fatalf("transaction A failed: %v", txErr)
	}

	if err != nil {
		t.Fatalf("transaction B failed: %v", err)
	}

	if second.ID != 2 {
		t.Fatalf("expected transaction B to skip user 1 and select user 2; got user %d", second.ID)
	}
}
