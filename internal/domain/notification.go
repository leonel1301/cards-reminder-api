package domain

type PushNotification struct {
	Title    string
	Body     string
	Sound    string
	Category string
	// InterruptionLevel is the APNs interruption-level ("time-sensitive" lets
	// overdue/urgent reminders break through Focus). Empty means "active".
	InterruptionLevel string
	// ThreadID groups reminder pushes together in Notification Center.
	ThreadID string
	Data     map[string]string
}

type PushSendResult struct {
	SuccessCount  int      `json:"success_count"`
	FailureCount  int      `json:"failure_count"`
	InvalidTokens []string `json:"invalid_tokens,omitempty"`
}
