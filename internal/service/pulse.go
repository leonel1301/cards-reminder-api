package service

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/leonelortega/cards-reminder-api/internal/domain"
	"github.com/leonelortega/cards-reminder-api/internal/i18n"
	"github.com/leonelortega/cards-reminder-api/internal/repository"
)

type pulsePaymentEvent struct {
	CardID   uuid.UUID
	CycleEnd time.Time
	PaidAt   time.Time
	DueDate  time.Time
	OnTime   bool
	CardName string
	LastFour string
}

type pulseInput struct {
	Payments       []pulsePaymentEvent
	ActiveCards    []domain.Card
	OwnersByID     map[uuid.UUID]domain.Owner
	DashboardItems []domain.DashboardItem
	Now            time.Time
	Loc            *time.Location
	Language       string
}

func BuildPulse(input pulseInput) *domain.PulseResponse {
	loc := input.Loc
	if loc == nil {
		loc = time.UTC
	}
	now := truncateToDateInLoc(input.Now, loc)

	events := append([]pulsePaymentEvent(nil), input.Payments...)
	sort.SliceStable(events, func(i, j int) bool {
		if events[i].CycleEnd.Equal(events[j].CycleEnd) {
			return events[i].PaidAt.After(events[j].PaidAt)
		}
		return events[i].CycleEnd.After(events[j].CycleEnd)
	})

	stats := domain.PulseStats{
		ActiveCards: len(input.ActiveCards),
	}

	onTimeFlags := make([]bool, 0, len(events))
	var earliest, latest time.Time
	for _, event := range events {
		stats.TotalPayments++
		if event.OnTime {
			stats.OnTimePayments++
		} else {
			stats.LatePayments++
		}
		onTimeFlags = append(onTimeFlags, event.OnTime)

		cycleEnd := truncateToDateInLoc(event.CycleEnd, loc)
		if earliest.IsZero() || cycleEnd.Before(earliest) {
			earliest = cycleEnd
		}
		if latest.IsZero() || cycleEnd.After(latest) {
			latest = cycleEnd
		}
	}

	if stats.TotalPayments > 0 {
		stats.OnTimeRate = math.Round((float64(stats.OnTimePayments)/float64(stats.TotalPayments))*1000) / 10
	}
	stats.CurrentStreak, stats.BestStreak = computePaymentStreaks(onTimeFlags)
	stats.HistoryMonths = historyMonthsBetween(earliest, latest, now)

	score := computePulseScore(stats, input.DashboardItems)
	label := pulseScoreLabel(score, stats.TotalPayments)

	insights := buildPulseInsights(pulseInsightInput{
		Stats:          stats,
		Score:          score,
		ScoreLabel:     label,
		ActiveCards:    input.ActiveCards,
		OwnersByID:     input.OwnersByID,
		DashboardItems: input.DashboardItems,
		Now:            now,
		Loc:            loc,
		Language:       input.Language,
	})

	if insights == nil {
		insights = []domain.PulseInsight{}
	}

	return &domain.PulseResponse{
		Score:      score,
		ScoreLabel: label,
		Stats:      stats,
		Insights:   insights,
	}
}

func computePaymentStreaks(onTimeNewestFirst []bool) (current, best int) {
	run := 0
	for i, onTime := range onTimeNewestFirst {
		if onTime {
			run++
			if run > best {
				best = run
			}
			if i == current {
				current = run
			}
			continue
		}
		run = 0
	}

	current = 0
	for _, onTime := range onTimeNewestFirst {
		if !onTime {
			break
		}
		current++
	}
	return current, best
}

func historyMonthsBetween(earliest, latest, now time.Time) int {
	if earliest.IsZero() {
		return 0
	}
	end := latest
	if end.IsZero() || now.After(end) {
		end = now
	}
	months := (end.Year()-earliest.Year())*12 + int(end.Month()-earliest.Month()) + 1
	if months < 1 {
		return 1
	}
	return months
}

func computePulseScore(stats domain.PulseStats, dashboard []domain.DashboardItem) int {
	if stats.TotalPayments == 0 {
		// Encourage first marks without pretending there is a history score.
		overdue := 0
		urgent := 0
		for _, item := range dashboard {
			switch item.Status.Status {
			case domain.CardStatusOverdue:
				overdue++
			case domain.CardStatusUrgent:
				urgent++
			}
		}
		score := 40
		score -= min(overdue*20, 40)
		score -= min(urgent*8, 16)
		if score < 0 {
			return 0
		}
		return score
	}

	score := int(math.Round(stats.OnTimeRate * 0.70))
	score += min(stats.CurrentStreak*3, 18)
	score += min(stats.TotalPayments, 12)

	overdue := 0
	urgent := 0
	for _, item := range dashboard {
		switch item.Status.Status {
		case domain.CardStatusOverdue:
			overdue++
		case domain.CardStatusUrgent:
			urgent++
		}
	}
	score -= min(overdue*20, 40)
	score -= min(urgent*8, 16)

	if score < 0 {
		return 0
	}
	if score > 100 {
		return 100
	}
	return score
}

func pulseScoreLabel(score, totalPayments int) domain.PulseScoreLabel {
	if totalPayments < 3 {
		return domain.PulseScoreBuilding
	}
	switch {
	case score >= 85:
		return domain.PulseScoreExcellent
	case score >= 70:
		return domain.PulseScoreSolid
	case score >= 45:
		return domain.PulseScoreDeveloping
	default:
		return domain.PulseScoreBuilding
	}
}

type pulseInsightInput struct {
	Stats          domain.PulseStats
	Score          int
	ScoreLabel     domain.PulseScoreLabel
	ActiveCards    []domain.Card
	OwnersByID     map[uuid.UUID]domain.Owner
	DashboardItems []domain.DashboardItem
	Now            time.Time
	Loc            *time.Location
	Language       string
}

func buildPulseInsights(input pulseInsightInput) []domain.PulseInsight {
	lang := i18n.NormalizeLanguage(input.Language)
	insights := make([]domain.PulseInsight, 0, 4)

	overdueCards := cardsWithStatus(input.DashboardItems, domain.CardStatusOverdue)
	if len(overdueCards) > 0 {
		insights = append(insights, domain.PulseInsight{
			ID:       "overdue_now",
			Severity: domain.PulseInsightAttention,
			Title:    pulseCopy(lang, "overdue_title"),
			Body:     pulseCopyf(lang, "overdue_body", formatCardNames(overdueCards)),
		})
	}

	if conflictCards := salaryConflictCards(input.ActiveCards, input.OwnersByID, input.Now, input.Loc); len(conflictCards) > 0 {
		insights = append(insights, domain.PulseInsight{
			ID:       "salary_conflict",
			Severity: domain.PulseInsightAttention,
			Title:    pulseCopy(lang, "salary_conflict_title"),
			Body:     pulseCopyf(lang, "salary_conflict_body", formatCardNames(conflictCards)),
		})
	}

	if input.Stats.CurrentStreak >= 3 {
		insights = append(insights, domain.PulseInsight{
			ID:       "streak",
			Severity: domain.PulseInsightPositive,
			Title:    pulseCopy(lang, "streak_title"),
			Body:     pulseCopyf(lang, "streak_body", input.Stats.CurrentStreak),
		})
	} else if input.Stats.TotalPayments < 3 {
		insights = append(insights, domain.PulseInsight{
			ID:       "building_history",
			Severity: domain.PulseInsightTip,
			Title:    pulseCopy(lang, "building_title"),
			Body:     pulseCopy(lang, "building_body"),
		})
	}

	if input.Stats.LatePayments > 0 && input.Stats.OnTimeRate > 0 && input.Stats.OnTimeRate < 80 {
		insights = append(insights, domain.PulseInsight{
			ID:       "late_pattern",
			Severity: domain.PulseInsightTip,
			Title:    pulseCopy(lang, "late_pattern_title"),
			Body:     pulseCopyf(lang, "late_pattern_body", int(math.Round(input.Stats.OnTimeRate))),
		})
	}

	if input.ScoreLabel == domain.PulseScoreExcellent && input.Stats.TotalPayments >= 3 {
		insights = append(insights, domain.PulseInsight{
			ID:       "excellent",
			Severity: domain.PulseInsightPositive,
			Title:    pulseCopy(lang, "excellent_title"),
			Body:     pulseCopyf(lang, "excellent_body", input.Score),
		})
	}

	optimalCards := cardsWithStatus(input.DashboardItems, domain.CardStatusOptimalDay)
	hasUrgency := len(overdueCards) > 0 || len(cardsWithStatus(input.DashboardItems, domain.CardStatusUrgent)) > 0
	if len(optimalCards) > 0 && !hasUrgency && len(insights) < 4 {
		insights = append(insights, domain.PulseInsight{
			ID:       "optimal_window",
			Severity: domain.PulseInsightTip,
			Title:    pulseCopy(lang, "optimal_title"),
			Body:     pulseCopyf(lang, "optimal_body", formatCardNames(optimalCards)),
		})
	}

	if len(insights) > 4 {
		insights = insights[:4]
	}
	return insights
}

func cardsWithStatus(items []domain.DashboardItem, status domain.CardStatusValue) []domain.Card {
	cards := make([]domain.Card, 0)
	for _, item := range items {
		if item.Status.Status == status {
			cards = append(cards, item.Card)
		}
	}
	return cards
}

func salaryConflictCards(
	cards []domain.Card,
	ownersByID map[uuid.UUID]domain.Owner,
	now time.Time,
	loc *time.Location,
) []domain.Card {
	conflicts := make([]domain.Card, 0)
	refDate := truncateToDateInLoc(now, loc)

	for _, card := range cards {
		if !card.IsActive {
			continue
		}
		owner, ok := ownersByID[card.OwnerID]
		if !ok || owner.SalaryDay == nil || *owner.SalaryDay <= 0 {
			continue
		}

		due := NextPaymentDueDate(refDate, card.PaymentDueDay, loc)
		salary := NextSalaryDate(refDate, *owner.SalaryDay, loc)
		if due.Before(salary) {
			conflicts = append(conflicts, card)
		}
	}
	return conflicts
}

func formatCardNames(cards []domain.Card) string {
	names := make([]string, 0, len(cards))
	for _, card := range cards {
		names = append(names, formatCardLabel(card))
	}
	switch len(names) {
	case 0:
		return ""
	case 1:
		return names[0]
	case 2:
		return names[0] + " · " + names[1]
	default:
		return strings.Join(names[:2], " · ") + fmt.Sprintf(" +%d", len(names)-2)
	}
}

func pulseCopy(lang, key string) string {
	messages := pulseMessages()
	byKey, ok := messages[key]
	if !ok {
		return key
	}
	if msg, ok := byKey[lang]; ok {
		return msg
	}
	return byKey["en"]
}

func pulseCopyf(lang, key string, args ...any) string {
	return fmt.Sprintf(pulseCopy(lang, key), args...)
}

func pulseMessages() map[string]map[string]string {
	return map[string]map[string]string{
		"overdue_title": {
			"en": "Payments need attention",
			"es": "Pagos que necesitan atención",
		},
		"overdue_body": {
			"en": "Clear %s first — overdue balances hurt your Pulse and raise interest risk.",
			"es": "Prioriza %s: lo vencido baja tu Pulse y aumenta el riesgo de intereses.",
		},
		"salary_conflict_title": {
			"en": "Due before payday",
			"es": "Vencen antes del salario",
		},
		"salary_conflict_body": {
			"en": "%s is due before your next salary. Plan cash aside or shift spend to a better-aligned card.",
			"es": "%s vence antes de tu próximo salario. Reserva efectivo o gasta con una tarjeta mejor alineada.",
		},
		"streak_title": {
			"en": "On-time streak",
			"es": "Racha al día",
		},
		"streak_body": {
			"en": "You've marked %d payments on time in a row. That history only lives in Waloop.",
			"es": "Llevas %d pagos al día seguidos. Ese historial solo existe en Waloop.",
		},
		"building_title": {
			"en": "Your Pulse is waking up",
			"es": "Tu Pulse está despertando",
		},
		"building_body": {
			"en": "Mark each cycle as paid. Your score, streak, and insights get sharper only with history saved here.",
			"es": "Marca cada ciclo como pagado. Tu score, racha e insights se vuelven más precisos solo con el historial guardado aquí.",
		},
		"late_pattern_title": {
			"en": "Room to pay earlier",
			"es": "Espacio para pagar antes",
		},
		"late_pattern_body": {
			"en": "Your on-time rate is %d%%. Paying a few days before due date protects your Pulse.",
			"es": "Tu tasa a tiempo es %d%%. Pagar unos días antes del vencimiento protege tu Pulse.",
		},
		"excellent_title": {
			"en": "Excellent payment health",
			"es": "Salud de pagos excelente",
		},
		"excellent_body": {
			"en": "Pulse %d — built from your real payment history on Waloop.",
			"es": "Pulse %d — construido con tu historial real de pagos en Waloop.",
		},
		"optimal_title": {
			"en": "Buy window open",
			"es": "Ventana de compra abierta",
		},
		"optimal_body": {
			"en": "Best financing days are open for %s.",
			"es": "Los mejores días de financiación están abiertos en %s.",
		},
	}
}

func paymentEventsFromRecords(records []repository.PaymentWithCardRecord, loc *time.Location) []pulsePaymentEvent {
	events := make([]pulsePaymentEvent, 0, len(records))
	for _, record := range records {
		due := PaymentDueForCycleEnd(record.CycleEnd, record.BillingCycleDay, record.PaymentDueDay, loc)
		paidDate := truncateToDateInLoc(record.PaidAt, loc)
		dueDate := truncateToDateInLoc(due, loc)
		events = append(events, pulsePaymentEvent{
			CardID:   record.CardID,
			CycleEnd: record.CycleEnd,
			PaidAt:   record.PaidAt,
			DueDate:  dueDate,
			OnTime:   !paidDate.After(dueDate),
			CardName: record.CardName,
			LastFour: record.LastFourDigits,
		})
	}
	return events
}
