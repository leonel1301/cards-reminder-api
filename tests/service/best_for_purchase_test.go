package service_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/leonelortega/cards-reminder-api/internal/domain"
	"github.com/leonelortega/cards-reminder-api/internal/service"
)

func TestRecommendBestForPurchase_salary30_prefersLongestFinancing(t *testing.T) {
	loc := time.FixedZone("PET", -5*3600)
	ref := time.Date(2026, 6, 18, 12, 0, 0, 0, loc)
	salaryDay := 30

	candidates := []service.PurchaseCandidate{
		buildTestPurchaseCandidate("CMR", 9, 5, salaryDay, ref, loc, true),
		buildTestPurchaseCandidate("BCP", 25, 23, salaryDay, ref, loc, true),
		buildTestPurchaseCandidate("IO", 25, 12, salaryDay, ref, loc, true),
	}

	got := service.RecommendBestForPurchase(candidates, ref, loc, "es")
	if got == nil {
		t.Fatal("expected recommendation")
	}
	if got.CardID != candidates[0].Card.ID {
		t.Fatalf("expected CMR card id %s, got %s", candidates[0].Card.ID, got.CardID)
	}
	if candidates[0].FinancingDays != 48 {
		t.Fatalf("expected CMR financing days 48, got %d", candidates[0].FinancingDays)
	}
	if candidates[1].FinancingDays != 35 {
		t.Fatalf("expected BCP financing days 35, got %d", candidates[1].FinancingDays)
	}
	if candidates[2].FinancingDays != 24 {
		t.Fatalf("expected IO financing days 24, got %d", candidates[2].FinancingDays)
	}
}

func TestRecommendBestForPurchase_salary15_penalizesPaymentBeforeSalary(t *testing.T) {
	loc := time.FixedZone("PET", -5*3600)
	ref := time.Date(2026, 6, 18, 12, 0, 0, 0, loc)
	salaryDay := 15

	candidates := []service.PurchaseCandidate{
		buildTestPurchaseCandidate("CMR", 9, 5, salaryDay, ref, loc, true),
		buildTestPurchaseCandidate("BCP", 25, 23, salaryDay, ref, loc, true),
		buildTestPurchaseCandidate("IO", 25, 12, salaryDay, ref, loc, true),
	}

	if candidates[2].AlignsWithSalary {
		t.Fatal("expected IO not to align with salary day 15")
	}
	if !candidates[1].AlignsWithSalary {
		t.Fatal("expected BCP to align with salary day 15")
	}
	if !candidates[0].AlignsWithSalary {
		t.Fatal("expected CMR to align with salary day 15")
	}

	got := service.RecommendBestForPurchase(candidates, ref, loc, "es")
	if got == nil {
		t.Fatal("expected recommendation")
	}
	if got.CardID != candidates[0].Card.ID {
		t.Fatalf("expected CMR card id %s, got %s", candidates[0].Card.ID, got.CardID)
	}
}

func TestNextSalaryDate(t *testing.T) {
	loc := time.UTC

	assertDate(t, service.NextSalaryDate(time.Date(2026, 6, 18, 0, 0, 0, 0, loc), 30, loc), 2026, 6, 30)
	assertDate(t, service.NextSalaryDate(time.Date(2026, 6, 18, 0, 0, 0, 0, loc), 15, loc), 2026, 7, 15)
	assertDate(t, service.NextSalaryDate(time.Date(2026, 6, 18, 0, 0, 0, 0, loc), 10, loc), 2026, 7, 10)
}

func TestBuildBestForPurchaseWhy_pendingDebtMentioned(t *testing.T) {
	loc := time.FixedZone("PET", -5*3600)
	ref := time.Date(2026, 6, 18, 12, 0, 0, 0, loc)
	candidate := buildTestPurchaseCandidate("CMR", 9, 5, 30, ref, loc, false)

	why := service.BuildBestForPurchaseWhy(candidate, service.TruncateToDateInLoc(ref, loc), loc, "es")
	if why == "" {
		t.Fatal("expected why message")
	}
	if !containsAll(why, "pendiente", "ciclo anterior") {
		t.Fatalf("expected pending debt mention, got: %s", why)
	}
}

// Closing day 25, payment day 23, December cycle already paid: the only open
// payment is the one a purchase today falls into, so it is not an old debt.
func TestBuildBestForPurchaseWhy_previousCyclePaidHasNoPendingDebt(t *testing.T) {
	loc := time.FixedZone("PET", -5*3600)
	ref := time.Date(2026, 12, 28, 20, 0, 0, 0, loc)
	candidate := buildTestPurchaseCandidate("BCP Oro", 25, 23, 30, ref, loc, true)
	cycle := service.ComputeBillingCycle(ref, 25, 23, loc)
	candidate.Status = service.BuildCardStatusInfo(ref, cycle, cycle.PaymentDue, 25, false, loc)

	refDate := service.TruncateToDateInLoc(ref, loc)
	why := service.BuildBestForPurchaseWhy(candidate, refDate, loc, "es")
	if !containsAll(why, "vence el 23/02/2027") {
		t.Fatalf("expected due date 23/02/2027, got: %s", why)
	}
	if contains(why, "pendiente") {
		t.Fatalf("expected no pending debt mention, got: %s", why)
	}

	// December not paid yet: that debt is due on 23/01/2027 and must stay.
	unpaid := buildTestPurchaseCandidate("BCP Oro", 25, 23, 30, ref, loc, false)
	why = service.BuildBestForPurchaseWhy(unpaid, refDate, loc, "es")
	if !containsAll(why, "pago pendiente el 23/01/2027 del ciclo anterior") {
		t.Fatalf("expected pending debt on 23/01/2027, got: %s", why)
	}
}

func buildTestPurchaseCandidate(
	name string,
	closingDay, paymentDay, salaryDay int,
	ref time.Time,
	loc *time.Location,
	paid bool,
) service.PurchaseCandidate {
	card := domain.Card{
		ID:              uuid.New(),
		Name:            name,
		LastFourDigits:  "1234",
		BillingCycleDay: closingDay,
		PaymentDueDay:   paymentDay,
	}
	status := domain.CardStatusInfo{
		IsPaidThisCycle: paid,
	}
	if !paid {
		prevCycle := service.PreviousBillingCycle(service.ComputeBillingCycle(ref, closingDay, paymentDay, loc), closingDay, loc)
		status.PaymentDueDate = service.PaymentDueForCycleEnd(prevCycle.End, closingDay, paymentDay, loc)
	}

	salary := salaryDay
	return service.BuildPurchaseCandidate(card, status, ref, &salary, loc)
}
