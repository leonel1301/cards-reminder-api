package i18n_test

import (
	"testing"

	notifi18n "github.com/leonelortega/cards-reminder-api/internal/notification/i18n"
)

func TestSoundForKind(t *testing.T) {
	cases := map[notifi18n.ReminderKind]string{
		notifi18n.ReminderKindOverdue:    notifi18n.SoundOverdue,
		notifi18n.ReminderKindUrgent:     notifi18n.SoundUrgent,
		notifi18n.ReminderKindDueSoon:    notifi18n.SoundDueSoon,
		notifi18n.ReminderKindOptimalDay: notifi18n.SoundOptimal,
	}
	for kind, want := range cases {
		if got := notifi18n.SoundForKind(kind); got != want {
			t.Fatalf("%s: got %q want %q", kind, got, want)
		}
	}
}

func TestBuildReminderNotification_setsSound(t *testing.T) {
	n := notifi18n.BuildReminderNotification(notifi18n.ReminderKindOptimalDay, nil, "en")
	if n.Sound != notifi18n.SoundOptimal {
		t.Fatalf("sound: got %q want %q", n.Sound, notifi18n.SoundOptimal)
	}
}

func TestCategoryForKind(t *testing.T) {
	if got := notifi18n.CategoryForKind(notifi18n.ReminderKindUrgent); got != notifi18n.CategoryUrgent {
		t.Fatalf("got %q want %q", got, notifi18n.CategoryUrgent)
	}
}

func TestBuildReminderNotification_setsCategory(t *testing.T) {
	n := notifi18n.BuildReminderNotification(notifi18n.ReminderKindOverdue, nil, "en")
	if n.Category != notifi18n.CategoryOverdue {
		t.Fatalf("category: got %q want %q", n.Category, notifi18n.CategoryOverdue)
	}
}
