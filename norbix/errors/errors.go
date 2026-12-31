// Package errors defines the error taxonomy returned by the Norbix SDK.
//
// Every failure surfaces as a *Error (or a typed variant such as
// *NotFoundError) so callers can branch on either the HTTP status, the stable
// machine code, or the concrete Go type via errors.As.
package errors

import (
	"encoding/json"
	stderrors "errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Code values used by the SDK itself (network / client-side failures). HTTP
// failures carry the backend errorCode instead.
const (
	CodeError            = "NORBIX_ERROR"
	CodeNetwork          = "NORBIX_NETWORK_ERROR"
	CodeNotAuthenticated = "NORBIX_NOT_AUTHENTICATED"
	CodeAccountScope     = "NORBIX_ACCOUNT_SCOPE_REQUIRED"
	CodeMissingPathParam = "NORBIX_MISSING_PATH_PARAM"
	CodeAuthentication   = "NORBIX_AUTHENTICATION_ERROR"
	CodeNotFound         = "NORBIX_NOT_FOUND"
	CodeRateLimit        = "NORBIX_RATE_LIMIT"
	CodeValidation       = "NORBIX_VALIDATION_ERROR"

	// A cloud function received a body that is not a Norbix code function
	// envelope, one whose specVersion this SDK does not read, or asked for a
	// data slot the event does not carry (see norbix.ParseFunctionEvent).
	CodeFunctionEventInvalid     = "NORBIX_FUNCTION_EVENT_INVALID"
	CodeFunctionEventUnsupported = "NORBIX_FUNCTION_EVENT_UNSUPPORTED"
	CodeFunctionEventNoSlot      = "NORBIX_FUNCTION_EVENT_NO_SLOT"

	// A workflow run did not finish or start waiting before the wait helper's
	// timeout (see hub.CodeModule.WaitForWorkflowRun), or the run detail came
	// back without a run.
	CodeWorkflowRunTimeout = "NORBIX_WORKFLOW_RUN_TIMEOUT"
	CodeWorkflowRunMissing = "NORBIX_WORKFLOW_RUN_MISSING"
)

// The gateway's codes of the merge step of a social sign-in: a trusted
// provider (Google, Apple, Facebook, GitHub) proved an e-mail that a password
// account never verified, so the person proves that account's password once
// and the two are joined (api.MergeRequiredOf, MembershipModule.MergeSocialSignIn).
const (
	// CodeSocialMergeRequired: HTTP 409 from the id-token route. context:
	// Reason "merge_required", NextStep, Provider, Email (masked), Ticket (5
	// minutes, 5 password tries). A web sign-in gets it on the return page
	// instead: ?error=merge_required&provider=…&ticket=…&email=….
	CodeSocialMergeRequired = "CM-ERRORS-MEMBERSHIP-068"
	// CodeSocialMergeWrongPassword: HTTP 401 from the merge route. context:
	// Reason "wrong_password", AttemptsLeft ("4" … "0"; at 0 the ticket is
	// spent). Each try also counts toward the account's own lockout.
	CodeSocialMergeWrongPassword = "CM-ERRORS-MEMBERSHIP-069"
	// CodeSocialMergeTicketInvalid: HTTP 400 from the merge route. context:
	// Reason "ticket_invalid" (unknown, spent, expired, another provider, or a
	// wrong / missing codeVerifier, which spends it). Start the sign-in again.
	CodeSocialMergeTicketInvalid = "CM-ERRORS-MEMBERSHIP-070"
)

// CodeEmailNotVerified is the gateway's code for a password sign-in refused
// (HTTP 401) because the login's e-mail address is not verified yet, while the
// project blocks sign-in until it is. Show "check your inbox" and offer
// c.API.Membership.ResendEmailAddressVerification.
const CodeEmailNotVerified = "CM-ERRORS-MEMBERSHIP-USERS-052"

// IsEmailNotVerified reports whether err is the "e-mail not verified" sign-in
// refusal (CodeEmailNotVerified), as the error's own code or any entry of its
// gateway error list. It sees through wrapped errors.
func IsEmailNotVerified(err error) bool {
	var base *Error
	if !stderrors.As(err, &base) || base == nil {
		return false
	}
	if base.Code == CodeEmailNotVerified {
		return true
	}
	for _, item := range base.Errors {
		if item.ErrorCode == CodeEmailNotVerified {
			return true
		}
	}
	return false
}

// The gateway's codes for a password sign-in that stopped at the second step:
// the project asks for a 6-digit code sent by e-mail after the password
// (project setting RequireSignInEmailCode). All are HTTP 401 on the sign-in.
const (
	// CodeSignInCodeNeeded: the password was right, a code was e-mailed,
	// nobody is signed in yet.
	CodeSignInCodeNeeded = "CM-ERRORS-MEMBERSHIP-USERS-055"
	// CodeSignInCodeWrong: the code is wrong, used or older than 10 minutes.
	CodeSignInCodeWrong = "CM-ERRORS-MEMBERSHIP-USERS-056"
	// CodeSignInCodeLocked: five wrong codes, code sign-in is locked for 30 minutes.
	CodeSignInCodeLocked = "CM-ERRORS-MEMBERSHIP-USERS-057"
	// CodeSignInCodeTooMany: five codes were sent within 30 minutes.
	CodeSignInCodeTooMany = "CM-ERRORS-MEMBERSHIP-USERS-058"
	// CodeSignInCodeCannotSend: the project cannot send the e-mail right now.
	CodeSignInCodeCannotSend = "CM-ERRORS-MEMBERSHIP-USERS-059"
)

// SignInCodeKind says which answer of the second sign-in step an error is.
type SignInCodeKind string

const (
	// SignInCodeNeeded: the password was right, a 6-digit code was e-mailed,
	// nobody is signed in yet. Ask for the code and send the same user name
	// and password again with LoginCredentials.SignInCode. The same call
	// without a code sends a new one (not within 30 seconds of the last).
	SignInCodeNeeded SignInCodeKind = "codeNeeded"
	// SignInCodeWrong: the code is wrong, used or older than 10 minutes.
	SignInCodeWrong SignInCodeKind = "wrongCode"
	// SignInCodeLocked: five wrong codes, code sign-in is locked for 30 minutes.
	SignInCodeLocked SignInCodeKind = "locked"
	// SignInCodeTooMany: five codes were sent within 30 minutes; wait before
	// asking for another.
	SignInCodeTooMany SignInCodeKind = "tooManyCodes"
	// SignInCodeCannotSend: the project cannot send the e-mail right now.
	SignInCodeCannotSend SignInCodeKind = "cannotSend"
)

var signInCodeKinds = map[string]SignInCodeKind{
	CodeSignInCodeNeeded:     SignInCodeNeeded,
	CodeSignInCodeWrong:      SignInCodeWrong,
	CodeSignInCodeLocked:     SignInCodeLocked,
	CodeSignInCodeTooMany:    SignInCodeTooMany,
	CodeSignInCodeCannotSend: SignInCodeCannotSend,
}

// SignInCodeError is returned when a password sign-in (Login) stopped at the
// second step: HTTP 401 with one of the CodeSignInCode… codes. Kind says which
// answer it is.
//
// It is still an *AuthenticationError and an *Error for errors.As, so code
// that already handles those keeps working:
//
//	var codeErr *errors.SignInCodeError
//	if stderrors.As(err, &codeErr) && codeErr.Kind == errors.SignInCodeNeeded {
//		// show the code screen with codeErr.SentTo
//	}
//
// The SDK never keeps the password: the app holds it until the code is typed.
type SignInCodeError struct {
	// Base is the same *Error an *AuthenticationError carries (Message,
	// Status, Code, Errors, Body …).
	Base *Error
	// Kind says which answer this is.
	Kind SignInCodeKind
	// Method is how the code travels ("EmailCode" today). Set for SignInCodeNeeded.
	Method string
	// SentTo is the masked address the code went to ("to•••@example.com").
	// Set for SignInCodeNeeded.
	SentTo string
}

func (e *SignInCodeError) Error() string { return e.Base.Error() }

// Unwrap gives the *AuthenticationError this error also is, which in turn
// unwraps to the *Error.
func (e *SignInCodeError) Unwrap() error { return &AuthenticationError{e.Base} }

// IsSignInCode reports whether err is an answer of the second sign-in step
// (*SignInCodeError). It sees through wrapped errors.
func IsSignInCode(err error) bool {
	var codeErr *SignInCodeError
	return stderrors.As(err, &codeErr) && codeErr != nil
}

// signInCodeErrorOf turns a 401 that carries one of the sign-in code codes
// into a *SignInCodeError; nil for every other answer. source is the
// responseStatus block (or the body when it has none): method and sentTo
// travel in its meta, and an error's own context is read too.
func signInCodeErrorOf(base *Error, source map[string]any) *SignInCodeError {
	if base.Status != http.StatusUnauthorized {
		return nil
	}
	kind, found := signInCodeKinds[base.Code]
	for i := 0; !found && i < len(base.Errors); i++ {
		kind, found = signInCodeKinds[base.Errors[i].ErrorCode]
	}
	if !found {
		return nil
	}
	out := &SignInCodeError{Base: base, Kind: kind}
	metas := make([]map[string]any, 0, len(base.Errors)+1)
	if meta, ok := source["meta"].(map[string]any); ok {
		metas = append(metas, meta)
	}
	for _, item := range base.Errors {
		if item.Context != nil {
			metas = append(metas, item.Context)
		}
	}
	for _, meta := range metas {
		if out.Method == "" {
			out.Method = stringField(meta, "method")
		}
		if out.SentTo == "" {
			out.SentTo = stringField(meta, "sentTo")
		}
	}
	return out
}

// Item is one error inside the gateway's responseStatus.errors list.
type Item struct {
	// ErrorCode is the gateway's own code, e.g. "CM-ERRORS-FILES-016".
	ErrorCode string `json:"errorCode,omitempty"`
	// Message is the gateway's own text.
	Message string `json:"message,omitempty"`
	// FieldName names the request field the error is about, when it is about one.
	FieldName string `json:"fieldName,omitempty"`
	// Context carries any extra values the gateway attached to this error.
	Context map[string]any `json:"context,omitempty"`
}

// Error is the base error for all Norbix SDK failures.
type Error struct {
	// Message is the human-readable description. For a gateway failure it is
	// the gateway's own text, taken from the first entry of Errors.
	Message string
	// Status is the HTTP status code (0 for client-side / network errors).
	// It is 200 when the gateway refused the call inside a 200 answer.
	Status int
	// Code is the stable machine-readable code (SDK constant or the gateway's
	// errorCode, taken from the first entry of Errors).
	Code string
	// Errors holds every error the gateway sent, in the order it sent them.
	Errors []Item
	// Details is the decoded error body from the backend, when present.
	Details map[string]any
	// Body is the answer exactly as it arrived, for whoever needs the rest of it.
	Body []byte
	// RetryAfterSeconds is the answer's Retry-After header in whole seconds:
	// the number itself, or the seconds until the HTTP date it names (never
	// below 0). Nil when the header is absent or unreadable. A 429
	// CM-ERRORS-LOGGING-003 from WriteLogs carries it.
	RetryAfterSeconds *int
	// wrapped is an optional underlying error (e.g. the net/http error).
	wrapped error
}

// HTTPStatus is the HTTP status of the answer. Same value as Status; this is
// the name the other Norbix SDKs use for it.
func (e *Error) HTTPStatus() int { return e.Status }

// New builds a base *Error.
func New(message, code string) *Error {
	return &Error{Message: message, Code: code, Details: map[string]any{}}
}

func (e *Error) Error() string {
	return fmt.Sprintf("%s (%d): %s", e.Code, e.Status, e.Message)
}

// Unwrap exposes the wrapped error for errors.Is / errors.As.
func (e *Error) Unwrap() error { return e.wrapped }

// WithWrapped returns a copy carrying the underlying error.
func (e *Error) WithWrapped(err error) *Error {
	e.wrapped = err
	return e
}

// AuthenticationError is returned for HTTP 401 / 403.
type AuthenticationError struct{ Base *Error }

func (e *AuthenticationError) Error() string { return e.Base.Error() }
func (e *AuthenticationError) Unwrap() error { return e.Base }

// NotFoundError is returned for HTTP 404.
type NotFoundError struct{ Base *Error }

func (e *NotFoundError) Error() string { return e.Base.Error() }
func (e *NotFoundError) Unwrap() error { return e.Base }

// RateLimitError is returned for HTTP 429.
type RateLimitError struct{ Base *Error }

func (e *RateLimitError) Error() string { return e.Base.Error() }
func (e *RateLimitError) Unwrap() error { return e.Base }

// RetryAfterSeconds is how many seconds to wait before sending again, from
// the answer's Retry-After header; nil when the gateway sent none. Same value
// as Base.RetryAfterSeconds.
func (e *RateLimitError) RetryAfterSeconds() *int { return e.Base.RetryAfterSeconds }

// ValidationError is returned for HTTP 400 / 422.
type ValidationError struct{ Base *Error }

func (e *ValidationError) Error() string { return e.Base.Error() }
func (e *ValidationError) Unwrap() error { return e.Base }

// FromBody builds the error a gateway answer describes.
//
// The gateway puts its message and its error code inside
// responseStatus.errors[], not at the top of the block, so that list is read
// first: the first entry gives Message and Code, and every entry is kept in
// Errors. Only when the body has no responseStatus are the top-level message
// and errorCode read. "Request failed (HTTP <status>)" is the last fallback,
// used when the body says nothing at all — a 500 page that is not JSON, say.
func FromBody(raw []byte, status int) error {
	details := map[string]any{}
	_ = json.Unmarshal(raw, &details)

	// source is responseStatus when the body has one, the body itself when it
	// has none — so the top-level fields are read only in the second case.
	source := details
	if rs := responseStatusOf(details); rs != nil {
		source = rs
	}

	items := itemsOf(source["errors"])
	message := ""
	code := ""
	for _, it := range items {
		if it.Message != "" || it.ErrorCode != "" {
			message, code = it.Message, it.ErrorCode
			break
		}
	}
	if message == "" {
		message = stringField(source, "message")
	}
	if code == "" {
		code = stringField(source, "errorCode")
	}
	if message == "" {
		message = fmt.Sprintf("Request failed (HTTP %d)", status)
	}
	if code == "" {
		// Callers switch on Code, so it is never left empty; the gateway's own
		// code wins whenever the gateway sent one.
		code = fmt.Sprintf("HTTP_%d", status)
	}

	err := FromHTTP(message, status, code, details)
	base := baseOf(err)
	base.Errors = items
	base.Body = raw
	if codeErr := signInCodeErrorOf(base, source); codeErr != nil {
		return codeErr
	}
	return err
}

// FromResponse is FromBody plus the answer's headers: it also reads
// Retry-After into RetryAfterSeconds.
func FromResponse(raw []byte, status int, header http.Header) error {
	err := FromBody(raw, status)
	baseOf(err).RetryAfterSeconds = RetryAfterSecondsOf(header.Get("Retry-After"), time.Now())
	return err
}

// RetryAfterSecondsOf reads a Retry-After header value as whole seconds: the
// number itself, or the seconds from now until the HTTP date it names (never
// below 0). Nil when the value is empty or unreadable.
func RetryAfterSecondsOf(value string, now time.Time) *int {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	if f, err := strconv.ParseFloat(value, 64); err == nil {
		if f < 0 || f > math.MaxInt32 || math.IsNaN(f) {
			return nil
		}
		n := int(math.Ceil(f))
		return &n
	}
	if at, err := http.ParseTime(value); err == nil {
		n := int(math.Ceil(at.Sub(now).Seconds()))
		if n < 0 {
			n = 0
		}
		return &n
	}
	return nil
}

// responseStatusOf returns the responseStatus block, whatever its casing.
func responseStatusOf(body map[string]any) map[string]any {
	for _, key := range []string{"responseStatus", "ResponseStatus"} {
		if v, ok := body[key]; ok {
			if m, ok := v.(map[string]any); ok {
				return m
			}
		}
	}
	return nil
}

// SaysItFailed reports whether the body carries responseStatus.isSuccess=false.
//
// The gateway answers a business refusal — an unknown id, a rule that says no —
// with HTTP 200 and that flag. Without this check the SDK would hand such an
// answer back as a value and the caller would carry on as if the call had
// worked (10b-files, issue #67).
func SaysItFailed(raw []byte) bool {
	body := map[string]any{}
	if err := json.Unmarshal(raw, &body); err != nil {
		return false
	}
	rs := responseStatusOf(body)
	if rs == nil {
		return false
	}
	for _, key := range []string{"isSuccess", "IsSuccess"} {
		if v, ok := rs[key]; ok {
			if b, ok := v.(bool); ok {
				return !b
			}
		}
	}
	return false
}

func itemsOf(v any) []Item {
	list, ok := v.([]any)
	if !ok {
		return nil
	}
	items := make([]Item, 0, len(list))
	for _, entry := range list {
		m, ok := entry.(map[string]any)
		if !ok {
			continue
		}
		item := Item{
			ErrorCode: stringField(m, "errorCode"),
			Message:   stringField(m, "message"),
			FieldName: stringField(m, "fieldName"),
		}
		if ctx, ok := m["context"].(map[string]any); ok {
			item.Context = ctx
		}
		items = append(items, item)
	}
	return items
}

func stringField(m map[string]any, key string) string {
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// baseOf digs the *Error out of any of the typed wrappers.
func baseOf(err error) *Error {
	switch e := err.(type) {
	case *Error:
		return e
	case *NotFoundError:
		return e.Base
	case *RateLimitError:
		return e.Base
	case *AuthenticationError:
		return e.Base
	case *ValidationError:
		return e.Base
	case *SignInCodeError:
		return e.Base
	default:
		return &Error{}
	}
}

// FromHTTP maps an HTTP failure to the most specific error type available.
func FromHTTP(message string, status int, code string, details map[string]any) error {
	base := &Error{Message: message, Status: status, Code: code, Details: details}
	if base.Details == nil {
		base.Details = map[string]any{}
	}
	switch {
	case status == 404:
		return &NotFoundError{base}
	case status == 429:
		return &RateLimitError{base}
	case status == 401 || status == 403:
		return &AuthenticationError{base}
	case status == 400 || status == 422:
		return &ValidationError{base}
	default:
		return base
	}
}
