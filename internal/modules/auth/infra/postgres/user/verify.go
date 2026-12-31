package userrepo

import (
	"context"
	"fmt"
)

func (r *UserRepository) SaveVerificationCode(ctx context.Context, email, hashedCode string) error {
	res, err := r.DB.ExecContext(ctx,
		`UPDATE users SET verification_code_hash=$1, verification_expires_at = NOW() + INTERVAL '10 minutes' WHERE email=$2;`,
		hashedCode, email,
	)
	if err != nil {
		return fmt.Errorf("failed to update verification code: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check affected rows: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("no user found with email %s", email)
	}

	return nil
}

func (r *UserRepository) MarkUserVerified(ctx context.Context, email string) error {
	res, err := r.DB.ExecContext(ctx, `
		UPDATE users
		SET verified = TRUE,
		    verification_hash = '',
		    verification_expires_at = NULL
		WHERE email = $1
		  AND verified = FALSE
	`, email)
	if err != nil {
		return fmt.Errorf("failed to mark user verified: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("no unverified user found with email %s", email)
	}

	return nil
}
