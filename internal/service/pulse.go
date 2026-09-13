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
	return i18n.Lookup(byKey, lang)
}

func pulseCopyf(lang, key string, args ...any) string {
	return fmt.Sprintf(pulseCopy(lang, key), args...)
}

func pulseMessages() map[string]map[string]string {
	return map[string]map[string]string{
		"overdue_title": {
			"en": "Payments need attention",
			"es": "Pagos que necesitan atención",
			"fr": "Paiements à traiter",
			"de": "Zahlungen brauchen Aufmerksamkeit",
			"it": "Pagamenti da gestire",
			"pl": "Płatności wymagają uwagi",
			"pt": "Pagamentos que precisam de atenção",
			"ru": "Платежи требуют внимания",
			"tr": "Ödemeler ilgilenmeyi bekliyor",
			"uk": "Платежі потребують уваги",
			"zh": "付款需要关注",
			"ja": "支払いの確認が必要です",
		},
		"overdue_body": {
			"en": "Clear %s first — overdue balances hurt your Pulse and raise interest risk.",
			"es": "Prioriza %s: lo vencido baja tu Pulse y aumenta el riesgo de intereses.",
			"fr": "Règle d'abord %s : les retards baissent ton Pulse et augmentent le risque d'intérêts.",
			"de": "Begleiche zuerst %s — überfällige Salden senken deinen Pulse und erhöhen das Zinsrisiko.",
			"it": "Saldare prima %s: i ritardi abbassano il Pulse e aumentano il rischio di interessi.",
			"pl": "Najpierw ureguluj %s — zaległości obniżają Pulse i zwiększają ryzyko odsetek.",
			"pt": "Priorize %s: o atraso reduz seu Pulse e aumenta o risco de juros.",
			"ru": "Сначала закройте %s — просрочка снижает Pulse и повышает риск процентов.",
			"tr": "Önce %s öde: gecikmeler Pulse'unu düşürür ve faiz riskini artırır.",
			"uk": "Спочатку закрийте %s — прострочення знижує Pulse і підвищує ризик відсотків.",
			"zh": "先结清 %s：逾期会降低 Pulse，并增加利息风险。",
			"ja": "まず %s を清算しましょう。延滞は Pulse を下げ、利息リスクを高めます。",
		},
		"salary_conflict_title": {
			"en": "Due before payday",
			"es": "Vencen antes del salario",
			"fr": "Échéance avant le salaire",
			"de": "Fällig vor dem Gehalt",
			"it": "Scadono prima dello stipendio",
			"pl": "Termin przed wypłatą",
			"pt": "Vencem antes do salário",
			"ru": "Срок до зарплаты",
			"tr": "Maaştan önce vade",
			"uk": "Строк до зарплати",
			"zh": "发薪日前到期",
			"ja": "給料日前に支払日",
		},
		"salary_conflict_body": {
			"en": "%s is due before your next salary. Plan cash aside or shift spend to a better-aligned card.",
			"es": "%s vence antes de tu próximo salario. Reserva efectivo o gasta con una tarjeta mejor alineada.",
			"fr": "%s arrive à échéance avant ton prochain salaire. Mets de l'argent de côté ou dépense avec une carte mieux alignée.",
			"de": "%s ist vor deinem nächsten Gehalt fällig. Lege Geld zurück oder zahle mit einer besser passenden Karte.",
			"it": "%s scade prima del prossimo stipendio. Metti da parte i soldi o sposta le spese su una carta più allineata.",
			"pl": "%s jest wymagalna przed następną wypłatą. Odłóż gotówkę lub przenieś wydatki na lepiej dopasowaną kartę.",
			"pt": "%s vence antes do seu próximo salário. Separe dinheiro ou gaste com um cartão melhor alinhado.",
			"ru": "%s к оплате до следующей зарплаты. Отложите деньги или перенесите траты на более подходящую карту.",
			"tr": "%s bir sonraki maaşından önce vadesi geliyor. Nakit ayır veya harcamayı daha uyumlu bir karta kaydır.",
			"uk": "%s до сплати до наступної зарплати. Відкладіть гроші або перенесіть витрати на краще узгоджену картку.",
			"zh": "%s 会在下次发薪日前到期。请预留现金，或改用更匹配的卡片消费。",
			"ja": "%s は次の給料日より前が支払日です。現金を確保するか、より合うカードに支出を移しましょう。",
		},
		"streak_title": {
			"en": "On-time streak",
			"es": "Racha al día",
			"fr": "Série à temps",
			"de": "Pünktlichkeits-Serie",
			"it": "Serie di puntualità",
			"pl": "Seria na czas",
			"pt": "Sequência em dia",
			"ru": "Серия вовремя",
			"tr": "Zamanında ödeme serisi",
			"uk": "Серія вчасних платежів",
			"zh": "按时付款连胜",
			"ja": "期日内の連続記録",
		},
		"streak_body": {
			"en": "You've marked %d payments on time in a row. That history only lives in Waloop.",
			"es": "Llevas %d pagos al día seguidos. Ese historial solo existe en Waloop.",
			"fr": "Tu as marqué %d paiements à temps d'affilée. Cet historique n'existe que dans Waloop.",
			"de": "Du hast %d Zahlungen in Folge pünktlich markiert. Diese Historie gibt es nur in Waloop.",
			"it": "Hai segnato %d pagamenti puntuali di fila. Quella cronologia esiste solo in Waloop.",
			"pl": "Oznaczyłeś %d płatności na czas z rzędu. Ta historia istnieje tylko w Waloop.",
			"pt": "Você marcou %d pagamentos em dia seguidos. Esse histórico só existe no Waloop.",
			"ru": "Вы отметили %d платежей вовремя подряд. Эта история есть только в Waloop.",
			"tr": "Üst üste %d ödemeyi zamanında işaretledin. Bu geçmiş yalnızca Waloop'ta durur.",
			"uk": "Ви позначили %d платежів вчасно поспіль. Ця історія є лише у Waloop.",
			"zh": "你已连续按时标记 %d 笔付款。这段记录只存在于 Waloop。",
			"ja": "%d 件連続で期日内に支払い済みにしました。この履歴は Waloop にだけ残ります。",
		},
		"building_title": {
			"en": "Your Pulse is waking up",
			"es": "Tu Pulse está despertando",
			"fr": "Ton Pulse s'éveille",
			"de": "Dein Pulse erwacht",
			"it": "Il tuo Pulse si sta svegliando",
			"pl": "Twój Pulse się budzi",
			"pt": "Seu Pulse está despertando",
			"ru": "Ваш Pulse просыпается",
			"tr": "Pulse'un uyanıyor",
			"uk": "Ваш Pulse прокидається",
			"zh": "你的 Pulse 正在启动",
			"ja": "Pulse が動き始めています",
		},
		"building_body": {
			"en": "Mark each cycle as paid. Your score, streak, and insights get sharper only with history saved here.",
			"es": "Marca cada ciclo como pagado. Tu score, racha e insights se vuelven más precisos solo con el historial guardado aquí.",
			"fr": "Marque chaque cycle comme payé. Ton score, ta série et tes insights ne s'affinent qu'avec l'historique enregistré ici.",
			"de": "Markiere jeden Zyklus als bezahlt. Score, Serie und Hinweise werden nur mit der hier gespeicherten Historie genauer.",
			"it": "Segna ogni ciclo come pagato. Punteggio, serie e insight diventano più precisi solo con lo storico salvato qui.",
			"pl": "Oznacz każdy cykl jako opłacony. Wynik, seria i wskazówki stają się dokładniejsze tylko dzięki historii zapisanej tutaj.",
			"pt": "Marque cada ciclo como pago. Seu score, sequência e insights ficam mais precisos só com o histórico salvo aqui.",
			"ru": "Отмечайте каждый цикл как оплаченный. Оценка, серия и подсказки становятся точнее только с историей, сохранённой здесь.",
			"tr": "Her döngüyü ödendi olarak işaretle. Skorun, serin ve içgörülerin yalnızca burada kayıtlı geçmişle netleşir.",
			"uk": "Позначайте кожен цикл як сплачений. Оцінка, серія та підказки стають точнішими лише з історією, збереженою тут.",
			"zh": "将每个账期标记为已付。分数、连胜和洞察只有保存在这里的记录才会更准。",
			"ja": "各サイクルを支払い済みにしましょう。スコア、連続記録、ヒントは、ここに保存した履歴があってこそ精度が上がります。",
		},
		"late_pattern_title": {
			"en": "Room to pay earlier",
			"es": "Espacio para pagar antes",
			"fr": "De la marge pour payer plus tôt",
			"de": "Spielraum, früher zu zahlen",
			"it": "Margine per pagare prima",
			"pl": "Można płacić wcześniej",
			"pt": "Espaço para pagar antes",
			"ru": "Можно платить раньше",
			"tr": "Daha erken ödemek için alan var",
			"uk": "Можна платити раніше",
			"zh": "可以更早付款",
			"ja": "もっと早く支払う余地があります",
		},
		"late_pattern_body": {
			"en": "Your on-time rate is %d%%. Paying a few days before due date protects your Pulse.",
			"es": "Tu tasa a tiempo es %d%%. Pagar unos días antes del vencimiento protege tu Pulse.",
			"fr": "Ton taux à temps est de %d%%. Payer quelques jours avant l'échéance protège ton Pulse.",
			"de": "Deine Pünktlichkeitsquote liegt bei %d%%. Ein paar Tage vor Fälligkeit zu zahlen schützt deinen Pulse.",
			"it": "Il tuo tasso di puntualità è %d%%. Pagare qualche giorno prima della scadenza protegge il Pulse.",
			"pl": "Twój wskaźnik płatności na czas to %d%%. Zapłata kilka dni przed terminem chroni Pulse.",
			"pt": "Sua taxa em dia é %d%%. Pagar alguns dias antes do vencimento protege seu Pulse.",
			"ru": "Ваш процент платежей вовремя — %d%%. Оплата за несколько дней до срока защищает Pulse.",
			"tr": "Zamanında ödeme oranın %d%%. Vadeden birkaç gün önce ödemek Pulse'unu korur.",
			"uk": "Ваш відсоток вчасних платежів — %d%%. Оплата за кілька днів до строку захищає Pulse.",
			"zh": "你的按时付款率为 %d%%。在到期日前几天付款可以保护 Pulse。",
			"ja": "期日内の支払い率は %d%% です。支払日の数日前に払うと Pulse を守れます。",
		},
		"excellent_title": {
			"en": "Excellent payment health",
			"es": "Salud de pagos excelente",
			"fr": "Excellente santé des paiements",
			"de": "Ausgezeichnete Zahlungssundheit",
			"it": "Ottima salute dei pagamenti",
			"pl": "Doskonała kondycja płatności",
			"pt": "Excelente saúde dos pagamentos",
			"ru": "Отличное платёжное здоровье",
			"tr": "Mükemmel ödeme sağlığı",
			"uk": "Відмінне платіжне здоров'я",
			"zh": "付款状况出色",
			"ja": "支払いの状態は良好です",
		},
		"excellent_body": {
			"en": "Pulse %d — built from your real payment history on Waloop.",
			"es": "Pulse %d — construido con tu historial real de pagos en Waloop.",
			"fr": "Pulse %d — construit à partir de ton vrai historique de paiements dans Waloop.",
			"de": "Pulse %d — aus deiner echten Zahlungshistorie in Waloop.",
			"it": "Pulse %d — costruito dal tuo storico reale dei pagamenti su Waloop.",
			"pl": "Pulse %d — zbudowany z Twojej prawdziwej historii płatności w Waloop.",
			"pt": "Pulse %d — construído com seu histórico real de pagamentos no Waloop.",
			"ru": "Pulse %d — на основе вашей реальной истории платежей в Waloop.",
			"tr": "Pulse %d — Waloop'taki gerçek ödeme geçmişinden oluşur.",
			"uk": "Pulse %d — на основі вашої реальної історії платежів у Waloop.",
			"zh": "Pulse %d — 来自你在 Waloop 的真实付款记录。",
			"ja": "Pulse %d — Waloop に残した実際の支払い履歴から算出しています。",
		},
		"optimal_title": {
			"en": "Buy window open",
			"es": "Ventana de compra abierta",
			"fr": "Fenêtre d'achat ouverte",
			"de": "Kauffenster geöffnet",
			"it": "Finestra di acquisto aperta",
			"pl": "Okno zakupów otwarte",
			"pt": "Janela de compra aberta",
			"ru": "Окно покупок открыто",
			"tr": "Alışveriş penceresi açık",
			"uk": "Вікно покупок відкрите",
			"zh": "消费窗口已开启",
			"ja": "買い物ウィンドウが開いています",
		},
		"optimal_body": {
			"en": "Best financing days are open for %s.",
			"es": "Los mejores días de financiación están abiertos en %s.",
			"fr": "Les meilleurs jours de financement sont ouverts pour %s.",
			"de": "Die besten Finanzierungstage sind offen für %s.",
			"it": "I giorni migliori di finanziamento sono aperti per %s.",
			"pl": "Najlepsze dni finansowania są otwarte dla %s.",
			"pt": "Os melhores dias de financiamento estão abertos em %s.",
			"ru": "Лучшие дни финансирования открыты для %s.",
			"tr": "%s için en iyi finansman günleri açık.",
			"uk": "Найкращі дні фінансування відкриті для %s.",
			"zh": "%s 正处于最佳融资日。",
			"ja": "%s の最適な融資期間が開いています。",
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
