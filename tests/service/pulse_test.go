package service_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/leonelortega/cards-reminder-api/internal/domain"
	"github.com/leonelortega/cards-reminder-api/internal/service"
)

func TestComputePaymentStreaks(t *testing.T) {
	current, best := service.ComputePaymentStreaksForTest([]bool{true, true, false, true, true, true})
	if current != 2 {
		t.Fatalf("current streak: got %d want 2", current)
	}
	if best != 3 {
		t.Fatalf("best streak: got %d want 3", best)
	}

	current, best = service.ComputePaymentStreaksForTest([]bool{false, true, true})
	if current != 0 || best != 2 {
		t.Fatalf("got current=%d best=%d want 0,2", current, best)
	}

	current, best = service.ComputePaymentStreaksForTest(nil)
	if current != 0 || best != 0 {
		t.Fatalf("empty: got current=%d best=%d", current, best)
	}
}

func TestBuildPulse_onTimeHistoryAndStreak(t *testing.T) {
	loc := time.FixedZone("PET", -5*3600)
	now := time.Date(2026, 9, 8, 12, 0, 0, 0, loc)
	ownerID := uuid.New()
	cardID := uuid.New()
	salaryDay := 30

	card := domain.Card{
		ID:              cardID,
		OwnerID:         ownerID,
		Name:            "BCP",
		LastFourDigits:  "1234",
		BillingCycleDay: 25,
		PaymentDueDay:   15,
		IsActive:        true,
	}

	payments := []service.PulsePaymentEvent{
		{
			CardID:   cardID,
			CycleEnd: time.Date(2026, 8, 25, 0, 0, 0, 0, loc),
			PaidAt:   time.Date(2026, 9, 10, 0, 0, 0, 0, loc), // late vs due 15/09? wait cycle end Aug 25 due Sep 15 - paid Sep 10 is on time
			DueDate:  time.Date(2026, 9, 15, 0, 0, 0, 0, loc),
			OnTime:   true,
		},
		{
			CardID:   cardID,
			CycleEnd: time.Date(2026, 7, 25, 0, 0, 0, 0, loc),
			PaidAt:   time.Date(2026, 8, 12, 0, 0, 0, 0, loc),
			DueDate:  time.Date(2026, 8, 15, 0, 0, 0, 0, loc),
			OnTime:   true,
		},
		{
			CardID:   cardID,
			CycleEnd: time.Date(2026, 6, 25, 0, 0, 0, 0, loc),
			PaidAt:   time.Date(2026, 7, 20, 0, 0, 0, 0, loc),
			DueDate:  time.Date(2026, 7, 15, 0, 0, 0, 0, loc),
			OnTime:   false,
		},
	}

	pulse := service.BuildPulseForTest(service.PulseInput{
		Payments:    payments,
		ActiveCards: []domain.Card{card},
		OwnersByID: map[uuid.UUID]domain.Owner{
			ownerID: {ID: ownerID, Name: "Yo", SalaryDay: &salaryDay, IsSelf: true},
		},
		DashboardItems: []domain.DashboardItem{
			{Card: card, Status: domain.CardStatusInfo{Status: domain.CardStatusOnTrack}},
		},
		Now:      now,
		Loc:      loc,
		Language: "es",
	})

	if pulse.Stats.TotalPayments != 3 {
		t.Fatalf("total payments: got %d", pulse.Stats.TotalPayments)
	}
	if pulse.Stats.OnTimePayments != 2 || pulse.Stats.LatePayments != 1 {
		t.Fatalf("on/late: %d/%d", pulse.Stats.OnTimePayments, pulse.Stats.LatePayments)
	}
	if pulse.Stats.CurrentStreak != 2 {
		t.Fatalf("current streak: got %d want 2", pulse.Stats.CurrentStreak)
	}
	if pulse.Stats.BestStreak != 2 {
		t.Fatalf("best streak: got %d want 2", pulse.Stats.BestStreak)
	}
	if pulse.Score <= 0 || pulse.Score > 100 {
		t.Fatalf("score out of range: %d", pulse.Score)
	}
	if len(pulse.Insights) == 0 {
		t.Fatal("expected insights")
	}
}

func TestBuildPulse_salaryConflictInsight(t *testing.T) {
	loc := time.UTC
	now := time.Date(2026, 9, 8, 12, 0, 0, 0, loc)
	ownerID := uuid.New()
	salaryDay := 20 // next salary Sep 20
	card := domain.Card{
		ID:              uuid.New(),
		OwnerID:         ownerID,
		Name:            "IO",
		LastFourDigits:  "9999",
		BillingCycleDay: 25,
		PaymentDueDay:   12, // next due Sep 12 — before salary
		IsActive:        true,
	}

	pulse := service.BuildPulseForTest(service.PulseInput{
		ActiveCards: []domain.Card{card},
		OwnersByID: map[uuid.UUID]domain.Owner{
			ownerID: {ID: ownerID, SalaryDay: &salaryDay, IsSelf: true},
		},
		DashboardItems: []domain.DashboardItem{
			{Card: card, Status: domain.CardStatusInfo{Status: domain.CardStatusDueSoon}},
		},
		Now:      now,
		Loc:      loc,
		Language: "en",
	})

	found := false
	for _, insight := range pulse.Insights {
		if insight.ID == "salary_conflict" {
			found = true
			if insight.Severity != domain.PulseInsightAttention {
				t.Fatalf("unexpected severity %s", insight.Severity)
			}
		}
		if insight.ID == "building_history" {
			// also expected for new users
		}
	}
	if !found {
		t.Fatalf("expected salary_conflict insight, got %#v", pulse.Insights)
	}
}

func TestComputePulseScore_penalizesOverdue(t *testing.T) {
	stats := domain.PulseStats{
		TotalPayments:  10,
		OnTimePayments: 10,
		OnTimeRate:     100,
		CurrentStreak:  5,
	}
	healthy := service.ComputePulseScoreForTest(stats, nil)
	overdue := service.ComputePulseScoreForTest(stats, []domain.DashboardItem{
		{Status: domain.CardStatusInfo{Status: domain.CardStatusOverdue}},
	})
	if overdue >= healthy {
		t.Fatalf("overdue score %d should be lower than healthy %d", overdue, healthy)
	}
}
