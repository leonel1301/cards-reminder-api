//go:build test

package service

import (
	"time"

	"github.com/leonelortega/cards-reminder-api/internal/domain"
)

type PurchaseCandidate = purchaseCandidate

func BuildPurchaseCandidate(
	card domain.Card,
	status domain.CardStatusInfo,
	now time.Time,
	salaryDay *int,
	loc *time.Location,
) PurchaseCandidate {
	return buildPurchaseCandidate(card, status, now, salaryDay, loc)
}

func BuildBestForPurchaseWhy(
	candidate PurchaseCandidate,
	refDate time.Time,
	loc *time.Location,
	language string,
) string {
	return buildBestForPurchaseWhy(candidate, refDate, loc, language)
}

func TruncateToDateInLoc(t time.Time, loc *time.Location) time.Time {
	return truncateToDateInLoc(t, loc)
}

type PulseInput = pulseInput
type PulsePaymentEvent = pulsePaymentEvent

func BuildPulseForTest(input PulseInput) *domain.PulseResponse {
	return BuildPulse(input)
}

func ComputePaymentStreaksForTest(onTimeNewestFirst []bool) (int, int) {
	return computePaymentStreaks(onTimeNewestFirst)
}

func ComputePulseScoreForTest(stats domain.PulseStats, dashboard []domain.DashboardItem) int {
	return computePulseScore(stats, dashboard)
}

func ValidateCreateInputForTest(input domain.CreateCardInput) error {
	return validateCreateInput(input)
}

func ValidateUpdateInputForTest(input domain.UpdateCardInput) error {
	return validateUpdateInput(input)
}
