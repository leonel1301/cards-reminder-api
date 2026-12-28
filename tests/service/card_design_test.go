//go:build test

package service_test

import (
	"errors"
	"testing"

	"github.com/leonelortega/cards-reminder-api/internal/domain"
	"github.com/leonelortega/cards-reminder-api/internal/service"
)

func TestCardDesignValidation(t *testing.T) {
	text := func(value string) *string { return &value }

	cases := []struct {
		name   string
		design *string
		valid  bool
	}{
		{"missing", nil, true},
		{"known design", text("metal"), true},
		{"design added later", text("rose_gold2"), true},
		{"empty", text(""), false},
		{"uppercase", text("Metal"), false},
		{"with markup", text("<b>metal</b>"), false},
		{"too long", text("abcdefghijklmnopqrstuvwxyzabcdefg"), false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			errs := []error{
				service.ValidateCreateInputForTest(domain.CreateCardInput{
					Name: "Visa", LastFourDigits: "1234", BillingCycleDay: 1, PaymentDueDay: 15, Design: tc.design,
				}),
				service.ValidateUpdateInputForTest(domain.UpdateCardInput{Design: tc.design}),
			}

			for _, err := range errs {
				if tc.valid && err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				var validationErr service.ValidationError
				if !tc.valid && (!errors.As(err, &validationErr) || validationErr.Field != "design") {
					t.Fatalf("got %v, want a design validation error", err)
				}
			}
		})
	}
}
