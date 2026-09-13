package i18n_test

import (
	"testing"

	"github.com/leonelortega/cards-reminder-api/internal/i18n"
)

func TestParseAcceptLanguage(t *testing.T) {
	tests := []struct {
		header string
		want   string
	}{
		{"", "es"},
		{"es", "es"},
		{"en", "en"},
		{"en-US", "en"},
		{"en-US,en;q=0.9,es;q=0.8", "en"},
		{"es-AR,en;q=0.8", "es"},
		{"fr,de", "fr"},
		{"fr,en;q=0.5,es;q=0.4", "fr"},
		{"de-DE", "de"},
		{"zh-Hans,zh;q=0.9", "zh"},
		{"ja-JP,en;q=0.8", "ja"},
		{"pt-BR", "pt"},
		{"uk-UA", "uk"},
		{"xx,yy", "es"},
	}

	for _, tt := range tests {
		if got := i18n.ParseAcceptLanguage(tt.header); got != tt.want {
			t.Errorf("ParseAcceptLanguage(%q) = %q, want %q", tt.header, got, tt.want)
		}
	}
}

func TestFailedToGetPaymentCountMessages(t *testing.T) {
	if got := i18n.Error("en", i18n.ErrFailedToGetPaymentCount); got != "failed to get payment count" {
		t.Errorf("en = %q", got)
	}
	if got := i18n.Error("es", i18n.ErrFailedToGetPaymentCount); got != "no se pudo obtener el conteo de pagos" {
		t.Errorf("es = %q", got)
	}
}

func TestNoPaymentToUndoMessages(t *testing.T) {
	if got := i18n.Error("en", i18n.ErrNoPaymentToUndo); got != "there is no payment to undo" {
		t.Errorf("en = %q", got)
	}
	if got := i18n.Error("es", i18n.ErrNoPaymentToUndo); got != "no hay un pago para deshacer" {
		t.Errorf("es = %q", got)
	}
	if got := i18n.Error("ja", i18n.ErrNoPaymentToUndo); got != "取り消せる支払いはありません" {
		t.Errorf("ja = %q", got)
	}
}

func TestLessonProgressMessages(t *testing.T) {
	if got := i18n.Error("en", i18n.ErrFailedToListLessons); got != "failed to list completed lessons" {
		t.Errorf("list en = %q", got)
	}
	if got := i18n.Error("es", i18n.ErrFailedToMarkLesson); got != "no se pudo marcar la lección como completada" {
		t.Errorf("mark es = %q", got)
	}
}

func TestContractAnalyzeLimitMessages(t *testing.T) {
	if got := i18n.Error("en", i18n.ErrContractAnalyzeLimitReached); got != "beta limit reached: you can analyze up to 5 contracts" {
		t.Errorf("en = %q", got)
	}
	if got := i18n.Error("es", i18n.ErrContractAnalyzeLimitReached); got != "límite beta alcanzado: puedes analizar hasta 5 contratos" {
		t.Errorf("es = %q", got)
	}
}

func TestErrorMessagesNewLanguages(t *testing.T) {
	if got := i18n.Error("fr", i18n.ErrCardNotFound); got != "carte introuvable" {
		t.Errorf("fr = %q", got)
	}
	if got := i18n.Error("ja", i18n.ErrCardNotFound); got != "カードが見つかりません" {
		t.Errorf("ja = %q", got)
	}
	if got := i18n.Error("zh-Hans", i18n.ErrFailedToBuildPulse); got != "无法生成 Pulse" {
		t.Errorf("zh = %q", got)
	}
	if got := i18n.TestNotificationBody("de"); got != "Testbenachrichtigung" {
		t.Errorf("de test body = %q", got)
	}
}

func TestNormalizeLanguage(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"", "es"},
		{"EN", "en"},
		{"en-US", "en"},
		{"es-AR", "es"},
		{"fr", "fr"},
		{"de-DE", "de"},
		{"zh-Hans", "zh"},
		{"ja", "ja"},
		{"pt-BR", "pt"},
		{"xx", "es"},
	}

	for _, tt := range tests {
		if got := i18n.NormalizeLanguage(tt.input); got != tt.want {
			t.Errorf("NormalizeLanguage(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}
