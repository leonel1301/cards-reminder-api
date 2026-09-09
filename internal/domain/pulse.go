package domain

import "github.com/google/uuid"

type PulseScoreLabel string

const (
	PulseScoreBuilding   PulseScoreLabel = "building"
	PulseScoreDeveloping PulseScoreLabel = "developing"
	PulseScoreSolid      PulseScoreLabel = "solid"
	PulseScoreExcellent  PulseScoreLabel = "excellent"
)

type PulseInsightSeverity string

const (
	PulseInsightPositive  PulseInsightSeverity = "positive"
	PulseInsightAttention PulseInsightSeverity = "attention"
	PulseInsightTip       PulseInsightSeverity = "tip"
)

type PulseStats struct {
	TotalPayments   int     `json:"total_payments"`
	OnTimePayments  int     `json:"on_time_payments"`
	LatePayments    int     `json:"late_payments"`
	OnTimeRate      float64 `json:"on_time_rate"`
	CurrentStreak   int     `json:"current_streak"`
	BestStreak      int     `json:"best_streak"`
	ActiveCards     int     `json:"active_cards"`
	HistoryMonths   int     `json:"history_months"`
}

type PulseInsight struct {
	ID       string               `json:"id"`
	Severity PulseInsightSeverity `json:"severity"`
	Title    string               `json:"title"`
	Body     string               `json:"body"`
	CardID   *uuid.UUID           `json:"card_id,omitempty"`
}

type PulseResponse struct {
	Score      int             `json:"score"`
	ScoreLabel PulseScoreLabel `json:"score_label"`
	Stats      PulseStats      `json:"stats"`
	Insights   []PulseInsight  `json:"insights"`
}
