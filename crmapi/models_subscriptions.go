package crmapi

import (
	"strings"
	"time"
)

type AccessPaymentRef struct {
	ID          *int64     `json:"id,omitempty"`
	AmountMinor *int64     `json:"amount_minor,omitempty"`
	Currency    *string    `json:"currency,omitempty"`
	Status      *string    `json:"status,omitempty"`
	DatePaid    *time.Time `json:"date_paid,omitempty"`
}

type AccessStaffRef struct {
	ID   *int64  `json:"id,omitempty"`
	Name *string `json:"name,omitempty"`
}

type AccessHistoryItem struct {
	Action string `json:"action"`
	BotID  int64  `json:"bot_id"`
	Access any    `json:"access,omitempty"`
	// Added / Removed - что операция изменила: ключи фич, появившиеся и
	// пропавшие относительно предыдущей (более старой) строки истории. Access
	// хранит состояние после операции целиком, и по нему одному не видно, что
	// именно выдали или сняли. Всегда не nil; старая CRM без этих ключей даёт
	// пустые срезы.
	Added      []string          `json:"added"`
	Removed    []string          `json:"removed"`
	ActionDate *time.Time        `json:"action_date,omitempty"`
	AccessEnd  *time.Time        `json:"access_end,omitempty"`
	Payment    *AccessPaymentRef `json:"payment,omitempty"`
	Staff      *AccessStaffRef   `json:"staff,omitempty"`
	Ref        *string           `json:"ref,omitempty"`
}

type SubscriptionsHistoryResult struct {
	UserID int64 `json:"user_id"`
	// AccountID - аккаунт, чья история возвращена: запрошенный явно или
	// основной аккаунт человека. nil, если у человека нет аккаунта (история
	// тогда пустая) или CRM старая и ключа не присылает.
	AccountID *int64              `json:"account_id,omitempty"`
	History   []AccessHistoryItem `json:"history"`
}

// AccessDefinitionsResult is the response of AccessDefinitions.
//
// Main and Poster are the legacy TraffSoft CRM groups. Categories maps a
// category name to its access codes and titles; CRMs that predate it do not
// send the field, in which case Categories is an empty non-nil map.
type AccessDefinitionsResult struct {
	Main       map[string]string            `json:"main"`
	Poster     map[string]string            `json:"poster"`
	Categories map[string]map[string]string `json:"categories"`
}

// TransferLinkResult is the response of SubscriptionsTransferLink.
//
// Backward compatibility: TransferLink is the legacy field with the
// fully-formed t.me/...?start=TR_<token> URL and is still populated on
// success.
//
// New fields (Token, BotID, ExpiresAt, TTLHours) carry the structured
// representation introduced together with the CRM activation/transfer
// outbox flow. Token is the raw TR_<base32> string for callers that
// want to embed it elsewhere; ExpiresAt is the absolute UTC moment when
// the link stops working.
//
// On structured business errors (CRM responded with an error_code such
// as not_supported / no_subscription / configuration_error), the result
// is returned with ErrorCode and ErrorMessage populated and the link
// fields left zero. Transport / system errors are still returned as a
// non-nil error from SubscriptionsTransferLink itself.
type TransferLinkResult struct {
	TransferLink string     `json:"transfer_link,omitempty"`
	Token        string     `json:"token,omitempty"`
	BotID        int64      `json:"bot_id,omitempty"`
	ExpiresAt    *time.Time `json:"expires_at,omitempty"`
	TTLHours     int        `json:"ttl_hours,omitempty"`

	ErrorCode    string `json:"error_code,omitempty"`
	ErrorMessage string `json:"error_message,omitempty"`
}

// TransferRedeemInput is the request body for SubscriptionsTransferRedeem.
type TransferRedeemInput struct {
	Token           string `json:"token"`
	RecipientUserID int64  `json:"recipient_user_id"`
	BotID           int64  `json:"bot_id"`
}

// Validate checks that the input has all required fields populated.
// Network-level validation (HMAC, expiry, signature) is performed
// server-side; this only catches obviously malformed calls.
func (in TransferRedeemInput) Validate() error {
	if strings.TrimSpace(in.Token) == "" {
		return &ValidationError{Message: "token must be provided"}
	}
	if in.RecipientUserID <= 0 {
		return &ValidationError{Message: "recipient_user_id must be a positive integer"}
	}
	if in.BotID <= 0 {
		return &ValidationError{Message: "bot_id must be a positive integer"}
	}
	return nil
}

// TransferRedeemResult is the response of SubscriptionsTransferRedeem.
//
// Success=true means the source's subscription has been moved to the
// recipient atomically: the access JSON and access_end the recipient
// now holds are returned for downstream UI / local state sync.
//
// Success=false carries an ErrorCode from the CRM:
//   - no_subscription:        source has no active subscription (or
//     transfer was already redeemed, since the first redeem revokes it)
//   - recipient_has_access:   recipient already has an active subscription
//   - invalid_token:          token is malformed or HMAC mismatch
//   - expired:                token TTL elapsed
//   - wrong_bot:              token belongs to a different bot
//   - same_user:              source == recipient
type TransferRedeemResult struct {
	Success bool `json:"success"`

	ErrorCode    string `json:"error_code,omitempty"`
	ErrorMessage string `json:"error_message,omitempty"`

	SourceUserID    int64      `json:"source_user_id,omitempty"`
	RecipientUserID int64      `json:"recipient_user_id,omitempty"`
	BotID           int64      `json:"bot_id,omitempty"`
	Access          any        `json:"access,omitempty"`
	AccessEnd       *time.Time `json:"access_end,omitempty"`
}

// AccessManageInput is the request body for ManageAccess (POST /api/access/manage):
// ручная выдача/снятие доступа сотрудником без оплаты.
type AccessManageInput struct {
	// UserID - Telegram id человека. Нужен хотя бы один из UserID и AccountID:
	// без AccountID действие идёт в основной аккаунт человека. Ноль в запрос
	// не попадает: CRM отвергает user_id=0, а вызов только по аккаунту законен.
	UserID int64 `json:"user_id,omitempty"`
	// AccountID - аккаунт, чей доступ меняется. Вместе с UserID человек обязан
	// состоять в этом аккаунте, иначе CRM ответит 404 not_found.
	AccountID      *int64     `json:"account_id,omitempty"`
	BotID          int64      `json:"bot_id"`
	Op             string     `json:"op"`
	Features       []string   `json:"features,omitempty"`
	Days           *int       `json:"days,omitempty"`
	End            *time.Time `json:"end,omitempty"`
	Note           *string    `json:"note,omitempty"`
	IdempotencyKey *string    `json:"idempotency_key,omitempty"`
}

// Validate checks required fields and the op enum. Бизнес-валидация (фичи,
// days/end по операции) выполняется сервером.
func (in AccessManageInput) Validate() error {
	if err := validateAccessTarget(in.UserID, in.AccountID); err != nil {
		return err
	}
	if in.BotID <= 0 {
		return &ValidationError{Message: "bot_id must be a positive integer"}
	}
	switch in.Op {
	case "grant", "extend", "remove_features", "revoke_all":
	default:
		return &ValidationError{Message: "op must be one of: grant, extend, remove_features, revoke_all"}
	}
	return nil
}

// AccessManageResult is the response of ManageAccess.
//
// AccountID - аккаунт, в который записана операция (nil у старой CRM без
// этого ключа). UserID равен нулю, если вызов шёл только по AccountID.
type AccessManageResult struct {
	AccountID   *int64     `json:"account_id,omitempty"`
	UserID      int64      `json:"user_id"`
	BotID       int64      `json:"bot_id"`
	Op          string     `json:"op"`
	Action      string     `json:"action"`
	Access      any        `json:"access,omitempty"`
	AccessEnd   *time.Time `json:"access_end,omitempty"`
	CrmAccessID *int64     `json:"crm_access_id,omitempty"`
	// AITokens - что стало с остатком ИИ-токенов функций, которые снова включили
	// днями без оплаты после конца подписки. Старая CRM поле не присылает.
	AITokens []AccessAITokens `json:"ai_tokens,omitempty"`
	// Frozen - доступ был на паузе и остался на ней: изменился остаток, а сам
	// доступ откроется после снятия паузы. Старая CRM поле не присылает.
	Frozen bool `json:"frozen,omitempty"`
}

// SubscriptionStateMaxIDs - лимит CRM на число user_id в одном вызове
// SubscriptionState (POST /api/users/subscription-state).
const SubscriptionStateMaxIDs = 5000

// SubscriptionStateItem - признаки подписки одного пользователя по всем ботам.
// Неизвестный CRM user_id приходит как false/false.
type SubscriptionStateItem struct {
	UserID                int64 `json:"user_id"`
	HasActiveSubscription bool  `json:"has_active_subscription"`
	Frozen                bool  `json:"frozen"`
}
