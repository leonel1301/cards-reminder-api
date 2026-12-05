package domain

import (
	"time"

	"github.com/google/uuid"
)

type DeviceToken struct {
	ID           uuid.UUID `json:"id"`
	UserID       uuid.UUID `json:"user_id"`
	FCMToken     string    `json:"fcm_token"`
	Platform     string    `json:"platform"`
	Language     string    `json:"language"`
	Timezone     string    `json:"timezone"`
	ReminderHour int       `json:"reminder_hour"`
	SoundStyle   string    `json:"sound_style"`
	HideDetails  bool      `json:"hide_details"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type RegisterDeviceInput struct {
	FCMToken     string
	Platform     string
	Language     string
	Timezone     string
	ReminderHour *int
	// SoundStyle and HideDetails are optional: nil keeps the stored value
	// (older app builds do not send them).
	SoundStyle  *string
	HideDetails *bool
}

// Sound styles a device can pick for its reminder pushes.
const (
	SoundStyleWaloop = "waloop" // a distinct Waloop tone per reminder kind (default)
	SoundStyleSingle = "single" // one Waloop tone for every reminder
	SoundStyleSystem = "system" // the iOS default sound
)
