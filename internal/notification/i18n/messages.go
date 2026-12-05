package i18n

import (
	"fmt"
	"strings"

	"github.com/leonelortega/cards-reminder-api/internal/domain"
	"github.com/leonelortega/cards-reminder-api/internal/i18n"
)

type ReminderKind string

const (
	ReminderKindOverdue    ReminderKind = "overdue"
	ReminderKindUrgent     ReminderKind = "urgent"
	ReminderKindDueSoon    ReminderKind = "due_soon"
	ReminderKindOptimalDay ReminderKind = "optimal_day"
)

// Custom sounds must match filenames bundled in the iOS app (Resources/Sounds/*.caf).
const (
	SoundOverdue = "waloop_overdue.caf"
	SoundUrgent  = "waloop_urgent.caf"
	SoundDueSoon = "waloop_due_soon.caf"
	SoundOptimal = "waloop_optimal.caf"
	SoundPaid    = "waloop_paid.caf"
	SoundBrand   = "waloop_brand.caf"
)

// Notification categories must match UNNotificationCategory identifiers on iOS.
const (
	CategoryOverdue    = "waloop_overdue"
	CategoryUrgent     = "waloop_urgent"
	CategoryDueSoon    = "waloop_due_soon"
	CategoryOptimalDay = "waloop_optimal_day"
	CategoryBrand      = "waloop_brand"
)

func CategoryForKind(kind ReminderKind) string {
	switch kind {
	case ReminderKindOverdue:
		return CategoryOverdue
	case ReminderKindUrgent:
		return CategoryUrgent
	case ReminderKindDueSoon:
		return CategoryDueSoon
	case ReminderKindOptimalDay:
		return CategoryOptimalDay
	default:
		return CategoryBrand
	}
}

// InterruptionLevelForKind makes overdue and urgent reminders time-sensitive so
// they break through Focus modes. Requires the time-sensitive entitlement on iOS.
func InterruptionLevelForKind(kind ReminderKind) string {
	switch kind {
	case ReminderKindOverdue, ReminderKindUrgent:
		return InterruptionTimeSensitive
	default:
		return ""
	}
}

const (
	InterruptionTimeSensitive = "time-sensitive"
	// ThreadReminders groups all reminder pushes in Notification Center.
	ThreadReminders = "waloop_reminders"
)

// SoundFor picks the APNs sound for a reminder given the device's sound style.
func SoundFor(kind ReminderKind, soundStyle string) string {
	switch soundStyle {
	case domain.SoundStyleSystem:
		return "default"
	case domain.SoundStyleSingle:
		return SoundBrand
	default:
		return SoundForKind(kind)
	}
}

func SoundForKind(kind ReminderKind) string {
	switch kind {
	case ReminderKindOverdue:
		return SoundOverdue
	case ReminderKindUrgent:
		return SoundUrgent
	case ReminderKindDueSoon:
		return SoundDueSoon
	case ReminderKindOptimalDay:
		return SoundOptimal
	default:
		return SoundBrand
	}
}

type CardReminder struct {
	Card   domain.Card
	Status domain.CardStatusInfo
	Owner  *domain.Owner
}

type reminderCopy struct {
	overdueTitle1 string
	overdueTitleN string
	overdueBody1  string
	overdueBodyN  string
	urgentTitle1  string
	urgentTitleN  string
	urgentBodyN   string
	dueSoonTitle1 string
	dueSoonTitleN string
	dueSoonBody1  string
	dueSoonBodyN  string
	optimalTitle  string
	optimalBody1  string
	optimalBodyN  string
	dueToday      string
	dueInDays     string
	// detailsHidden replaces the body when the device hides card details on
	// the lock screen.
	detailsHidden string
}

var reminderCopyByLang = map[string]reminderCopy{
	"en": {
		overdueTitle1: "Overdue payment",
		overdueTitleN: "Overdue payments",
		overdueBody1:  "%s is %d day(s) overdue.",
		overdueBodyN:  "You have overdue cards: %s.",
		urgentTitle1:  "Payment due soon",
		urgentTitleN:  "Urgent payments",
		urgentBodyN:   "You have %d cards with payments due in 2 days or less.",
		dueSoonTitle1: "Upcoming payment",
		dueSoonTitleN: "Upcoming payments",
		dueSoonBody1:  "%s is due in %d days.",
		dueSoonBodyN:  "You have %d cards with payments due within a week.",
		optimalTitle:  "Best day to buy",
		optimalBody1:  "Today is a great day to use %s.",
		optimalBodyN:  "Great day to use: %s.",
		dueToday:      "%s is due today.",
		dueInDays:     "%s is due in %d day(s).",
		detailsHidden: "Open Waloop to see the details.",
	},
	"es": {
		overdueTitle1: "Pago vencido",
		overdueTitleN: "Pagos vencidos",
		overdueBody1:  "%s tiene el pago vencido desde hace %d día(s).",
		overdueBodyN:  "Tienes pagos vencidos en: %s.",
		urgentTitle1:  "Pago urgente",
		urgentTitleN:  "Pagos urgentes",
		urgentBodyN:   "Tienes %d tarjetas con pago en 2 días o menos.",
		dueSoonTitle1: "Pago próximo",
		dueSoonTitleN: "Pagos próximos",
		dueSoonBody1:  "%s vence en %d días.",
		dueSoonBodyN:  "Tienes %d tarjetas con pago en los próximos 7 días.",
		optimalTitle:  "Día óptimo de compra",
		optimalBody1:  "Hoy es un buen día para usar %s.",
		optimalBodyN:  "Buen día para usar: %s.",
		dueToday:      "%s vence hoy.",
		dueInDays:     "%s vence en %d día(s).",
		detailsHidden: "Abre Waloop para ver los detalles.",
	},
	"fr": {
		overdueTitle1: "Paiement en retard",
		overdueTitleN: "Paiements en retard",
		overdueBody1:  "%s a %d jour(s) de retard.",
		overdueBodyN:  "Tu as des cartes en retard : %s.",
		urgentTitle1:  "Paiement urgent",
		urgentTitleN:  "Paiements urgents",
		urgentBodyN:   "Tu as %d cartes à payer dans 2 jours ou moins.",
		dueSoonTitle1: "Paiement à venir",
		dueSoonTitleN: "Paiements à venir",
		dueSoonBody1:  "%s arrive à échéance dans %d jours.",
		dueSoonBodyN:  "Tu as %d cartes à payer dans les 7 prochains jours.",
		optimalTitle:  "Meilleur jour pour acheter",
		optimalBody1:  "Aujourd'hui est un bon jour pour utiliser %s.",
		optimalBodyN:  "Bon jour pour utiliser : %s.",
		dueToday:      "%s arrive à échéance aujourd'hui.",
		dueInDays:     "%s arrive à échéance dans %d jour(s).",
		detailsHidden: "Ouvre Waloop pour voir les détails.",
	},
	"de": {
		overdueTitle1: "Überfällige Zahlung",
		overdueTitleN: "Überfällige Zahlungen",
		overdueBody1:  "%s ist seit %d Tag(en) überfällig.",
		overdueBodyN:  "Du hast überfällige Karten: %s.",
		urgentTitle1:  "Zahlung bald fällig",
		urgentTitleN:  "Dringende Zahlungen",
		urgentBodyN:   "Du hast %d Karten mit Zahlung in 2 Tagen oder weniger.",
		dueSoonTitle1: "Anstehende Zahlung",
		dueSoonTitleN: "Anstehende Zahlungen",
		dueSoonBody1:  "%s ist in %d Tagen fällig.",
		dueSoonBodyN:  "Du hast %d Karten mit Zahlung innerhalb einer Woche.",
		optimalTitle:  "Bester Kauftag",
		optimalBody1:  "Heute ist ein guter Tag, um %s zu nutzen.",
		optimalBodyN:  "Guter Tag für: %s.",
		dueToday:      "%s ist heute fällig.",
		dueInDays:     "%s ist in %d Tag(en) fällig.",
		detailsHidden: "Öffne Waloop, um die Details zu sehen.",
	},
	"it": {
		overdueTitle1: "Pagamento in ritardo",
		overdueTitleN: "Pagamenti in ritardo",
		overdueBody1:  "%s è in ritardo da %d giorno/i.",
		overdueBodyN:  "Hai carte in ritardo: %s.",
		urgentTitle1:  "Pagamento urgente",
		urgentTitleN:  "Pagamenti urgenti",
		urgentBodyN:   "Hai %d carte con pagamento tra 2 giorni o meno.",
		dueSoonTitle1: "Pagamento in arrivo",
		dueSoonTitleN: "Pagamenti in arrivo",
		dueSoonBody1:  "%s scade tra %d giorni.",
		dueSoonBodyN:  "Hai %d carte con pagamento entro una settimana.",
		optimalTitle:  "Giorno migliore per acquistare",
		optimalBody1:  "Oggi è un ottimo giorno per usare %s.",
		optimalBodyN:  "Ottimo giorno per usare: %s.",
		dueToday:      "%s scade oggi.",
		dueInDays:     "%s scade tra %d giorno/i.",
		detailsHidden: "Apri Waloop per vedere i dettagli.",
	},
	"pl": {
		overdueTitle1: "Zaległa płatność",
		overdueTitleN: "Zaległe płatności",
		overdueBody1:  "%s jest przeterminowana o %d dzień/dni.",
		overdueBodyN:  "Masz zaległe karty: %s.",
		urgentTitle1:  "Płatność wkrótce",
		urgentTitleN:  "Pilne płatności",
		urgentBodyN:   "Masz %d kart z płatnością za 2 dni lub mniej.",
		dueSoonTitle1: "Nadchodząca płatność",
		dueSoonTitleN: "Nadchodzące płatności",
		dueSoonBody1:  "%s jest wymagalna za %d dni.",
		dueSoonBodyN:  "Masz %d kart z płatnością w ciągu tygodnia.",
		optimalTitle:  "Najlepszy dzień na zakupy",
		optimalBody1:  "Dziś świetny dzień, by użyć %s.",
		optimalBodyN:  "Świetny dzień na: %s.",
		dueToday:      "%s jest wymagalna dzisiaj.",
		dueInDays:     "%s jest wymagalna za %d dzień/dni.",
		detailsHidden: "Otwórz Waloop, aby zobaczyć szczegóły.",
	},
	"pt": {
		overdueTitle1: "Pagamento atrasado",
		overdueTitleN: "Pagamentos atrasados",
		overdueBody1:  "%s está atrasado há %d dia(s).",
		overdueBodyN:  "Você tem cartões atrasados: %s.",
		urgentTitle1:  "Pagamento urgente",
		urgentTitleN:  "Pagamentos urgentes",
		urgentBodyN:   "Você tem %d cartões com pagamento em 2 dias ou menos.",
		dueSoonTitle1: "Pagamento próximo",
		dueSoonTitleN: "Pagamentos próximos",
		dueSoonBody1:  "%s vence em %d dias.",
		dueSoonBodyN:  "Você tem %d cartões com pagamento nos próximos 7 dias.",
		optimalTitle:  "Melhor dia para comprar",
		optimalBody1:  "Hoje é um ótimo dia para usar %s.",
		optimalBodyN:  "Ótimo dia para usar: %s.",
		dueToday:      "%s vence hoje.",
		dueInDays:     "%s vence em %d dia(s).",
		detailsHidden: "Abra o Waloop para ver os detalhes.",
	},
	"ru": {
		overdueTitle1: "Просроченный платёж",
		overdueTitleN: "Просроченные платежи",
		overdueBody1:  "%s просрочена на %d дн.",
		overdueBodyN:  "У вас есть просроченные карты: %s.",
		urgentTitle1:  "Скоро срок платежа",
		urgentTitleN:  "Срочные платежи",
		urgentBodyN:   "У вас %d карт с платежом через 2 дня или меньше.",
		dueSoonTitle1: "Предстоящий платёж",
		dueSoonTitleN: "Предстоящие платежи",
		dueSoonBody1:  "%s к оплате через %d дн.",
		dueSoonBodyN:  "У вас %d карт с платежом в течение недели.",
		optimalTitle:  "Лучший день для покупок",
		optimalBody1:  "Сегодня отличный день, чтобы использовать %s.",
		optimalBodyN:  "Отличный день для: %s.",
		dueToday:      "%s к оплате сегодня.",
		dueInDays:     "%s к оплате через %d дн.",
		detailsHidden: "Откройте Waloop, чтобы посмотреть подробности.",
	},
	"tr": {
		overdueTitle1: "Gecikmiş ödeme",
		overdueTitleN: "Gecikmiş ödemeler",
		overdueBody1:  "%s %d gündür gecikmiş.",
		overdueBodyN:  "Gecikmiş kartların var: %s.",
		urgentTitle1:  "Ödeme yaklaşıyor",
		urgentTitleN:  "Acil ödemeler",
		urgentBodyN:   "2 gün veya daha kısa sürede ödemesi olan %d kartın var.",
		dueSoonTitle1: "Yaklaşan ödeme",
		dueSoonTitleN: "Yaklaşan ödemeler",
		dueSoonBody1:  "%s %d gün içinde vadesi geliyor.",
		dueSoonBodyN:  "Bir hafta içinde ödemesi olan %d kartın var.",
		optimalTitle:  "Alışveriş için en iyi gün",
		optimalBody1:  "Bugün %s kullanmak için harika bir gün.",
		optimalBodyN:  "Kullanmak için harika bir gün: %s.",
		dueToday:      "%s bugün vadesi geliyor.",
		dueInDays:     "%s %d gün içinde vadesi geliyor.",
		detailsHidden: "Ayrıntıları görmek için Waloop'u aç.",
	},
	"uk": {
		overdueTitle1: "Прострочений платіж",
		overdueTitleN: "Прострочені платежі",
		overdueBody1:  "%s прострочена на %d дн.",
		overdueBodyN:  "У вас є прострочені картки: %s.",
		urgentTitle1:  "Платіж незабаром",
		urgentTitleN:  "Термінові платежі",
		urgentBodyN:   "У вас %d карток із платежем за 2 дні або менше.",
		dueSoonTitle1: "Найближчий платіж",
		dueSoonTitleN: "Найближчі платежі",
		dueSoonBody1:  "%s до сплати через %d дн.",
		dueSoonBodyN:  "У вас %d карток із платежем протягом тижня.",
		optimalTitle:  "Найкращий день для покупок",
		optimalBody1:  "Сьогодні чудовий день, щоб використати %s.",
		optimalBodyN:  "Чудовий день для: %s.",
		dueToday:      "%s до сплати сьогодні.",
		dueInDays:     "%s до сплати через %d дн.",
		detailsHidden: "Відкрийте Waloop, щоб переглянути деталі.",
	},
	"zh": {
		overdueTitle1: "逾期付款",
		overdueTitleN: "逾期付款",
		overdueBody1:  "%s 已逾期 %d 天。",
		overdueBodyN:  "你有逾期卡片：%s。",
		urgentTitle1:  "付款即将到期",
		urgentTitleN:  "紧急付款",
		urgentBodyN:   "你有 %d 张卡将在 2 天内到期。",
		dueSoonTitle1: "即将到期的付款",
		dueSoonTitleN: "即将到期的付款",
		dueSoonBody1:  "%s 将在 %d 天后到期。",
		dueSoonBodyN:  "你有 %d 张卡将在一周内到期。",
		optimalTitle:  "最佳消费日",
		optimalBody1:  "今天很适合使用 %s。",
		optimalBodyN:  "很适合使用：%s。",
		dueToday:      "%s 今天到期。",
		dueInDays:     "%s 将在 %d 天后到期。",
		detailsHidden: "打开 Waloop 查看详情。",
	},
	"ja": {
		overdueTitle1: "延滞中の支払い",
		overdueTitleN: "延滞中の支払い",
		overdueBody1:  "%s は %d 日延滞しています。",
		overdueBodyN:  "延滞中のカードがあります: %s。",
		urgentTitle1:  "支払いが近づいています",
		urgentTitleN:  "急ぎの支払い",
		urgentBodyN:   "2日以内に支払いがあるカードが %d 枚あります。",
		dueSoonTitle1: "近日の支払い",
		dueSoonTitleN: "近日の支払い",
		dueSoonBody1:  "%s は %d 日後が支払日です。",
		dueSoonBodyN:  "1週間以内に支払いがあるカードが %d 枚あります。",
		optimalTitle:  "買い物に最適な日",
		optimalBody1:  "今日は %s を使うのに良い日です。",
		optimalBodyN:  "使うのに良い日: %s。",
		dueToday:      "%s は本日期限です。",
		dueInDays:     "%s は %d 日後が支払日です。",
		detailsHidden: "詳細は Waloop で確認してください。",
	},
}

func copyFor(lang string) reminderCopy {
	if copy, ok := reminderCopyByLang[lang]; ok {
		return copy
	}
	return reminderCopyByLang["es"]
}

// DeliveryOptions are the per-device preferences that shape a reminder push.
type DeliveryOptions struct {
	SoundStyle  string
	HideDetails bool
}

func BuildReminderNotification(kind ReminderKind, cards []CardReminder, language string) domain.PushNotification {
	return BuildReminderNotificationFor(kind, cards, language, DeliveryOptions{})
}

// BuildReminderNotificationFor builds a reminder honoring the device's sound
// style and lock-screen privacy preference.
func BuildReminderNotificationFor(kind ReminderKind, cards []CardReminder, language string, opts DeliveryOptions) domain.PushNotification {
	lang := i18n.NormalizeLanguage(language)

	var notification domain.PushNotification
	switch kind {
	case ReminderKindOverdue:
		notification = buildOverdue(lang, cards)
	case ReminderKindUrgent:
		notification = buildUrgent(lang, cards)
	case ReminderKindDueSoon:
		notification = buildDueSoon(lang, cards)
	case ReminderKindOptimalDay:
		notification = buildOptimalDay(lang, cards)
	default:
		notification = domain.PushNotification{Title: "Cards Reminder", Body: ""}
	}
	if opts.HideDetails {
		// Keep the kind-level title ("Overdue payment") but drop card names,
		// last four digits and family names from what the lock screen shows.
		notification.Body = copyFor(lang).detailsHidden
		delete(notification.Data, "owner_name")
	}
	notification.Sound = SoundFor(kind, opts.SoundStyle)
	notification.Category = CategoryForKind(kind)
	notification.InterruptionLevel = InterruptionLevelForKind(kind)
	notification.ThreadID = ThreadReminders
	return notification
}

func buildOverdue(lang string, cards []CardReminder) domain.PushNotification {
	copy := copyFor(lang)
	if len(cards) == 1 {
		card := cards[0]
		return domain.PushNotification{
			Title: copy.overdueTitle1,
			Body:  fmt.Sprintf(copy.overdueBody1, cardLabel(card, lang), card.Status.DaysOverdue),
			Data:  reminderData(ReminderKindOverdue, &card),
		}
	}

	return domain.PushNotification{
		Title: copy.overdueTitleN,
		Body:  fmt.Sprintf(copy.overdueBodyN, joinLabels(cards, lang)),
		Data:  reminderData(ReminderKindOverdue, nil),
	}
}

func buildUrgent(lang string, cards []CardReminder) domain.PushNotification {
	copy := copyFor(lang)
	if len(cards) == 1 {
		card := cards[0]
		return domain.PushNotification{
			Title: copy.urgentTitle1,
			Body:  formatDueInDays(copy, cardLabel(card, lang), card.Status.DaysUntilPayment),
			Data:  reminderData(ReminderKindUrgent, &card),
		}
	}

	return domain.PushNotification{
		Title: copy.urgentTitleN,
		Body:  fmt.Sprintf(copy.urgentBodyN, len(cards)),
		Data:  reminderData(ReminderKindUrgent, nil),
	}
}

func buildDueSoon(lang string, cards []CardReminder) domain.PushNotification {
	copy := copyFor(lang)
	if len(cards) == 1 {
		card := cards[0]
		return domain.PushNotification{
			Title: copy.dueSoonTitle1,
			Body:  fmt.Sprintf(copy.dueSoonBody1, cardLabel(card, lang), card.Status.DaysUntilPayment),
			Data:  reminderData(ReminderKindDueSoon, &card),
		}
	}

	return domain.PushNotification{
		Title: copy.dueSoonTitleN,
		Body:  fmt.Sprintf(copy.dueSoonBodyN, len(cards)),
		Data:  reminderData(ReminderKindDueSoon, nil),
	}
}

func buildOptimalDay(lang string, cards []CardReminder) domain.PushNotification {
	copy := copyFor(lang)
	if len(cards) == 1 {
		card := cards[0]
		return domain.PushNotification{
			Title: copy.optimalTitle,
			Body:  fmt.Sprintf(copy.optimalBody1, cardLabel(card, lang)),
			Data:  reminderData(ReminderKindOptimalDay, &card),
		}
	}

	return domain.PushNotification{
		Title: copy.optimalTitle,
		Body:  fmt.Sprintf(copy.optimalBodyN, joinLabels(cards, lang)),
		Data:  reminderData(ReminderKindOptimalDay, nil),
	}
}

func formatDueInDays(copy reminderCopy, label string, days int) string {
	if days == 0 {
		return fmt.Sprintf(copy.dueToday, label)
	}
	return fmt.Sprintf(copy.dueInDays, label, days)
}

func joinLabels(cards []CardReminder, lang string) string {
	names := make([]string, 0, len(cards))
	for _, item := range cards {
		names = append(names, cardLabel(item, lang))
	}
	return strings.Join(names, ", ")
}

func cardLabel(reminder CardReminder, lang string) string {
	base := fmt.Sprintf("%s •••• %s", reminder.Card.Name, reminder.Card.LastFourDigits)
	if reminder.Owner == nil || reminder.Owner.IsSelf {
		return base
	}

	switch lang {
	case "en":
		return fmt.Sprintf("%s's %s •••• %s", reminder.Owner.Name, reminder.Card.Name, reminder.Card.LastFourDigits)
	case "de":
		return fmt.Sprintf("%s von %s •••• %s", reminder.Card.Name, reminder.Owner.Name, reminder.Card.LastFourDigits)
	case "it":
		return fmt.Sprintf("%s di %s •••• %s", reminder.Card.Name, reminder.Owner.Name, reminder.Card.LastFourDigits)
	case "pl":
		return fmt.Sprintf("%s użytkownika %s •••• %s", reminder.Card.Name, reminder.Owner.Name, reminder.Card.LastFourDigits)
	case "ru", "uk":
		return fmt.Sprintf("%s (%s) •••• %s", reminder.Card.Name, reminder.Owner.Name, reminder.Card.LastFourDigits)
	case "tr":
		return fmt.Sprintf("%s adlı kişinin %s •••• %s", reminder.Owner.Name, reminder.Card.Name, reminder.Card.LastFourDigits)
	case "zh":
		return fmt.Sprintf("%s 的 %s •••• %s", reminder.Owner.Name, reminder.Card.Name, reminder.Card.LastFourDigits)
	case "ja":
		return fmt.Sprintf("%s の %s •••• %s", reminder.Owner.Name, reminder.Card.Name, reminder.Card.LastFourDigits)
	default:
		// es, fr, pt and fallback
		return fmt.Sprintf("%s de %s •••• %s", reminder.Card.Name, reminder.Owner.Name, reminder.Card.LastFourDigits)
	}
}

func reminderData(kind ReminderKind, card *CardReminder) map[string]string {
	data := map[string]string{
		"type": "payment_reminder",
		"kind": string(kind),
	}
	if card == nil {
		return data
	}

	data["card_id"] = card.Card.ID.String()
	data["owner_id"] = card.Card.OwnerID.String()
	if card.Owner != nil && !card.Owner.IsSelf {
		data["owner_name"] = card.Owner.Name
	}
	return data
}
