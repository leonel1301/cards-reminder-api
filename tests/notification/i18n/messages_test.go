package i18n_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/leonelortega/cards-reminder-api/internal/domain"
	ni18n "github.com/leonelortega/cards-reminder-api/internal/notification/i18n"
)

func TestBuildReminderNotification_urgentDueTodayEnglish(t *testing.T) {
	card := domain.Card{
		ID:             uuid.New(),
		Name:           "Visa",
		LastFourDigits: "4532",
	}

	notification := ni18n.BuildReminderNotification(ni18n.ReminderKindUrgent, []ni18n.CardReminder{
		{
			Card:   card,
			Status: domain.CardStatusInfo{DaysUntilPayment: 0},
		},
	}, "en")

	if notification.Body != "Visa •••• 4532 is due today." {
		t.Fatalf("unexpected body: %s", notification.Body)
	}
}

func TestBuildReminderNotification_urgentDueTodaySpanish(t *testing.T) {
	card := domain.Card{
		ID:             uuid.New(),
		Name:           "Visa",
		LastFourDigits: "4532",
	}

	notification := ni18n.BuildReminderNotification(ni18n.ReminderKindUrgent, []ni18n.CardReminder{
		{
			Card:   card,
			Status: domain.CardStatusInfo{DaysUntilPayment: 0},
		},
	}, "es")

	if notification.Body != "Visa •••• 4532 vence hoy." {
		t.Fatalf("unexpected body: %s", notification.Body)
	}
}

func TestBuildReminderNotification_urgentSpanish(t *testing.T) {
	card := domain.Card{
		ID:             uuid.New(),
		Name:           "Visa Banco X",
		LastFourDigits: "4532",
	}

	notification := ni18n.BuildReminderNotification(ni18n.ReminderKindUrgent, []ni18n.CardReminder{
		{
			Card: card,
			Status: domain.CardStatusInfo{
				DaysUntilPayment: 1,
			},
		},
	}, "es")

	if notification.Title != "Pago urgente" {
		t.Fatalf("unexpected title: %s", notification.Title)
	}
	if notification.Data["kind"] != "urgent" {
		t.Fatalf("unexpected kind: %s", notification.Data["kind"])
	}
}

func TestBuildReminderNotification_dueSoonEnglish(t *testing.T) {
	card := domain.Card{
		ID:             uuid.New(),
		Name:           "Amex",
		LastFourDigits: "9911",
	}

	notification := ni18n.BuildReminderNotification(ni18n.ReminderKindDueSoon, []ni18n.CardReminder{
		{
			Card: card,
			Status: domain.CardStatusInfo{
				DaysUntilPayment: 5,
			},
		},
	}, "en-US")

	if notification.Title != "Upcoming payment" {
		t.Fatalf("unexpected title: %s", notification.Title)
	}
}

func TestBuildReminderNotification_frenchAndJapanese(t *testing.T) {
	card := domain.Card{
		ID:             uuid.New(),
		Name:           "Visa",
		LastFourDigits: "4532",
	}

	french := ni18n.BuildReminderNotification(ni18n.ReminderKindUrgent, []ni18n.CardReminder{
		{Card: card, Status: domain.CardStatusInfo{DaysUntilPayment: 0}},
	}, "fr")
	if french.Title != "Paiement urgent" {
		t.Fatalf("unexpected fr title: %s", french.Title)
	}
	if french.Body != "Visa •••• 4532 arrive à échéance aujourd'hui." {
		t.Fatalf("unexpected fr body: %s", french.Body)
	}

	japanese := ni18n.BuildReminderNotification(ni18n.ReminderKindDueSoon, []ni18n.CardReminder{
		{Card: card, Status: domain.CardStatusInfo{DaysUntilPayment: 5}},
	}, "ja")
	if japanese.Title != "近日の支払い" {
		t.Fatalf("unexpected ja title: %s", japanese.Title)
	}
}

func TestBuildReminderNotification_includesOwnerName(t *testing.T) {
	ownerID := uuid.New()
	card := domain.Card{
		ID:             uuid.New(),
		OwnerID:        ownerID,
		Name:           "Visa",
		LastFourDigits: "4532",
	}
	owner := domain.Owner{
		ID:     ownerID,
		Name:   "María",
		IsSelf: false,
	}

	notification := ni18n.BuildReminderNotification(ni18n.ReminderKindUrgent, []ni18n.CardReminder{
		{
			Card:   card,
			Status: domain.CardStatusInfo{DaysUntilPayment: 1},
			Owner:  &owner,
		},
	}, "es")

	if !strings.Contains(notification.Body, "Visa de María") {
		t.Fatalf("expected owner in body, got: %s", notification.Body)
	}
	if notification.Data["owner_name"] != "María" {
		t.Fatalf("expected owner_name in data, got: %s", notification.Data["owner_name"])
	}
}

func TestBuildReminderNotification_overdueIncludesOwner(t *testing.T) {
	ownerID := uuid.New()
	card := domain.Card{
		ID:             uuid.New(),
		OwnerID:        ownerID,
		Name:           "Visa",
		LastFourDigits: "4532",
	}
	owner := domain.Owner{
		ID:     ownerID,
		Name:   "María",
		IsSelf: false,
	}

	notification := ni18n.BuildReminderNotification(ni18n.ReminderKindOverdue, []ni18n.CardReminder{
		{
			Card:   card,
			Status: domain.CardStatusInfo{DaysOverdue: 5},
			Owner:  &owner,
		},
	}, "es")

	if !strings.Contains(notification.Body, "Visa de María") {
		t.Fatalf("expected owner in overdue body, got: %s", notification.Body)
	}
	if notification.Data["kind"] != "overdue" {
		t.Fatalf("unexpected kind: %s", notification.Data["kind"])
	}
}

func TestBuildReminderNotification_selfOwnerOmitsOwnerName(t *testing.T) {
	ownerID := uuid.New()
	card := domain.Card{
		ID:             uuid.New(),
		OwnerID:        ownerID,
		Name:           "Visa",
		LastFourDigits: "4532",
	}
	owner := domain.Owner{
		ID:     ownerID,
		Name:   "Yo",
		IsSelf: true,
	}

	notification := ni18n.BuildReminderNotification(ni18n.ReminderKindDueSoon, []ni18n.CardReminder{
		{
			Card:   card,
			Status: domain.CardStatusInfo{DaysUntilPayment: 4},
			Owner:  &owner,
		},
	}, "es")

	if strings.Contains(notification.Body, " de Yo") {
		t.Fatalf("self owner should not appear in body: %s", notification.Body)
	}
	if _, ok := notification.Data["owner_name"]; ok {
		t.Fatalf("owner_name should not be set for self owner")
	}
}
