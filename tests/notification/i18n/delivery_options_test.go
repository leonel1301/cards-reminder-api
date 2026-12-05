package i18n_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/leonelortega/cards-reminder-api/internal/domain"
	ni18n "github.com/leonelortega/cards-reminder-api/internal/notification/i18n"
)

func ownedCardReminder() []ni18n.CardReminder {
	ownerID := uuid.New()
	owner := domain.Owner{ID: ownerID, Name: "María", IsSelf: false}
	return []ni18n.CardReminder{{
		Card: domain.Card{
			ID:             uuid.New(),
			OwnerID:        ownerID,
			Name:           "Visa",
			LastFourDigits: "4532",
		},
		Status: domain.CardStatusInfo{DaysOverdue: 2},
		Owner:  &owner,
	}}
}

func TestHideDetails_dropsCardAndFamilyFromLockScreen(t *testing.T) {
	n := ni18n.BuildReminderNotificationFor(ni18n.ReminderKindOverdue, ownedCardReminder(), "es",
		ni18n.DeliveryOptions{HideDetails: true})

	for _, leak := range []string{"Visa", "4532", "María"} {
		if strings.Contains(n.Title, leak) || strings.Contains(n.Body, leak) {
			t.Fatalf("%q leaked: title=%q body=%q", leak, n.Title, n.Body)
		}
	}
	if _, ok := n.Data["owner_name"]; ok {
		t.Fatalf("owner_name must not be sent when details are hidden")
	}
	if n.Data["card_id"] == "" {
		t.Fatalf("card_id is still needed for the Mark paid action")
	}
	if n.Body != "Abre Waloop para ver los detalles." {
		t.Fatalf("unexpected body: %q", n.Body)
	}
}

func TestHideDetails_offKeepsDetails(t *testing.T) {
	n := ni18n.BuildReminderNotificationFor(ni18n.ReminderKindOverdue, ownedCardReminder(), "es", ni18n.DeliveryOptions{})
	if !strings.Contains(n.Body, "4532") {
		t.Fatalf("expected card details, got %q", n.Body)
	}
}

func TestSoundStyles(t *testing.T) {
	cases := []struct {
		style string
		kind  ni18n.ReminderKind
		want  string
	}{
		{"", ni18n.ReminderKindOverdue, ni18n.SoundOverdue},
		{domain.SoundStyleWaloop, ni18n.ReminderKindDueSoon, ni18n.SoundDueSoon},
		{domain.SoundStyleSingle, ni18n.ReminderKindOverdue, ni18n.SoundBrand},
		{domain.SoundStyleSystem, ni18n.ReminderKindUrgent, "default"},
	}
	for _, c := range cases {
		n := ni18n.BuildReminderNotificationFor(c.kind, nil, "en", ni18n.DeliveryOptions{SoundStyle: c.style})
		if n.Sound != c.want {
			t.Fatalf("style %q kind %s: got %q want %q", c.style, c.kind, n.Sound, c.want)
		}
	}
}

func TestInterruptionLevel(t *testing.T) {
	timeSensitive := map[ni18n.ReminderKind]bool{
		ni18n.ReminderKindOverdue:    true,
		ni18n.ReminderKindUrgent:     true,
		ni18n.ReminderKindDueSoon:    false,
		ni18n.ReminderKindOptimalDay: false,
	}
	for kind, want := range timeSensitive {
		n := ni18n.BuildReminderNotification(kind, nil, "en")
		if got := n.InterruptionLevel == ni18n.InterruptionTimeSensitive; got != want {
			t.Fatalf("%s: time-sensitive=%v want %v", kind, got, want)
		}
		if n.ThreadID != ni18n.ThreadReminders {
			t.Fatalf("%s: thread id %q", kind, n.ThreadID)
		}
	}
}
