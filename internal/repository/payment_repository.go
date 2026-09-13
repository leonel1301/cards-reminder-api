package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PaymentRepository struct {
	pool *pgxpool.Pool
}

func NewPaymentRepository(pool *pgxpool.Pool) *PaymentRepository {
	return &PaymentRepository{pool: pool}
}

func (r *PaymentRepository) HasPaymentForCycle(ctx context.Context, cardID uuid.UUID, cycleEnd time.Time) (bool, error) {
	const query = `
		SELECT EXISTS(
			SELECT 1 FROM card_payments
			WHERE card_id = $1 AND cycle_end = $2
		)
	`

	var exists bool
	err := r.pool.QueryRow(ctx, query, cardID, truncateDate(cycleEnd)).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check payment: %w", err)
	}

	return exists, nil
}

func (r *PaymentRepository) Create(ctx context.Context, cardID uuid.UUID, cycleEnd time.Time, notes *string) error {
	const query = `
		INSERT INTO card_payments (card_id, cycle_end, notes)
		VALUES ($1, $2, $3)
	`

	_, err := r.pool.Exec(ctx, query, cardID, truncateDate(cycleEnd), notes)
	if err != nil {
		return fmt.Errorf("create payment: %w", err)
	}

	return nil
}

func (r *PaymentRepository) CountByUserID(ctx context.Context, userID uuid.UUID) (int, error) {
	const query = `
		SELECT COUNT(*)::int
		FROM card_payments cp
		INNER JOIN cards c ON c.id = cp.card_id
		WHERE c.user_id = $1
	`

	var count int
	err := r.pool.QueryRow(ctx, query, userID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count payments by user: %w", err)
	}

	return count, nil
}

func (r *PaymentRepository) ListByUserID(ctx context.Context, userID uuid.UUID) ([]PaymentWithCardRecord, error) {
	const query = `
		SELECT
			cp.id,
			cp.card_id,
			cp.cycle_end,
			cp.paid_at,
			cp.notes,
			c.billing_cycle_day,
			c.payment_due_day,
			c.name,
			c.last_four_digits,
			c.is_active,
			c.owner_id
		FROM card_payments cp
		INNER JOIN cards c ON c.id = cp.card_id
		WHERE c.user_id = $1
		ORDER BY cp.cycle_end DESC, cp.paid_at DESC
	`

	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("list payments by user: %w", err)
	}
	defer rows.Close()

	payments := make([]PaymentWithCardRecord, 0)
	for rows.Next() {
		var payment PaymentWithCardRecord
		if err := rows.Scan(
			&payment.ID,
			&payment.CardID,
			&payment.CycleEnd,
			&payment.PaidAt,
			&payment.Notes,
			&payment.BillingCycleDay,
			&payment.PaymentDueDay,
			&payment.CardName,
			&payment.LastFourDigits,
			&payment.IsActive,
			&payment.OwnerID,
		); err != nil {
			return nil, fmt.Errorf("scan payment with card: %w", err)
		}
		payments = append(payments, payment)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate payments by user: %w", err)
	}

	return payments, nil
}

func (r *PaymentRepository) ListByCardID(ctx context.Context, cardID uuid.UUID) ([]PaymentRecord, error) {
	const query = `
		SELECT id, card_id, cycle_end, paid_at, notes
		FROM card_payments
		WHERE card_id = $1
		ORDER BY cycle_end DESC
	`

	rows, err := r.pool.Query(ctx, query, cardID)
	if err != nil {
		return nil, fmt.Errorf("list payments: %w", err)
	}
	defer rows.Close()

	payments := make([]PaymentRecord, 0)
	for rows.Next() {
		var payment PaymentRecord
		if err := rows.Scan(&payment.ID, &payment.CardID, &payment.CycleEnd, &payment.PaidAt, &payment.Notes); err != nil {
			return nil, fmt.Errorf("scan payment: %w", err)
		}
		payments = append(payments, payment)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate payments: %w", err)
	}

	return payments, nil
}

func (r *PaymentRepository) GetLatestByCardID(ctx context.Context, cardID uuid.UUID) (*PaymentRecord, error) {
	const query = `
		SELECT id, card_id, cycle_end, paid_at, notes
		FROM card_payments
		WHERE card_id = $1
		ORDER BY paid_at DESC, id DESC
		LIMIT 1
	`

	var payment PaymentRecord
	err := r.pool.QueryRow(ctx, query, cardID).Scan(
		&payment.ID,
		&payment.CardID,
		&payment.CycleEnd,
		&payment.PaidAt,
		&payment.Notes,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get latest payment: %w", err)
	}

	return &payment, nil
}

func (r *PaymentRepository) DeleteByID(ctx context.Context, id uuid.UUID) error {
	const query = `DELETE FROM card_payments WHERE id = $1`

	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete payment: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *PaymentRepository) GetByCardIDAndCycleEnd(ctx context.Context, cardID uuid.UUID, cycleEnd time.Time) (*PaymentRecord, error) {
	const query = `
		SELECT id, card_id, cycle_end, paid_at, notes
		FROM card_payments
		WHERE card_id = $1 AND cycle_end = $2
	`

	var payment PaymentRecord
	err := r.pool.QueryRow(ctx, query, cardID, truncateDate(cycleEnd)).Scan(
		&payment.ID,
		&payment.CardID,
		&payment.CycleEnd,
		&payment.PaidAt,
		&payment.Notes,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get payment: %w", err)
	}

	return &payment, nil
}

type PaymentRecord struct {
	ID       uuid.UUID
	CardID   uuid.UUID
	CycleEnd time.Time
	PaidAt   time.Time
	Notes    *string
}

type PaymentWithCardRecord struct {
	ID              uuid.UUID
	CardID          uuid.UUID
	CycleEnd        time.Time
	PaidAt          time.Time
	Notes           *string
	BillingCycleDay int
	PaymentDueDay   int
	CardName        string
	LastFourDigits  string
	IsActive        bool
	OwnerID         uuid.UUID
}

func truncateDate(t time.Time) time.Time {
	t = t.UTC()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
