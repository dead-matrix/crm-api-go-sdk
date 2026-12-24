package crmapi

import "time"

type DayTotal struct {
	Day   int64 `json:"day"`
	Total int64 `json:"total"`
}

type AccountItem struct {
	SessionName *string  `json:"session_name,omitempty"`
	Valid       bool     `json:"valid"`
	SpamBlock   bool     `json:"spam_block"`
	IsConnected bool     `json:"is_connected"`
	Location    *string  `json:"location,omitempty"`
	FullName    *string  `json:"full_name,omitempty"`
	Username    *string  `json:"username,omitempty"`
	Phone       *string  `json:"phone,omitempty"`
	Premium     bool     `json:"premium"`
	Commented   DayTotal `json:"commented"`
	Invited     DayTotal `json:"invited"`
	Stories     DayTotal `json:"stories"`
	Tagged      DayTotal `json:"tagged"`
	Views       DayTotal `json:"views"`
	Reactions   DayTotal `json:"reactions"`
	// Лайкер и чаттинг: сегодня (МСК) и всего по аккаунту.
	DayLike     int64 `json:"day_like"`
	AllLike     int64 `json:"all_like"`
	DayChatting int64 `json:"day_chatting"`
	AllChatting int64 `json:"all_chatting"`
	// FirstLoad — дата первой загрузки аккаунта. CRM хранит наивный datetime
	// (без таймзоны) и отдаёт ISO-строку — поэтому НЕ time.Time (его JSON-
	// анмаршал требует RFC3339 с зоной и упал бы на "2026-05-01T12:30:00").
	FirstLoad *string `json:"first_load,omitempty"`
	// Removed — аккаунт удалён. Заполняется только при include_removed=true
	// (без него CRM такие строки не отдаёт вовсе).
	Removed bool `json:"removed"`
	// Proxy — привязанный прокси аккаунта как ip:port (без логина/пароля);
	// nil, если прокси не задан. CRM санитизирует на своей стороне.
	Proxy *string `json:"proxy,omitempty"`
}

type ProfileStatistics struct {
	Subscriber        bool   `json:"subscriber"`
	AllAccountsAmount int64  `json:"all_accounts_amount"`
	AllInvited        int64  `json:"all_invited"`
	AllCommented      int64  `json:"all_commented"`
	AllStories        int64  `json:"all_stories"`
	AllTagged         int64  `json:"all_tagged"`
	AllViews          int64  `json:"all_views"`
	AllReactions      int64  `json:"all_reactions"`
	AllChatting       int64  `json:"all_chatting"`
	AllLikes          int64  `json:"all_likes"`
	Tasks             int64  `json:"tasks"`
	Valid             int64  `json:"valid"`
	Work              int64  `json:"work"`
	Invalid           int64  `json:"invalid"`
	SpamBlock         int64  `json:"spam_block"`
	Invited           int64  `json:"invited"`
	Commented         int64  `json:"commented"`
	Stories           int64  `json:"stories"`
	Tagged            int64  `json:"tagged"`
	Views             int64  `json:"views"`
	Reactions         int64  `json:"reactions"`
	Chatting          int64  `json:"chatting"`
	Likes             int64  `json:"likes"`
	Quota             *int64 `json:"quota,omitempty"`
	// Балансы токенов НОВОЙ системы по функциям леджера (comment/chatting/
	// captcha_solving). Легаси Quota мертва после катовера токенов.
	AiBalances map[string]int64 `json:"ai_balances,omitempty"`
	// Разбивка баланса функции: остаток базовых пакетов подписки vs докупленных.
	AiBalancesDetail map[string]AiBalanceDetail `json:"ai_balances_detail,omitempty"`
}

type AiBalanceDetail struct {
	Total   int64 `json:"total"`
	Base    int64 `json:"base"`
	Package int64 `json:"package"`
	// Upcoming - начисленные порции базы, которые ещё не открылись. В Total и
	// Base не входят. nil у CRM без этого ключа.
	Upcoming []AIUpcomingGrant `json:"upcoming,omitempty"`
}

// AIUpcomingGrant - порция базовых токенов с датой открытия в будущем. Время
// в RFC 3339 со смещением; ExpiresAt nil у бессрочной порции.
type AIUpcomingGrant struct {
	Tokens    int64   `json:"tokens"`
	OpensAt   string  `json:"opens_at"`
	ExpiresAt *string `json:"expires_at"`
}

type PosterAccount struct {
	TelegramID     *int64     `json:"telegram_id,omitempty"`
	Valid          bool       `json:"valid"`
	IsConnected    bool       `json:"is_connected"`
	LastConnection *time.Time `json:"last_connection,omitempty"`
	Premium        bool       `json:"premium"`
	FullName       *string    `json:"full_name,omitempty"`
	Username       *string    `json:"username,omitempty"`
	Location       *string    `json:"location,omitempty"`
}

type PosterSubscription struct {
	Active    bool       `json:"active"`
	Access    any        `json:"access,omitempty"`
	AccessEnd *time.Time `json:"access_end,omitempty"`
}

type Bot3Summary struct {
	Subscription PosterSubscription `json:"subscription"`
	Account      *PosterAccount     `json:"account,omitempty"`
	Tasks        map[string]int64   `json:"tasks"`
}
