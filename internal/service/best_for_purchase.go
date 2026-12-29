package service

import (
	"fmt"
	"time"

	"github.com/leonelortega/cards-reminder-api/internal/domain"
	"github.com/leonelortega/cards-reminder-api/internal/i18n"
)

type purchaseCandidate struct {
	Card             domain.Card
	Status           domain.CardStatusInfo
	NewPurchaseDue   time.Time
	FinancingDays    int
	SalaryDay        *int
	AlignsWithSalary bool
}

func RecommendBestForPurchase(
	candidates []purchaseCandidate,
	now time.Time,
	loc *time.Location,
	language string,
) *domain.BestForPurchaseRecommendation {
	if len(candidates) == 0 {
		return nil
	}

	refDate := truncateToDateInLoc(now, loc)
	best := candidates[0]
	bestScore := scorePurchaseCandidate(best, refDate, loc)

	for _, candidate := range candidates[1:] {
		if candidateScore := scorePurchaseCandidate(candidate, refDate, loc); candidateScore > bestScore {
			best = candidate
			bestScore = candidateScore
		}
	}

	return &domain.BestForPurchaseRecommendation{
		CardID: best.Card.ID,
		Why:    buildBestForPurchaseWhy(best, refDate, loc, language),
	}
}

func scorePurchaseCandidate(candidate purchaseCandidate, refDate time.Time, loc *time.Location) int {
	score := candidate.FinancingDays * 100

	if candidate.SalaryDay != nil && *candidate.SalaryDay > 0 {
		if candidate.AlignsWithSalary {
			score += 10000
		} else {
			score -= 100000
		}
	}

	if candidate.Status.IsPaidThisCycle {
		score += 500
	}

	return score
}

func buildPurchaseCandidate(
	card domain.Card,
	status domain.CardStatusInfo,
	now time.Time,
	salaryDay *int,
	loc *time.Location,
) purchaseCandidate {
	currentCycle := ComputeBillingCycle(now, card.BillingCycleDay, card.PaymentDueDay, loc)
	refDate := truncateToDateInLoc(now, loc)
	newPurchaseDue := truncateToDateInLoc(currentCycle.PaymentDue, loc)
	financingDays := daysBetween(refDate, newPurchaseDue)

	candidate := purchaseCandidate{
		Card:           card,
		Status:         status,
		NewPurchaseDue: newPurchaseDue,
		FinancingDays:  financingDays,
		SalaryDay:      salaryDay,
	}

	if salaryDay != nil && *salaryDay > 0 {
		nextSalary := NextSalaryDate(refDate, *salaryDay, loc)
		candidate.AlignsWithSalary = newPurchaseDue.After(nextSalary)
	} else {
		candidate.AlignsWithSalary = true
	}

	return candidate
}

func NextSalaryDate(ref time.Time, salaryDay int, loc *time.Location) time.Time {
	refDate := truncateToDateInLoc(ref, loc)
	year, month, _ := refDate.Date()
	candidate := clampDayInLoc(year, month, salaryDay, loc)
	if !refDate.After(candidate) {
		return candidate
	}

	nextYear, nextMonth := addMonths(year, month, 1)
	return clampDayInLoc(nextYear, nextMonth, salaryDay, loc)
}

type purchaseWhyCopy struct {
	base         string
	salaryAfter  string
	salaryBefore string
	pending      string
}

var purchaseWhyByLang = map[string]purchaseWhyCopy{
	"en": {
		base:         "%s gives you %d financing days: a purchase today is due on %s.",
		salaryAfter:  " Payment falls after your salary on %s.",
		salaryBefore: " Note: payment falls before your salary on %s.",
		pending:      " You still have a pending payment on %s from the previous cycle; a new purchase does not replace it.",
	},
	"es": {
		base:         "%s te ofrece %d días de financiación: una compra hoy vence el %s.",
		salaryAfter:  " El vencimiento queda después de tu salario del %s.",
		salaryBefore: " Atención: el vencimiento queda antes de tu salario del %s.",
		pending:      " Sin embargo, tienes un pago pendiente el %s del ciclo anterior; una nueva compra no lo sustituye.",
	},
	"fr": {
		base:         "%s t'offre %d jours de financement : un achat aujourd'hui arrive à échéance le %s.",
		salaryAfter:  " L'échéance tombe après ton salaire du %s.",
		salaryBefore: " Attention : l'échéance tombe avant ton salaire du %s.",
		pending:      " Tu as encore un paiement en attente le %s du cycle précédent ; un nouvel achat ne le remplace pas.",
	},
	"de": {
		base:         "%s gibt dir %d Finanzierungstage: ein Kauf heute ist am %s fällig.",
		salaryAfter:  " Die Fälligkeit liegt nach deinem Gehalt am %s.",
		salaryBefore: " Achtung: Die Fälligkeit liegt vor deinem Gehalt am %s.",
		pending:      " Du hast noch eine offene Zahlung am %s aus dem vorherigen Zyklus; ein neuer Kauf ersetzt sie nicht.",
	},
	"it": {
		base:         "%s ti offre %d giorni di finanziamento: un acquisto oggi scade il %s.",
		salaryAfter:  " La scadenza cade dopo lo stipendio del %s.",
		salaryBefore: " Attenzione: la scadenza cade prima dello stipendio del %s.",
		pending:      " Hai ancora un pagamento in sospeso il %s del ciclo precedente; un nuovo acquisto non lo sostituisce.",
	},
	"pl": {
		base:         "%s daje Ci %d dni finansowania: zakup dziś jest wymagalny %s.",
		salaryAfter:  " Termin przypada po wypłacie z %s.",
		salaryBefore: " Uwaga: termin przypada przed wypłatą z %s.",
		pending:      " Masz jeszcze oczekującą płatność %s z poprzedniego cyklu; nowy zakup jej nie zastępuje.",
	},
	"pt": {
		base:         "%s oferece %d dias de financiamento: uma compra hoje vence em %s.",
		salaryAfter:  " O vencimento fica depois do seu salário de %s.",
		salaryBefore: " Atenção: o vencimento fica antes do seu salário de %s.",
		pending:      " Você ainda tem um pagamento pendente em %s do ciclo anterior; uma nova compra não o substitui.",
	},
	"ru": {
		base:         "%s даёт %d дней финансирования: покупка сегодня к оплате %s.",
		salaryAfter:  " Срок наступает после зарплаты %s.",
		salaryBefore: " Внимание: срок наступает до зарплаты %s.",
		pending:      " У вас ещё есть невыплаченный платёж %s за предыдущий цикл; новая покупка его не заменяет.",
	},
	"tr": {
		base:         "%s sana %d gün finansman sağlar: bugünkü bir alışverişin vadesi %s.",
		salaryAfter:  " Vade, %s tarihli maaşından sonraya denk gelir.",
		salaryBefore: " Dikkat: vade, %s tarihli maaşından önceye denk gelir.",
		pending:      " Önceki döngüden %s tarihinde bekleyen bir ödemen var; yeni bir alışveriş onun yerine geçmez.",
	},
	"uk": {
		base:         "%s дає %d днів фінансування: покупка сьогодні до сплати %s.",
		salaryAfter:  " Строк настає після зарплати %s.",
		salaryBefore: " Увага: строк настає до зарплати %s.",
		pending:      " У вас ще є несплачений платіж %s за попередній цикл; нова покупка його не замінює.",
	},
	"zh": {
		base:         "%s 可提供 %d 天融资期：今天的消费将于 %s 到期。",
		salaryAfter:  " 到期日在你 %s 的发薪日之后。",
		salaryBefore: " 注意：到期日在你 %s 的发薪日之前。",
		pending:      " 你在上一账期仍有 %s 的待付款；新消费不能替代它。",
	},
	"ja": {
		base:         "%s なら %d 日の支払い猶予があります。今日の買い物の支払日は %s です。",
		salaryAfter:  " 支払日は %s の給料日の後です。",
		salaryBefore: " 注意：支払日は %s の給料日より前です。",
		pending:      " 前のサイクルで %s に未払いがあります。新しい買い物では代替できません。",
	},
}

func buildBestForPurchaseWhy(candidate purchaseCandidate, refDate time.Time, loc *time.Location, language string) string {
	lang := i18n.NormalizeLanguage(language)
	copy, ok := purchaseWhyByLang[lang]
	if !ok {
		copy = purchaseWhyByLang["es"]
	}
	cardLabel := formatCardLabel(candidate.Card)
	dueDate := formatRecommendationDate(candidate.NewPurchaseDue, loc)

	why := fmt.Sprintf(copy.base, cardLabel, candidate.FinancingDays, dueDate)

	if candidate.SalaryDay != nil && *candidate.SalaryDay > 0 {
		nextSalary := NextSalaryDate(refDate, *candidate.SalaryDay, loc)
		salaryDate := formatRecommendationDate(nextSalary, loc)
		if candidate.AlignsWithSalary {
			why += fmt.Sprintf(copy.salaryAfter, salaryDate)
		} else {
			why += fmt.Sprintf(copy.salaryBefore, salaryDate)
		}
	}

	// Once the previous cycle is paid, the status already points to the current
	// cycle, which is the same payment a purchase today falls into. Only an
	// earlier due date is a debt from the previous cycle.
	pendingDue := truncateToDateInLoc(candidate.Status.PaymentDueDate, loc)
	if !candidate.Status.IsPaidThisCycle && pendingDue.Before(candidate.NewPurchaseDue) {
		why += fmt.Sprintf(copy.pending, formatRecommendationDate(pendingDue, loc))
	}

	return why
}

func formatCardLabel(card domain.Card) string {
	if card.LastFourDigits != "" {
		return fmt.Sprintf("%s •••• %s", card.Name, card.LastFourDigits)
	}
	return card.Name
}

func formatRecommendationDate(date time.Time, loc *time.Location) string {
	return date.In(loc).Format("02/01/2006")
}
