# norbix-go

Official Go SDK for [Norbix](https://norbix.ai). It mirrors the TypeScript,
Python, .NET, Dart, Kotlin and Swift SDKs: a shared transport (auth, scope,
environment and region headers, retries), full API and Hub endpoint coverage,
generated DTO structs, and an inbound webhook receiver with HMAC verification.

> Status: generated foundation. Endpoint methods accept/return JSON
> (`map[string]any` in, any `out` pointer) so you can decode into the generated
> DTO structs in `norbix/api/dtos` and `norbix/hub/dtos`.

## Install

```bash
go get github.com/norbix-code/sdk-go/v2/norbix
```

Requires Go 1.22+.

## Quick start

```go
package main

import (
	"context"
	"fmt"

	"github.com/norbix-code/sdk-go/v2/norbix"
	"github.com/norbix-code/sdk-go/v2/norbix/hub/dtos"
)

func main() {
	// Service-to-service: long-lived API key. Reads NORBIX_* env vars when fields are empty.
	c, err := norbix.New(norbix.Options{
		APIKey:    "sk_...",
		ProjectID: "proj_...",
	})
	if err != nil {
		panic(err)
	}
	defer c.Close()

	ctx := context.Background()

	// API call — decode straight into a generated DTO.
	var schemas map[string]any
	if err := c.API.Database.GetDatabaseSchemas(ctx, nil, &schemas); err != nil {
		panic(err)
	}
	fmt.Println(schemas)

	// API call with a path parameter and a typed result.
	var user dtos.UserDto
	_ = c.API.Membership.GetUser(ctx, "user_123", nil, &user)
}
```

### User-on-behalf-of (login)

```go
c, _ := norbix.New(norbix.Options{ProjectID: "proj_..."})
_, err := c.Login(ctx, norbix.LoginCredentials{UserName: "alice", Password: "...", RememberMe: true})
// subsequent calls use the bearer token returned by Login
```

### Sessions

- A project user's sign-in lives a sliding 12 hours. With `RememberMe: true`
  in `LoginCredentials` it lives a sliding 30 days. It never lives longer than
  90 days from the sign-in. `RememberMe` is false by default, and `Login`
  always sends it.
- "Sliding" means: once a token is past half its window, an answer carries a
  fresh token in the `norbix-session-token` header. The client puts it in
  place of its bearer token by itself and calls `Options.OnSessionToken`, so
  you can save the new token:

```go
c, _ := norbix.New(norbix.Options{
    ProjectID:      "proj_...",
    BearerToken:    savedToken,
    OnSessionToken: func(token string) { save(token) },
})
```

- The swap happens only when the call sent the client's own bearer token. An
  API key, a per-call token or an empty header value changes nothing.
  `c.BearerToken()` returns the token the client holds now.

### Client shapes

| Constructor | Access |
|-------------|--------|
| `norbix.New(opts)` | `c.API.<Module>.<Method>` / `c.Hub.<Module>.<Method>` |
| `norbix.NewAPI(opts)` | flat: `c.Database`, `c.Membership`, `c.Files`, ... |
| `norbix.NewHub(opts)` | flat: `c.Account`, `c.Email`, `c.Webhooks`, ... |

The notification modules (Email, Push, Sms) live on `c.Hub.Notifications`; every
Sms Hub route (34) has a method there, each proven against a local fake server in
`norbix/hub/sms_test.go` (verb + resolved path, no provider is ever contacted).

### Configuration

Every `Options` field falls back to an environment variable, then a default:

| Option | Env var | Default |
|--------|---------|---------|
| `ProjectID` | `NORBIX_PROJECT_ID` | required |
| `APIKey` | `NORBIX_API_KEY` | — |
| `BearerToken` | `NORBIX_BEARER_TOKEN` | — |
| `AccountID` | `NORBIX_ACCOUNT_ID` | — (no Hub method needs it: account routes work with a key or a bearer token; sign-up, invitations, regions and `VerifyAccount` need no token at all) |
| `Env` | `NORBIX_ENV` | `PROD` (no header sent) |
| `Region` | `NORBIX_REGION` | none |
| `BaseURLAPI` | `NORBIX_API_URL` | `https://api.norbix.ai` |
| `BaseURLHub` | `NORBIX_HUB_URL` | `https://hub.norbix.ai` |

Setting a `Region` sends the `nb-region` header and, on the default Hub URL,
composes the region as a subdomain: `https://nb-eu-germany.hub.norbix.ai`. API
calls do not get the region label: on the default API URL they go to the
project's own host (see [Project host](#project-host)). A custom base URL
gets no region subdomain.
Per-request env/region/token overrides and switching at runtime are available via
`c.SetEnv`, `c.SetRegion`, `c.SetBearerToken`, `c.SetScope`.

### Project host

Every API call of a project goes to the project's own host where the address
serves one, e.g. `https://pr-<32 hex>.api.norbix.ai`. The label is built from
the project id with no call
(`norbix.ProjectHostLabel("pr_5XvmrTA6JVggZdmEE5bGdm")` →
`pr-022c4aca9f9e4df787ab0a20c83c44b6`), and it follows `c.SetScope`.

Which address a project's API calls use, from the API base URL the client has
(`BaseURLAPI`, `NORBIX_API_URL`, or the default):

| base URL | calls go to |
|---|---|
| none (the default), `https://api.norbix.ai`, `https://nb-eu-germany.api.norbix.ai` | `https://pr-<hex>.api.norbix.ai` |
| a template, `https://{projectHostLabel}.api.example.com` | `https://pr-<hex>.api.example.com` |
| a project's host already, `https://pr-<hex>.api.example.com` | the same, with the current project's label |
| anything else (`https://api.example.com`, staging, localhost) | as given |

```go
project, shared := norbix.ProjectAPIBaseURL("https://{projectHostLabel}.api.example.com", "pr_5XvmrTA6JVggZdmEE5bGdm")
// project: https://pr-022c4aca9f9e4df787ab0a20c83c44b6.api.example.com
// shared:  https://api.example.com
```

An install on its own domain gives its template in `GET /v3/echo` →
`apiUrlTemplate` when it serves project hosts; put that as `BaseURLAPI` (or
`NORBIX_API_URL`). Without it the install's plain address is used as given.
The placeholder is `norbix.ProjectHostLabelPlaceholder`.

- The host has no region label, whatever `Region` is: the project's DNS record
  already points at its region. `nb-region` is still sent when a region is set.
- `norbix-project-id` is still sent on every call.
- Hub calls stay on `hub.norbix.ai` (or `<region>.hub.norbix.ai`, or your own
  Hub URL).
- The social sign-in link (`SocialSignInURL`, `BeginSocialSignIn`) starts on
  the project host too: the gateway runs the start and its callback there.
  (Before 2026-12 it was on the shared host, whose region gate refused a
  project of another region with `CM-ERRORS-PROJECTS-040`.)
- A project id that is not a Norbix project id (a test id such as `p1`) keeps
  the shared host, or `<region>.api.norbix.ai` with a region.

If an outgoing firewall allows hosts by name, allow `*.api.norbix.ai`.

### Errors

Failures return `*errors.Error` or a typed variant. Use `errors.As`:

```go
import norbixerr "github.com/norbix-code/sdk-go/v2/norbix/errors"

var e *norbixerr.Error
if errors.As(err, &e) {
	fmt.Println(e.HTTPStatus(), e.Code, e.Message)
	for _, item := range e.Errors {
		fmt.Println(item.ErrorCode, item.FieldName, item.Message)
	}
	_ = e.Body // the answer exactly as it arrived
}
```

Types: `AuthenticationError` (401/403), `NotFoundError` (404),
`RateLimitError` (429), `ValidationError` (400/422), base `Error` otherwise.
Idempotent verbs (GET/DELETE) retry on 429/5xx with exponential backoff.

`Error.RetryAfterSeconds` (`*int`) is the answer's `Retry-After` header in whole
seconds — the number itself, or the seconds until the HTTP date it names (never
below 0); nil when the header is absent or unreadable. `RateLimitError` also
has it as `RetryAfterSeconds()`. A 429 `CM-ERRORS-LOGGING-003` from
`API.Logs.WriteLogs` carries it: wait that long, then send again.

`Message` and `Code` are the gateway's own. The gateway puts them inside
`responseStatus.errors[]`, so the SDK reads that list first, takes the first
entry for `Message` / `Code`, and keeps every entry in `Errors`. Only when the
body has no `responseStatus` are the top-level `message` and `errorCode` read.
`Request failed (HTTP <status>)` with the code `HTTP_<status>` is the last
fallback, used when the body says nothing — a 500 page that is not JSON, say.

#### Breaking change — a refused call now returns an error

The gateway answers a business refusal (an unknown id, a rule that says no)
with **HTTP 200** and `responseStatus.isSuccess = false`. The SDK used to fill
`out` and return `nil`, so code carried on as if the call had worked. It now
returns a `*errors.Error` with `Status` 200 and the gateway's message and code.

If your code checked `out.ResponseStatus.IsSuccess` itself, check `err`
instead. Endpoints that answer with raw bytes rather than a document (file
download, the public file link — the ones you pass a `*[]byte` to) are not JSON
and are unchanged.

### Notifications: delivery state, attempts, retry the failed ones (gateway 2.3.9)

Every campaign notification row (`dtos.CampaignBatchNotificationDto` and its
Email / SMS / Push subtypes) now carries its delivery `State`
(`NotificationDeliveryState`: Pending, Sending, Retrying, Accepted, Failed,
Blocked, Cancelled), `StateChangedAt`, the send `Attempts`
(`[]*NotificationAttemptDto` — outcome, error category, provider ref, trigger),
the provider's `DeliveryEvents` (`[]*NotificationDeliveryEventDto` — Delivered,
Bounced, Complained, Rejected, Deferred) and the final `DeliveryOutcome`.
`CampaignStatsDto` adds `FailedRetryable` and `Cancelled`.

`c.Hub.Notifications.RetryFailedEmailNotifications(ctx, campaignID, req, &out)`,
`RetryFailedSmsNotifications` and `RetryFailedPushNotifications` re-send the
campaign's retryable failures (`POST …/campaigns/{Id}/retry-failed`). `req`
may carry `notificationIds`, `categories`, `includeAmbiguous` and an
`idempotencyKey`; the answer (`dtos.RetryFailed{Email,Sms,Push}NotificationsResponse`)
says how many were selected and skipped and whether the call was a replay.
`Skipped` is a map of reason to count. Besides the reasons for rows left out it can
carry `optedOut`, `compliance`, `undeliverable`: the people the send gates stopped during the
retry. Those keys are added to the stored answer later and are part of `Selected`.

Delivery events are opt-in per integration: `DeliveryEventsEnabled` plus
`SnsTopicArn` (AWS SES), `EventWebhookPublicKey` (SendGrid) or
`StatusCallbackUrl` (Twilio). `EmailProviderAzureCommunication` and
`dtos.AzureCommunicationEmailIntegrationRequest` (`Endpoint`, `AccessKey`,
`EventGridKey`) add Azure Communication Services as an email provider.

On the API, `dtos.AuthDto.CredentialVersion` says which password / passkey
generation a login holds; `ChangePassword` and `ConfirmPasswordReset` answer
with `dtos.CredentialChangedResponse` (`AuthId`, `CredentialVersion`) — pass
it as `out`.

E-mail verification for password sign-up (both public, no token needed):
`c.API.Membership.VerifyEmailAddress(ctx, map[string]any{"token": t}, &out)`
confirms the token from the verification link (`dtos.EmailAddressVerifiedResponse`:
`AuthId`, `VerifiedAtUtc`; a bad, expired or used link is
`CM-ERRORS-MEMBERSHIP-USERS-051`), and
`ResendEmailAddressVerification(ctx, map[string]any{"email": e}, nil)` sends a new
link and always answers OK. While the project blocks sign-in until the e-mail is
verified, a password sign-in answers 401 with `errors.CodeEmailNotVerified`
(`CM-ERRORS-MEMBERSHIP-USERS-052`); `errors.IsEmailNotVerified(err)` says so.

### Sign-in code (a code by e-mail after the password)

A project can ask every password sign-in for a 6-digit code sent to the login's
e-mail address. It is the project setting `RequireSignInEmailCode`:
`c.Hub.Membership.UpdateAuthorizationSettings(ctx, map[string]any{"setting": "RequireSignInEmailCode", "requireSignInEmailCode": true}, nil)`;
read it back as `RequireSignInEmailCode` on `dtos.MembershipAuthorizationViewDto`.
Saving is refused with `CM-ERRORS-MEMBERSHIP-USERS-060` when an environment has
no default e-mail integration or e-mail + password sign-in is off.

There are no extra routes. The first `Login` (right password, no code) fails
with `*errors.SignInCodeError`, `Kind` `errors.SignInCodeNeeded`: nobody is
signed in, a code is in the mailbox, and `SentTo` is the masked address to
show. Call `Login` again with the same user name and password plus
`SignInCode`. The same call without a code sends a new one (nothing new is sent
within 30 seconds). The SDK never keeps the password: hold it in memory only
while the code screen is open.

```go
import (
    stderrors "errors"

    "github.com/norbix-code/sdk-go/v2/norbix"
    norbixerr "github.com/norbix-code/sdk-go/v2/norbix/errors"
)

creds := norbix.LoginCredentials{UserName: "tom.baker@bookclub.example", Password: password}
_, err := c.Login(ctx, creds)

var codeErr *norbixerr.SignInCodeError
if stderrors.As(err, &codeErr) && codeErr.Kind == norbixerr.SignInCodeNeeded {
    showCodeScreen(codeErr.SentTo) // "to•••@bookclub.example"
}

// later, with the code the user typed:
creds.SignInCode = "123456"
_, err = c.Login(ctx, creds)
```

`*errors.SignInCodeError` is still an `*errors.AuthenticationError` and an
`*errors.Error` for `errors.As` (HTTP 401), so code that handles those keeps
working; `errors.IsSignInCode(err)` is the short check. Use `errors.As`, not a
type assertion, to read it.

| `Kind` | value | gateway code (HTTP 401) | what to do |
| --- | --- | --- | --- |
| `errors.SignInCodeNeeded` | `codeNeeded` | `errors.CodeSignInCodeNeeded` (`CM-ERRORS-MEMBERSHIP-USERS-055`) | ask for the code; `Method` is `EmailCode`, `SentTo` the masked address |
| `errors.SignInCodeWrong` | `wrongCode` | `errors.CodeSignInCodeWrong` (`…-056`) | wrong, used or older than 10 minutes: let the user type again or ask for a new code |
| `errors.SignInCodeLocked` | `locked` | `errors.CodeSignInCodeLocked` (`…-057`) | five wrong codes: code sign-in is locked for 30 minutes |
| `errors.SignInCodeTooMany` | `tooManyCodes` | `errors.CodeSignInCodeTooMany` (`…-058`) | five codes sent within 30 minutes: wait before asking for another |
| `errors.SignInCodeCannotSend` | `cannotSend` | `errors.CodeSignInCodeCannotSend` (`…-059`) | the project cannot send the e-mail right now |

### Email: stop a campaign, check a domain, read preferences from a link

`c.Hub.Notifications.StopEmailCampaign`, `GetEmailDisableDependencies` and `CheckEmailIntegrationDomainHealth` cover the Email campaign, module and integration checks; `c.Hub.Email.GetEmailPreferencesByLink(ctx, map[string]any{"token": t}, &out)` reads the preferences behind a signed unsubscribe link and needs no API key. To read one campaign message use `GetEmailCampaignBatchNotification(ctx, campaignID, batchID, notificationID, …)` (the `…/messages/{id}` methods were removed with their gateway route).

### Files: the biggest file a project accepts

`c.Hub.Files.UpdateFilesMaxUploadSize(ctx, map[string]any{"maxUploadSizeMb": 1024}, nil)` sets it for the whole
project, 1 to 5120 MB. A bigger upload is refused when it is committed. The current value is
`dtos.ProjectDto.MaxUploadSizeMb`; none means 500.

### Email: know who clicked (click ids)

`c.Hub.Notifications.UpdateEmailClickTracking(ctx, map[string]any{"enabled": true}, nil)` switches the
project's email click ids on (off by default; the current value is `dtos.ProjectDto.EmailClickTracking`).
Every web link of a marketing email then carries `?nblid=<id>`. Clicks come back only from sites you own:
your page, server logs or analytics hand the value back with `RecordEmailClicks`, 1 to 500 clicks a call:

```go
var out dtos.RecordEmailClicksResponse
err := client.Hub.Notifications.RecordEmailClicks(ctx, map[string]any{
	"clicks": []map[string]any{
		{"nblid": nblid, "url": pageURL, "clickedAt": "2026-11-11T10:00:00Z", "userAgent": ua},
	},
}, &out)
// out.Recorded, out.Duplicates, out.Flagged, out.Rejected, and out.Clicks[i]:
// Status recorded | duplicate | rejected, Reason not-valid | not-found | in-future,
// Flag suspected-scanner (FlagReason user-agent | too-soon | burst), CampaignId, NotificationId, LinkIndex, To.
```

The same click (nblid + url + clickedAt) sent again answers `duplicate`. A click id that is not valid is a
`rejected` row, not an error; 0 or more than 500 clicks is `CM-ERRORS-EMAILS-030`. A flagged click is kept
and also shows on the notification's status history (`dtos.NotificationStatusChangeEntryDto.Flag`, `FlagReason`).

### Notifications: provider id, languages, triggers that need attention

The gateway now **requires the provider integration id** when it creates a
campaign or saves a notification trigger. Email and Push campaigns take it
inside `campaign` (`"campaign": {"integrationId": …}`); an SMS campaign takes it
at the top level (`"integrationId"`, distinct from `"databaseIntegrationId"`):

```go
err := client.Hub.Notifications.CreateSmsCampaign(ctx, map[string]any{
    "templateId":    "stpl_123",
    "integrationId": "sms_int_123", // the SMS provider, required
    "deliveryType":  "PhoneNumbers",
    "phoneNumbers":  map[string]any{"recipientsSourceType": "PhoneNumbers", "phoneNumbers": []string{"+37060000000"}},
}, nil)
```

A trigger action (`dtos.TriggerActionEmailDto` / `PushDto` / `SmsDto`) carries
`integrationId` (required) and the optional `language` and `initiatorId`.

`client.Hub.Account.CheckProjectLanguages(ctx, projectId, req, &out)` lists the
templates that miss a project language — send a proposed `defaultLanguage` /
`languages` to check before `UpdateProjectLanguages`, or nothing to check the
current settings. `client.Hub.Triggers.GetTriggersNeedingAttention(ctx,
map[string]any{"triggerType": "Schema"}, &out)` lists the triggers whose last
run was stopped before sending (for example a template that misses a
language).

`client.Hub.Triggers.GetTriggerRuns(ctx, map[string]any{"triggerType": "Schema",
"triggerId": id}, &out)` lists one trigger's runs (30 days);
`GetTriggerRun(ctx, runId, map[string]any{"triggerType": "Schema"}, &out)` reads
one, and the type is required. A trigger or scheduler task save takes
`executionIdentityId`: an id from `client.Hub.Membership.GetExecutionIdentities`,
or empty for the default identity. `CreateExecutionIdentity` makes one, and
`Triggers.CheckTriggerExecutionIdentity` says what it lacks for an action.
`Triggers.GetTriggerDefinition(ctx, id, map[string]any{"triggerType": "Files"},
&out)` reads one trigger in the shape its save takes (a Schema trigger also
needs `schemaId`), and `Triggers.TestTriggerPreExecuteCode(ctx, map[string]any{
"code": "return New.status == \"published\";", "triggerType": "Schema",
"newRecord": "{\"status\":\"published\"}"}, &out)` tries a trigger's pre-action
code on a sample record without saving anything. AI triggers (credits and quota
events) live on `client.Hub.Ai.SaveAiProjectTrigger` / `GetAiProjectTriggers` /
`GetAiProjectTrigger` / `EnableAiProjectTrigger` / `DisableAiProjectTrigger` /
`DeleteAiProjectTrigger` — `"type": "Ai"`, `"when"` one of OnCreditsWarning,
OnCreditsExhausted, OnQuotaWarning, OnQuotaExhausted. A Code action is
`dtos.TriggerActionCodeDto{FunctionRef: &dtos.FunctionRefDto{IntegrationId,
FunctionId}, InvocationType}`; a Workflow action is
`dtos.TriggerActionWorkflowDto{WorkflowRef, Payload}` — every host's save in
`norbix/hub/triggers_routes_test.go`.
`dtos.TriggerActionCodeDto` and `dtos.TriggerActionMarketplaceDto` no longer carry
`RunAsUserId`. Every template update answers `dtos.IdResponse` with `Warnings`.

### SMS: Account users audience, campaign id filter; subject removed

- An SMS campaign can go to the **account owner and team members**:
  `"deliveryType": "AccountUsers"` with
  `"accountUsers": {"recipientsSourceType": "AccountUsers", "recipients": [<account user ids>]}`
  (`dtos.SmsToAccountUsersDeliverySettingsDto`). Each member gets it on the
  phone saved with `client.Hub.Account.UpdateMyAccountUserPhone`; members
  without a phone are skipped. See [docs/hub/account.md](./docs/hub/account.md#your-account-user-and-the-team).
- `GetSmsCampaigns` takes `"campaignId"` to return only that campaign.
- An SMS template has a body only: `dtos.SmsMessageContentDto` has no
  `Subject` any more, and neither do SMS campaign messages (Email and Push
  messages keep theirs).
- `dtos.SmsCampaignDto.CreatedById` says who created the campaign.

### Membership: users, settings and service-user API keys

- Users (contacts) on both hosts: `GetAllContacts`, `CreateContact`,
  `GetContact`, `UpdateContact`, `DeleteContact`, `MergeContacts`,
  `RepairContactRoles`, `Add/Remove/PromoteContactIdentity`,
  `ClearContactBounce(ctx, contactId, "Email", …)` and `GetUserAiPlan` (the
  plan a user has now; plans are given by role) live on
  `client.Hub.Membership` and on `client.API.Membership` (a project API key
  calls the API host). `ImportUsers` and `RepairLoginProjectIds` are Hub only.
- Settings: `GetAuthenticationSettings`, `GetAuthorizationSettings` and
  `UpdateAuthorizationSettings` read and save the Membership settings tabs next
  to `UpdateAuthenticationSettings` and `UpdatePasswordComplexity`.
- Membership e-mail tokens: `GetMembershipEmailBindings(ctx, map[string]any{"setting":
  "Welcome", "templateId": "tmpl_…"}, &out)` lists each token of the template as
  Auto / NeedsValue / NotAvailable; save the values with `UpdateAuthorizationSettings`
  (`"setting": "RegistrationTemplate"`, `"welcomeEmailTemplate"`, `"bindings"`, or
  `"setting": "EmailBindings"` with `"bindingsEvent"`). A token left without a value
  refuses the save (CM-ERRORS-MEMBERSHIP-060).
- Membership trigger event values: `GetMembershipTriggerEventValues` lists, per
  trigger event, the values it carries by name (`User.Email` with resolver `New` …)
  for a trigger action's token bindings. `Notifications.GetMjml` takes
  `triggerSubjectUserId` / `triggerSubjectBeforeUserId` to preview such an e-mail for
  a simulated user.
- A service user's API keys: `ListServiceUserApiKeys(ctx, userId, …)`,
  `IssueServiceUserApiKey(ctx, userId, map[string]any{"name": "ci", "scopes":
  []string{"database:read"}}, &out)` (the key text is in the answer once) and
  `DeleteServiceUserApiKey(ctx, userId, keyId, …)`.
- `client.API.Membership.FinishInvitation` completes an invitation (sign-in
  optional) and `SendTestPasswordReset` sends a test reset email.
- The marketing choice: `SaveEmailUser`, `SaveUserNameUser`, `SavePhoneUser`
  (and the other sign-up calls), `FinishInvitation` and each `ImportUsers` row
  take `"marketingOptIn": true` when the person agreed to news and offers. Leave
  it out and the person starts with marketing off. Transactional e-mails always
  go. In the typed requests it is `MarketingOptIn *bool` (on `dtos.SaveNewUser`,
  the base of every sign-up request), so nil is left out.
- A typed list on a read now goes on the query one value per item
  (`"roleNames": []string{"Editor","User"}` → `roleNames=Editor&roleNames=User`);
  before, only `[]any` did and a `[]string` went as `"[Editor User]"`.

### Membership: social sign-in and link identity

Project users can sign in with Google, Apple, Microsoft, GitHub, Facebook, X or
Okta. The project's enabled providers are in the public config
(`client.API.Public.GetPublicProjectConfig` → `auth.socialSignIn`:
`provider`, `displayName`, `startPath`, `startUrl`, `callbackUrl` —
`dtos.PublicSocialSignInDto`).

How it runs: the browser goes to the **start URL** on the project's own API
host (`https://pr-<32 hex>.api.norbix.ai/v3/membership/auth/social/<provider>?projectId=…`),
the gateway sends it to the provider, the provider sends it back to the
gateway's callback, and the gateway sends it to **your return page** with
`?code=…&provider=…` (or `?error=…`). Your server trades the code for a token
with one call. The code lasts 2 minutes and works once.

#### Web app with a server (net/http, Gin, Echo, …)

`BeginSocialSignIn` / `CompleteSocialSignIn` do the whole job with PKCE:

```go
m := client.API.Membership
// session(r) stands for your own server-side session store (gorilla/sessions, scs, …).

// GET /login/google — send the browser to the start URL, keep the verifier in the session.
http.HandleFunc("/login/google", func(w http.ResponseWriter, r *http.Request) {
	start, err := m.BeginSocialSignIn("google", "https://app.example.com/oauth/callback")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	session(r).Set("norbix_pkce", start.CodeVerifier) // your server-side session; never a URL
	http.Redirect(w, r, start.URL, http.StatusFound)
})

// GET /oauth/callback — the return page: trade the code.
http.HandleFunc("/oauth/callback", func(w http.ResponseWriter, r *http.Request) {
	verifier := session(r).Pop("norbix_pkce")
	res, err := m.CompleteSocialSignIn(r.Context(), r.URL.RawQuery, verifier, "")
	if err != nil { // a refused exchange: CM-ERRORS-MEMBERSHIP-051 / -058
		http.Redirect(w, r, "/login?error=exchange_failed", http.StatusFound)
		return
	}
	if res.Error != "" {
		http.Redirect(w, r, "/login?error="+url.QueryEscape(res.Error), http.StatusFound)
		return
	}
	// res.Token: BearerToken (14 days, no refresh token), UserId, DisplayName, ExpiresAt.
	// Keep it in your own session; call Norbix as the user with that bearer token.
	session(r).Set("norbix_token", res.Token.BearerToken)
	http.Redirect(w, r, "/", http.StatusFound)
})
```

- `BeginSocialSignIn(provider, returnURL)` → `api.SocialSignInStart{URL, CodeVerifier}`.
  The URL carries the project id, a non-PROD env, `returnUrl` and the PKCE
  `codeChallenge`. No call. There are no OAuth modes any more.
- `CompleteSocialSignIn(ctx, returnURLOrQuery, codeVerifier, provider)` reads
  `code`, `provider`, `intent`, `error` from the return URL (or only its
  query) and gives an `api.SocialSignInResult` with exactly one of: `Token`
  (signed in, `SignedIn()`), `Error` (no call made), or `LinkCode` (an
  `intent=link` return; no call made — finish it with `LinkIdentity`, below).
  No code and no error is `Error == "no_code"`. A refused exchange is an error
  (`*errors.Error`, codes below). `provider` is used only when the return names none.
- `returnURL` must be absolute `https` (`http` only on `localhost`) with its
  origin in the project's allowed origins (CORS), or exactly one of the
  project's **app return addresses** (Membership → App return addresses, e.g.
  `myapp://auth/callback`; set them with
  `client.Hub.Membership.UpdateAppReturnUrls(ctx, map[string]any{"urls": []string{…}}, nil)`,
  a full replace; read them in `GetAuthenticationSettings` → `result.appReturnUrls`).
  `""` comes back to the environment's Admin Portal `/oauth/callback`. A
  refused `returnUrl` sends the browser to the portal's `/oauth/callback` with
  `error=return_url_not_allowed` (JSON `CM-ERRORS-MEMBERSHIP-052` when there
  is no portal).
- Keep the verifier on the server (the session). The start is also tied to the
  browser by a short `HttpOnly` cookie, so the return must come back in the
  same browser.
- The building blocks are still public: `SocialSignInURL(provider, returnURL)`,
  `SocialSignInURLWithOptions` (with `CodeChallenge`), `api.NewPKCE()` (S256)
  and `ExchangeSocialSignInCode(ctx, provider, {"code", "codeVerifier"}, &dtos.SocialSignInTokenResponse{})`.
  `api.ParseSocialSignInReturn(url)` only reads a return URL.
- A plain link works too: `startUrl` from the public config plus
  `&returnUrl=…` (no PKCE). Then call `CompleteSocialSignIn(ctx, query, "", "")`:
  a code started without a challenge must be exchanged without a verifier.
- The exchange sends no credentials, even when the client has a key or a JWT:
  the gateway refuses an old token on any route, and the exchange is how a
  user signs in again.

#### The merge step: a password account with the same e-mail

A person signs up with e-mail + password in a project that does not verify
e-mails, then presses "Continue with Google" with the same e-mail. Instead of
the dead end `email_in_use`, a trusted provider (Google, Apple, Facebook,
GitHub) gets `merge_required` with a short-lived **ticket** (5 minutes, 5
password tries). The app asks for the existing account's password once and
calls `MergeSocialSignIn`: the e-mail is marked verified, the provider is
linked and the person is signed in with the same token as the exchange.

On the web the return page gets `?error=merge_required&provider=google&ticket=…&email=o%2A%2A%2A%40example.com`
(no code). `CompleteSocialSignIn` makes no call and hands the kept PKCE
verifier back in `res.Merge`:

```go
// GET /oauth/callback — the return page, as above, plus the merge step.
res, err := m.CompleteSocialSignIn(r.Context(), r.URL.RawQuery, verifier, "")
if err == nil && res.MergeRequired() {
	// res.Merge: Provider, Ticket, Email (masked, "o***@example.com"), CodeVerifier (the one you kept).
	// Keep ticket + verifier in your own session, never in a URL; show a password form with res.Merge.Email.
	session(r).Set("norbix_merge", res.Merge)
	http.Redirect(w, r, "/login/merge", http.StatusFound)
	return
}

// POST /login/merge — the person typed the password of the existing account.
merge := session(r).Get("norbix_merge").(*api.SocialMergeRequired) // keep it: the ticket allows 5 tries
token, err := m.MergeSocialSignIn(r.Context(), merge.Provider, api.MergeSocialSignInInput{
	Ticket:       merge.Ticket,
	Password:     r.FormValue("password"),
	CodeVerifier: merge.CodeVerifier, // "" for a native ID-token sign-in
})
if left, wrong := api.MergeAttemptsLeft(err); wrong {
	// CM-ERRORS-MEMBERSHIP-069: wrong password, `left` tries on this ticket.
	if left == 0 {
		session(r).Delete("norbix_merge") // the ticket is spent: start the sign-in again
	}
	http.Redirect(w, r, "/login/merge?wrong=1", http.StatusFound)
	return
}
if err != nil { // -070 ticket invalid (start again), -054 locked / blocked
	session(r).Delete("norbix_merge")
	http.Redirect(w, r, "/login?error=merge_failed", http.StatusFound)
	return
}
session(r).Delete("norbix_merge")
// token.BearerToken, token.UserId, token.DisplayName — the person is signed in; both ways work from now on.
```

On a phone the ID-token route answers HTTP 409 `CM-ERRORS-MEMBERSHIP-068`
(`context`: `Reason` `merge_required`, `Provider`, `Email`, `Ticket`,
`NextStep`); `api.MergeRequiredOf(err)` reads it:

```go
token, err := m.SignInWithIdToken(ctx, "google", api.IDTokenSignIn{IDToken: idToken, RawNonce: nonce.Raw})
if merge, ok := api.MergeRequiredOf(err); ok {
	// ask the phone for the password of merge.Email, then:
	token, err = m.MergeSocialSignIn(ctx, merge.Provider, api.MergeSocialSignInInput{Ticket: merge.Ticket, Password: password})
}
```

- `MergeSocialSignIn(ctx, provider, api.MergeSocialSignInInput{Ticket, Password, CodeVerifier, Mode})`
  → `*dtos.SocialSignInTokenResponse`. Sends no credentials. `CodeVerifier`
  is required when the web start had a `codeChallenge` and must be left `""`
  for an ID-token sign-in; `Mode` is `""`/`token`, `session` or
  `browserSession`, as on the exchange. The SDK never keeps the password.
- Errors (`*errors.Error`, constants in `norbix/errors`):
  `CodeSocialMergeWrongPassword` (401, `-069`; `api.MergeAttemptsLeft(err)`
  gives the tries left, each one also counts toward the account's lockout),
  `CodeSocialMergeTicketInvalid` (400, `-070`: unknown, spent, expired,
  another provider, or a wrong / missing verifier — start the sign-in again),
  `-054` (`account_locked`, `user_blocked`), `-065` (bad mode; the ticket is
  not touched). Every one carries `context.Reason` and `context.NextStep`.
- An older gateway has no merge route (404) and still answers `email_in_use`.

#### The redirect URI to register at the provider

Register the callback Norbix shows, not your return page, in the provider's
console (Google: "Authorized redirect URIs"; Apple: the Services ID "Return
URLs", plus that host under "Domains and Subdomains"). When the environment
has an Admin Portal address, it is the portal's
`https://<portal>/auth/social/<provider>/callback`; otherwise the project host:

```
https://pr-<32 hex>.api.norbix.ai/v3/membership/auth/social/<provider>/callback/<projectId>/<ENV>
```

One per environment that signs users in (`PROD`, `TEST`, …). Read it, ready to
copy, from Cloud (each integration), from the Hub
(`client.Hub.Membership.GetMembershipIntegration` → `item.callbackUrl`,
`dtos.MembershipIntegrationDto.CallbackUrl`) or from the public config
(`auth.socialSignIn[].callbackUrl`). An environment with no integration of its
own uses the PROD one, so the PROD OAuth client must also register that
environment's URI.

#### Errors

On the return page (`error=`): `access_denied` (or another provider error),
`email_in_use`, `merge_required` (with `ticket=` and `email=`: the merge step,
above), `invite_only`, `user_blocked`, `state_mismatch` (the return
came back in another browser, or the cookie was lost),
`return_url_not_allowed`, `provider_not_available`,
`integration_not_configured`, `provider_error`, `account_not_ready`,
`no_users_database`, `sign_in_refused`, `no_code`.

At the start (JSON, the browser shows it): `-052` (`returnUrl` refused, or
none sent, and the environment has no Admin Portal), `-059` (the challenge is
not a 43-character S256).

From the exchange: `CM-ERRORS-MEMBERSHIP-051` (code used, expired or
unknown), `-058` (PKCE: `context.Reason` `verifier_missing`, `verifier_wrong`
or `challenge_missing`; the code is used up — start again). From the
ID-token route: `-068` (409, the merge step: `context.Ticket`, `Provider`,
`Email`; a web sign-in gets `error=merge_required` on the return page
instead). From the merge: `-069` (401, wrong password,
`context.AttemptsLeft`), `-070` (400, ticket invalid). From the link:
`-055` (409, the provider account belongs to another user), `-056` (403, not
yourself).

#### Link another provider to the signed-in user

```go
var start dtos.StartLinkIdentityResponse
linkPKCE, err := api.NewPKCE()
err = m.StartLinkIdentity(ctx, "usr_…", map[string]any{"provider": "github",
	"returnUrl": "https://app.example.com/settings", "codeChallenge": linkPKCE.CodeChallenge}, &start)
// send the browser to start.AuthorizeUrl; it comes back with ?code=…&provider=github&intent=link
back, err := m.CompleteSocialSignIn(ctx, returnURL, linkPKCE.CodeVerifier, "") // back.LinkCode, no call
err = m.LinkIdentity(ctx, "usr_…", map[string]any{"code": back.LinkCode, "codeVerifier": linkPKCE.CodeVerifier}, nil)
```

`LinkIdentity` takes `{"code": …}` (the link code); the old `provider` /
`providerToken` body is gone.

#### Native apps: sign in with a provider ID token

A phone app signs in with the provider's own SDK (Sign in with Apple, Google
Sign-In / Credential Manager, Facebook, Microsoft, Okta) and gets an ID token.
When the app sends that token to **your server**, the server calls
`SignInWithIdToken`. Norbix checks the token's signature, issuer, audience
(your app), expiry and nonce, uses it once, and answers the same token as the
code exchange:

```go
// On the server, before the phone asks the provider (or on the phone itself):
nonce, err := api.NewNonce() // nonce.Raw → back to Norbix; nonce.Hashed → Apple's request.nonce
// … the phone signs in and posts idToken (+ Apple's first-time name) to your server …
token, err := client.API.Membership.SignInWithIdToken(ctx, "apple", api.IDTokenSignIn{
	IDToken:    idToken,
	RawNonce:   nonce.Raw,
	GivenName:  givenName,  // Apple only, first sign-in only
	FamilyName: familyName,
})
// token.BearerToken, token.UserId, token.DisplayName, token.ExpiresAt
```

- Providers: `google`, `apple`, `microsoft`, `okta`, `facebook`. GitHub and X
  have no ID token: use the browser way (`BeginSocialSignIn` with an app
  return address).
- `RawNonce` is required when the token carries a nonce. Pass
  `api.HashNonce(raw)` (lower-case SHA-256 hex) to Apple and the raw value to
  Google. A token with a nonce works once.
- Facebook on Android: send `AccessToken` instead of `IDToken`.
- Google: the token's audience may be the web client id or one of the
  integration's `nativeClientIds` (the iOS / Android OAuth client ids, saved
  on the Google integration).
- The call sends no credentials. The generated
  `SignInWithSocialIdToken(ctx, provider, map[string]any{…}, &out)` is the
  same route without the typed input.
- Errors (`*errors.Error`): `CM-ERRORS-MEMBERSHIP-063` (token refused,
  `meta.Reason`), `-049` (provider not offered), `-054` (refused:
  `email_in_use`, `invite_only`, …), `-068` (409, `merge_required`: the
  e-mail belongs to an unverified password account — `api.MergeRequiredOf(err)`
  gives the ticket; see "The merge step" above).

### Database: nested fields, expanded references, files by id

- A schema may hold `object` and `array` fields at any depth
  (`dtos.ObjectFieldDto`, `dtos.ArrayFieldDto`); the nested value is just
  part of the record's JSON text. `"arrayFilters"` on `UpdateOne` /
  `UpdateMany` (Api) and `UpdateOneRecord` / `UpdateManyRecords` (Hub)
  changes one element of a nested array in place.
- `"expandReferences": true` on `Find` / `FindOne` / `FindOwn` (Api) and
  `FindRecords` / `FindOneRecord` (Hub) returns every reference field as
  `{id, display}` — decode it into `api.ExpandedReference` /
  `hub.ExpandedReference`. One unreadable linked source refuses the read
  with `CM-ERRORS-DATABASE-056`.
- `c.API.Files.GetFileById(ctx, filesIntegrationID, id, nil, &out)` and
  `c.Hub.Files.GetFileById(ctx, map[string]any{"filesIntegrationId": …, "id": …}, &out)`
  read a file by the id a listing returned (`nbfl_…`) — the id a record's
  file field stores. Same response as `GetFileInfo` / `GetFile`.
- `c.API.Files.GetFileCopies(ctx, filesIntegrationID, id, nil, &out)` and
  `c.Hub.Files.GetFileCopies(ctx, map[string]any{"filesIntegrationId": …, "id": …}, &out)`
  list the copies Norbix made of a picture (the resized pictures of
  `images.resize`): `dtos.GetFileCopiesResponse.Copies`, each a
  `dtos.FileCopyDto` with `File` (id, path, size) and `Variant`
  (e.g. `"medium"`). Read-only.
- Record validation refusals now carry one code per keyword
  (`CM-ERRORS-DATABASE-039` … `-056`); see
  [docs/hub/database.md](docs/hub/database.md#errors-to-expect).

## Working with terms

A **taxonomy** is a named tree of **terms** (labels). A term can have one parent (a clean hierarchy) or several parents (the same item under many categories). Pick the call that matches what you want:

| I want to… | Call | Returns |
| --- | --- | --- |
| Get a taxonomy's terms as a flat list | `FindTerms` | a paginated `list` of terms |
| Get only the children of one term | `FindTermsChildren` | a `list` of child terms (direct + multi-parent) |
| Get a taxonomy's terms as a ready-made tree | `FindTermTree` | a `tree` of nested term nodes |
| Get the taxonomy structure (e.g. Countries → Cities) | `FindTaxonomyTree` | a `tree` of taxonomy nodes |

The examples below all use one example `services` taxonomy shaped like this:

```text
Indoors
  └─ Air conditioning
       └─ Wall-mounted
Outdoors
  └─ Solar panels
```

### List a taxonomy's terms (flat)

**Goal:** show every term of `services` in a simple list, in display order.

```go
var out map[string]any
if err := c.API.Database.FindTerms(ctx, "services", nil, &out); err != nil {
	panic(err)
}
```

```json
{
  "list": {
    "items": [
      { "id": "term_indoors",   "taxonomyName": "services", "parentId": null,           "order": 1, "name": "Indoors" },
      { "id": "term_air_con",   "taxonomyName": "services", "parentId": "term_indoors", "order": 1, "name": "Air conditioning" },
      { "id": "term_wall",      "taxonomyName": "services", "parentId": "term_air_con", "order": 1, "name": "Wall-mounted" },
      { "id": "term_outdoors",  "taxonomyName": "services", "parentId": null,           "order": 2, "name": "Outdoors" },
      { "id": "term_solar",     "taxonomyName": "services", "parentId": "term_outdoors","order": 1, "name": "Solar panels" }
    ],
    "hasMore": false, "hasPrevious": false, "startingAfter": null, "endingBefore": null
  },
  "responseStatus": { "isSuccess": true }
}
```

The list is flat — every term is one row, with its `parentId` telling you where it sits. The nesting is not built for you here (use `FindTermTree` for that).

### List only top-level terms (filtered)

**Goal:** show just the roots (no parent) — for the first level of a menu.

```go
var out map[string]any
if err := c.API.Database.FindTerms(ctx, "services", map[string]any{"filter": "{ \"parentId\": null }"}, &out); err != nil {
	panic(err)
}
```

```json
{
  "list": {
    "items": [
      { "id": "term_indoors",  "taxonomyName": "services", "parentId": null, "order": 1, "name": "Indoors" },
      { "id": "term_outdoors", "taxonomyName": "services", "parentId": null, "order": 2, "name": "Outdoors" }
    ],
    "hasMore": false, "hasPrevious": false, "startingAfter": null, "endingBefore": null
  },
  "responseStatus": { "isSuccess": true }
}
```

`filter` is an optional MongoDB filter, ANDed with the taxonomy. Use it to fetch one level at a time (lazy tree loading) or to find terms by any field.

### Get a term's children

**Goal:** the user expanded *Indoors* — load what is directly under it.

```go
var out map[string]any
if err := c.API.Database.FindTermsChildren(ctx, "services", "term_indoors", nil, &out); err != nil {
	panic(err)
}
```

```json
{
  "list": {
    "items": [
      {
        "id": "term_air_con",
        "taxonomyName": "services",
        "parentId": "term_indoors",
        "order": 1,
        "name": "Air conditioning",
        "multiParents": [
          { "taxonomyId": "tax_service_types", "parentId": "term_indoors",          "name": "Indoors" },
          { "taxonomyId": "tax_service_types", "parentId": "term_energy_efficient", "name": "Energy efficient" }
        ]
      }
    ],
    "hasMore": false, "hasPrevious": false
  },
  "responseStatus": { "isSuccess": true }
}
```

This returns **both** direct children (their `parentId` is `term_indoors`) **and** multi-parent children (terms that list `term_indoors` in `multiParents`). Parent names are already resolved, so no second lookup.

### Multi-parent: one product in several categories

**Goal:** in a `products` taxonomy, a *Relaxing massage oil* belongs to *For couples*, *Gift ideas*, **and** *Body care*. Listing the children of **any** of those categories returns it.

```go
var out map[string]any
if err := c.API.Database.FindTermsChildren(ctx, "products", "term_gift_ideas", nil, &out); err != nil {
	panic(err)
}
```

```json
{
  "list": {
    "items": [
      {
        "id": "term_relaxing_oil",
        "taxonomyName": "products",
        "name": "Relaxing massage oil",
        "multiParents": [
          { "taxonomyId": "tax_categories", "parentId": "term_for_couples", "name": "For couples" },
          { "taxonomyId": "tax_categories", "parentId": "term_gift_ideas",  "name": "Gift ideas" },
          { "taxonomyId": "tax_categories", "parentId": "term_body_care",   "name": "Body care" }
        ]
      }
    ],
    "hasMore": false, "hasPrevious": false
  },
  "responseStatus": { "isSuccess": true }
}
```

One product, three category links — no duplicate listings. The same product would also come back from the children of `term_for_couples` and `term_body_care`.

### Get the whole term tree in one call

**Goal:** render the full `services` tree at once, already nested.

```go
var out map[string]any
if err := c.API.Database.FindTermTree(ctx, "services", nil, &out); err != nil {
	panic(err)
}
```

```json
{
  "tree": [
    {
      "id": "term_indoors",
      "name": "Indoors",
      "order": 1,
      "children": [
        {
          "id": "term_air_con",
          "name": "Air conditioning",
          "order": 1,
          "children": [
            { "id": "term_wall", "name": "Wall-mounted", "order": 1, "children": null }
          ]
        }
      ]
    },
    {
      "id": "term_outdoors",
      "name": "Outdoors",
      "order": 2,
      "children": [
        { "id": "term_solar", "name": "Solar panels", "order": 1, "children": null }
      ]
    }
  ],
  "responseStatus": { "isSuccess": true }
}
```

Roots are in `tree`; each node carries its own `children`; a leaf has `children: null`. The tree arrives ready to render — no client-side tree building.

### Get only a sub-tree, capped by depth

**Goal:** start from *Indoors* and go at most 2 levels deep.

```go
var out map[string]any
if err := c.API.Database.FindTermTree(ctx, "services", map[string]any{"rootTermId": "term_indoors", "depth": 2}, &out); err != nil {
	panic(err)
}
```

```json
{
  "tree": [
    {
      "id": "term_indoors",
      "name": "Indoors",
      "order": 1,
      "children": [
        { "id": "term_air_con", "name": "Air conditioning", "order": 1, "children": null }
      ]
    }
  ],
  "responseStatus": { "isSuccess": true }
}
```

With `depth` 2 you get *Indoors* (level 1) and *Air conditioning* (level 2); *Wall-mounted* (level 3) is cut off, so *Air conditioning* shows `children: null`.

### Get the taxonomy structure tree — without terms

**Goal:** see how taxonomies relate to each other (e.g. a `Cities` taxonomy whose parent is `Countries`), structure only.

```go
var out map[string]any
if err := c.API.Database.FindTaxonomyTree(ctx, nil, &out); err != nil {
	panic(err)
}
```

```json
{
  "tree": [
    {
      "viewId": "txn_countries",
      "taxonomyName": "Countries",
      "taxonomySlug": "countries",
      "parentId": null,
      "children": [
        { "viewId": "txn_cities", "taxonomyName": "Cities", "taxonomySlug": "cities", "parentId": "txn_countries", "children": null, "terms": null }
      ],
      "terms": null
    }
  ],
  "responseStatus": { "isSuccess": true }
}
```

This is the **taxonomy** tree, not the term tree: nodes are taxonomies. Every `terms` is `null` because we did not ask for terms.

### Get the taxonomy structure tree — with terms

**Goal:** same structure, but also pull each taxonomy's terms in the same call.

```go
var out map[string]any
if err := c.API.Database.FindTaxonomyTree(ctx, map[string]any{"includeTerms": true}, &out); err != nil {
	panic(err)
}
```

```json
{
  "tree": [
    {
      "viewId": "txn_countries",
      "taxonomyName": "Countries",
      "taxonomySlug": "countries",
      "parentId": null,
      "terms": [
        { "id": "term_lt", "name": "Lithuania", "order": 1, "children": null },
        { "id": "term_lv", "name": "Latvia",    "order": 2, "children": null }
      ],
      "children": [
        {
          "viewId": "txn_cities",
          "taxonomyName": "Cities",
          "taxonomySlug": "cities",
          "parentId": "txn_countries",
          "terms": [
            { "id": "term_vilnius", "name": "Vilnius", "order": 1, "children": null },
            { "id": "term_kaunas",  "name": "Kaunas",  "order": 2, "children": null }
          ],
          "children": null
        }
      ]
    }
  ],
  "responseStatus": { "isSuccess": true }
}
```

Now each taxonomy node's `terms` holds that taxonomy's full term tree (same shape as `FindTermTree`) — *Countries* carries its countries, *Cities* carries its cities.

> Every term-reading call also accepts an optional `databaseIntegrationId` key in the request map to target a non-default database.

## Payment orders and checkout

`c.API.Payments` takes a payment on the project: a payment order is what a
buyer pays for (lines priced in minor units, a merchant reference, a price
version), and a checkout sends the buyer to the provider (Montonio, …).

| Method | Route |
| --- | --- |
| `CreatePaymentOrder(ctx, req, &out)` | `POST /{version}/payments/orders` → `{id: "ord_…"}` |
| `GetPaymentOrder(ctx, id, nil, &out)` | `GET /{version}/payments/orders/{Id}` → `{item: order}` |
| `GetPaymentOrders(ctx, req, &out)` | `GET /{version}/payments/orders` (query `buyerUserId`, `merchantReference`, `status`) → `{list: {items, …}}` |
| `StartPaymentCheckout(ctx, id, req, &out)` | `POST /{version}/payments/orders/{Id}/checkout` → `{checkout, reused, order}` |

```go
var created struct{ ID string `json:"id"` }
err := c.API.Payments.CreatePaymentOrder(ctx, map[string]any{
	"buyerUserId":       userID,
	"merchantReference": "ad-1042-promo-1",
	"idempotencyKey":    "ad-1042-promo-1", // same body + same key → same id
	"currency":          "EUR",
	"priceVersion":      "2026-10-01",
	"lines":             []any{map[string]any{"sku": "star-day", "title": "Star × day", "quantity": 21, "unitAmountMinor": 30}},
	"metadata":          map[string]string{"adId": "ad_1042"},
}, &created)

var started struct {
	Checkout struct{ PaymentURL string `json:"paymentUrl"` } `json:"checkout"`
	Reused   bool `json:"reused"`
}
err = c.API.Payments.StartPaymentCheckout(ctx, created.ID, map[string]any{
	"integrationId": montonioIntegrationID,
	"returnUrl":     "https://shop.example.com/orders/return",
}, &started)
// redirect the buyer to started.Checkout.PaymentURL
```

When the provider confirms the payment the order becomes `Paid`, and a webhook
destination or a Code function hears `payments.order.paid` (also
`…partially_refunded`, `…refunded`, `…reversed`, `…expired`). Decode the
webhook payload with `webhooks.DecodePayload[norbix.PaymentOrderEvent]`, or read
`event.AsPaymentOrder()` in a Code function; de-duplicate on `OrderEventID`.

Debugging a payment trigger: `c.Hub.Payments.GetPaymentsWebhookRuns(ctx, req, &out)` lists the received gateway webhooks (30 days; filters `integrationId`, `eventName`, `triggerId`, `outcome` = applied / ignored / refused / failed, `fromUtc`, `toUtc`, cursor paging) and `GetPaymentsWebhookRun(ctx, "pwr_…", nil, &out)` reads one: the fact, Norbix's answer, the order change, every trigger's action outcome and the masked raw call (7 days).

Testing a Neopay or Montonio integration with real money: `c.Hub.Payments.StartPaymentsIntegrationTestPayment(ctx, map[string]any{"integrationId": id, "returnUrl": "https://…"}, &out)` opens a 0.01 test payment and answers `payUrl` (open it to pay), `reference`, `amountMinor` and `currency`; other providers answer `CM-ERRORS-PAYMENTS-014`. Saving an integration again with an empty secret keeps the saved one.

## Saved secrets of an integration

`c.Hub.Integrations.GetIntegrationSecrets(ctx, integrationID, map[string]any{"env": "TEST"}, &out)`
(`dtos.GetIntegrationSecretsResponse`) lists which secrets of an integration of any module are saved
(`IsSet`) and which may be removed (`IsOptional`) — never a value. Remove optional ones with
`c.Hub.Integrations.RemoveIntegrationSecrets(ctx, integrationID, map[string]any{"keys": []string{"webhookSigningSecret"}}, &out)`;
a needed key answers `CM-ERRORS-SECRETS-012` and nothing changes.

## Keyless cloud connections

The AWS (S3, SES, Lambda) and Azure (Blob, Communication Services, Functions)
save requests take `authMode` (`dtos.CloudAuthModeKeyless`, the gateway default
when left empty, or `dtos.CloudAuthModeAccessKey`). Keyless stores no secret:
call `c.Hub.Integrations.GetKeylessIntegrationSetup(ctx, map[string]any{"module": "files", "cloud": "aws"}, &out)`
(`dtos.GetKeylessIntegrationSetupResponse`: integration id, issuer, subject,
audience, `available` / `unavailableReason`, the setup script), run the script
in the cloud account, then save with the same integration id and the role ARN
(AWS) or tenant + client id (Azure). A key mode needs `acceptKeyRisk: true`, or
the save is refused (`CM-ERRORS-INTEGRATIONS-034`).
`out.Templates` — templates: ready CloudFormation / Bicep / Terraform files for this integration (`Kind`, `FileName`, `Content`).
Keyless setup is served for every module the gateway serves it for: files, email and code
(aws, azure, google), logs (aws, azure), push and payments (google), database (atlas — MongoDB Atlas M10+).

## Quick connect (payments, one-click OAuth)

A payments integration can be saved without pasting keys: the provider's page asks the
person to approve, sends them back to Norbix, and the integration is saved from the account
they pick. `c.Hub.Integrations.GetQuickConnectProviders(ctx, map[string]any{"module": "payments"}, &out)`
lists which providers can on this install (`dtos.GetQuickConnectProvidersResponse`: available,
the `requiredInputs` to ask for, the modes); `c.Hub.Payments.StartPaymentsIntegrationConnect(ctx, req, &started)`
(`dtos.StartPaymentsIntegrationConnect`: `provider`, `integrationName`, optional `mode`,
`input`, `integrationId` to reconnect) answers the `AuthorizeUrl` to open and the `ConnectId`;
once the person approved, `c.Hub.Integrations.GetIntegrationConnectTargets(ctx, connectID, nil, &targets)`
lists the accounts and `c.Hub.Payments.CompletePaymentsIntegrationConnect(ctx, connectID, map[string]any{"targetId": …, "isEnabled": true}, &saved)`
saves the integration (`dtos.IdResponse`). `DisconnectPaymentsIntegrationConnect(ctx, id, nil, &out)`
ends it: webhooks removed, key forgotten, integration off (`WasConnected`, `ProviderAnswered`).
Tests: `norbix/hub/integrations_routes_test.go` (every integration route of code, logs, membership
and payments, the quick-connect bodies included).

## Webhooks

The `norbix/webhooks` package verifies, parses, normalises, and dispatches
inbound deliveries. Signature algorithm matches the gateway:
`X-Norbix-Signature: sha256=<hex>` where the HMAC-SHA256 input is
`"<timestamp>.<rawBody>"`.

```go
r := webhooks.New(webhooks.Options{}) // reads NORBIX_WEBHOOK_SIGNING_SECRET etc.

r.On(webhooks.EventMembershipUserRegistered,
	func(ctx context.Context, payload json.RawMessage, e webhooks.Event) error {
		user, _ := webhooks.DecodePayload[dtos.UserDto](payload)
		log.Printf("registered %s (%s)", user.UserName, e.Metadata.UserID)
		return nil
	})

// Mutation events ({from, to}) decode with DecodeMutation:
r.On(webhooks.EventDatabaseRecordUpdated,
	func(ctx context.Context, payload json.RawMessage, e webhooks.Event) error {
		m, _ := webhooks.DecodeMutation[MyDoc](payload)
		_ = m.From; _ = m.To
		return nil
	})

// Catch-all logger for every catalog event:
r.OnAll(webhooks.EventNames, func(ctx context.Context, env webhooks.Envelope, c webhooks.Context) error {
	log.Printf("%s %s", env.Event, env.ID)
	return nil
})

res, err := r.Handle(ctx, webhooks.HandleInput{RawBody: raw, Headers: req.Header})
```

In your HTTP handler, respond `401` on `*webhooks.SignatureError` and `400` on
`*webhooks.ParseError`. A full runnable server is in
[`examples/webhook-receiver`](examples/webhook-receiver/main.go).

Normalisation matches the JS SDK: entity events hand you the entity, mutation
events `{from, to}`, batch events the array; wrapper ids (record id, schema,
user id) are lifted onto `event.Metadata`. Payments events lift the provider
ids (`PaymentProvider`, `PaymentProviderEventID`, `PaymentEventName`,
`IntegrationID`); `payments.order.*` also lifts `OrderID`, `OrderStatus` and
`OrderEventID` — the de-duplication key of an order change.

### `id` vs `eventId` — de-duplication

Each POSTed envelope is
`{ id, eventId, event, createdOn, accountId, projectId, triggerId?, data }`.

- `id` (`Envelope.ID`, `Event.DeliveryID`, also `X-Norbix-Delivery`) is one per
  delivery. A retry of the same delivery keeps its `id` — use it to drop retries.
- `eventId` (`Envelope.EventID`, `Event.EventID`, `HandleResult.EventID`) is one
  per change. Every delivery made for ONE record change — the plain webhook
  delivery and each schema Webhook-trigger delivery — carries the same `eventId`.

A destination that is subscribed to the event **and** targeted by a schema
Webhook trigger gets **two** deliveries for one record change: one with
`triggerId` empty, one with `triggerId` set; two different `id`s, one `eventId`.
De-duplicate on `eventId`. When a publisher has no shared event id (Files,
Membership, Payments, AI triggers) `eventId` equals `id`. Older gateways do not
send `eventId`: `Event.EventID`, `HandleResult.EventID` and
`Envelope.EffectiveEventID()` then fall back to `id`.

```go
r.On(webhooks.EventDatabaseRecordInserted,
	func(ctx context.Context, payload json.RawMessage, e webhooks.Event) error {
		if alreadyProcessed(e.EventID) { // your store, e.g. Redis SETNX with a TTL
			return nil // answer 2xx so the gateway does not retry
		}
		// ... handle the change once ...
		return nil
	})
```

The [`examples/webhook-receiver`](examples/webhook-receiver/main.go) server
shows this with an in-memory set.

## Cloud functions

When Norbix calls one of your functions on AWS Lambda, Azure Functions or
Google Cloud Functions, the function receives one JSON envelope: the event
name, the data of the source event, a short-lived bearer token for the
run-as service user and your own config. `norbix.ParseFunctionEvent` reads
it, the `As*` views decode the slot that matches `Event` into your own
types, and `ClientOptions()` turns the token and the deployment urls into
the `norbix.Options` a client takes. Your function is a separate program
that imports this module.

```go
// AWS Lambda — main.go
package main

import (
	"context"
	"encoding/json"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/norbix-code/sdk-go/v2/norbix"
)

type Order struct {
	ID     string  `json:"_id"`
	Status string  `json:"status"`
	Total  float64 `json:"total"`
}

func handler(ctx context.Context, raw json.RawMessage) (map[string]any, error) {
	event, err := norbix.ParseFunctionEvent(raw) // *norbix.CodeFunctionEvent; a *errors.Error on a foreign body
	if err != nil {
		return nil, err
	}
	if event.Event != "database.record.updated" {
		return map[string]any{"ok": true}, nil
	}

	var old, next *Order
	if _, err := event.AsDatabaseRecordChange(&old, &next); err != nil { // nil when absent
		return nil, err
	}
	if next != nil && next.Status == "processing" && (old == nil || old.Status != next.Status) {
		c, err := norbix.New(event.ClientOptions()) // bearer = context.runAs.accessToken (15 min), urls from the envelope
		if err != nil {
			return nil, err
		}
		defer c.Close()
		doc, _ := json.Marshal(map[string]any{"orderId": next.ID, "status": "processing", "eventId": event.EventID})
		if err := c.API.Database.InsertOne(ctx, "order_events", map[string]any{"document": string(doc)}, nil); err != nil {
			return nil, err
		}
	}
	return map[string]any{"ok": true}, nil
}

func main() { lambda.Start(handler) }
```

| View | Source | Gives |
| --- | --- | --- |
| `AsDatabaseRecordChange(&old, &new)` | `database` | `Collection`, `SchemaID`, `SchemaVersion`, `RecordID`, `Truncated`, `OldRef` / `NewRef` (documents above 200 KB are left out; fetch them with the refs); `old` / `new` decoded into your type, untouched when absent |
| `AsUserChange(&old, &new)` | `membership` | `UserID`; the user documents decoded |
| `AsFileChange(&old, &new)` | `files` | `Path`; the file documents decoded |
| `AsPayment()` | `payments` | the webhook fact (`Provider`, `EventName`, `OrderID`, `Status`, `AmountMinor`, `Currency`, `ExternalIDs`, …); on `payments.order.*` the callback that changed the order |
| `AsPaymentOrder()` | `payments` (`payments.order.*`) | `OrderEventID` (the de-duplication key, the same on every retry), `Event`, `From`, `To`, `Reason`, `Order` (`ID`, `Status`, `Lines`, `TotalMinor`, `SettledMinor`, `RefundedMinor`, `Metadata`, `Checkouts`, …), `Payment` |
| `AsAIUsage(&payload)` | `ai` | `TargetUserID`; the usage payload decoded |
| `AsScheduledTask()` | `scheduler` | `TaskID`, `Name`, `FiredAt` |
| `Payload(&out)` | `manual`, `scheduler` | the caller's JSON object decoded; untouched when none |
| `DecodeConfig(&out)` | any | your config, bound at fire time; `event.Config` is nil when the action has none |

A view of another source is a `*errors.Error` with code
`NORBIX_FUNCTION_EVENT_NO_SLOT` naming the slot and the event.
`ParseFunctionEvent` refuses a body that is not an envelope
(`NORBIX_FUNCTION_EVENT_INVALID`) or whose `specVersion` is newer than `1`
(`NORBIX_FUNCTION_EVENT_UNSUPPORTED`). The raw slots stay on `event.Data`
(`json.RawMessage`), the whole body on `event.Raw()`.

From your backend — the functions an integration may call, their aliases
and versions, a call by hand, a sample envelope for a local run and the
last runs of a trigger:

```go
integrationID := "int_6rBACnEaxQ0x1jTiHtAuWV"
var functions, qualifiers, result, sample, runs map[string]any
_ = c.Hub.Code.GetCodeFunctions(ctx, map[string]any{"integrationId": integrationID, "prefix": "orders-"}, &functions)
_ = c.Hub.Code.GetCodeFunctionQualifiers(ctx, map[string]any{"integrationId": integrationID, "functionId": "orders-on-update"}, &qualifiers)
_ = c.Hub.Code.InvokeCodeFunction(ctx, map[string]any{
	"functionRef":    map[string]any{"integrationId": integrationID, "functionId": "orders-on-update", "qualifier": "prod"},
	"payload":        map[string]any{"orderId": "6ac54a59212c29912eaddd81", "dryRun": true},
	"invocationType": "Sync",
}, &result)
_ = c.Hub.Code.GetCodeFunctionEventSample(ctx, map[string]any{"source": "database", "event": "database.record.updated"}, &sample)
_ = c.Hub.Code.GetCodeFunctionRuns(ctx, map[string]any{"triggerId": "trg_1", "limit": 20}, &runs)
```

A run through the Fake provider (a dry run) also carries `input`
(`dtos.CodeFunctionRunDto.Input`) — the envelope the function received, as
JSON, with `context.runAs.accessToken` masked to `***` and the text cut at
64 KB. It is empty for every real provider (the payload is the project's
data) and when the function was not called. There is no default Code
integration: every call names the integration it means (`integrationId`),
as the examples above do.

## Workflow listings (beta)

`client.Hub.Code.GetMarketplaceListings` takes `kind`: `Connector` (the default, so a call that
sends nothing sees what it always saw) or `Workflow`. A workflow listing's `Workflow.References`
names what to fill. `InstallMarketplaceWorkflow` fills them and saves a new workflow's **draft**:
nothing runs and nothing is published. The env is the client's.

```go
var out dtos.WorkflowResponse
err := client.Hub.Code.InstallMarketplaceWorkflow(ctx, "ml_workflow_order_thanks_v1", map[string]any{
	"references": map[string]any{
		"orders":           "orders",
		"thanks":           "tmpl_3TKDGIwDEpWXROwKr2PBut",
		"emailIntegration": "int_1R5izfi0g6MuSGs4VnUMnp",
	},
}, &out)
```

A connector listing is `CM-ERRORS-MARKETPLACE-035`; a reference missing or undeclared is
`CM-ERRORS-MARKETPLACE-036`, one error per key.

## Composio listings and discovery

Composio toolkits (Gmail, HubSpot, Jira …) are Code Marketplace listings with
`Source` = `Composio` and a `SourceRef` (`Toolkit`, `Version`, `ToolsCount`); their
`Transport` is `Composio`. Browse them with the `sources` filter (one query value
per item), or let the gateway group listings by what you can do now:

```go
var cats dtos.GetMarketplaceCategoriesResponse
err := client.Hub.Code.GetMarketplaceCategories(ctx, map[string]any{}, &cats) // TotalListings, Categories[].Key / Listings / Ready

var found dtos.DiscoverMarketplaceResponse
err = client.Hub.Code.DiscoverMarketplace(ctx, map[string]any{
	"category": "email", // or "vendor": "google" — exactly one of the two
	"pageSize": 20,
}, &found)
// found.Ready (invoke now), found.OnConnection (add a function), found.NotConnected (enable first);
// next page: pass found.StartingAfter while found.HasMore is true.

var listings dtos.GetMarketplaceListingsResponse
err = client.Hub.Code.GetMarketplaceListings(ctx, map[string]any{"sources": []string{"Composio"}}, &listings)
```

Enabling a Composio listing uses your own Composio key. Pass it once as
`composioApiKey` (write-only: it is stored as a secret and never read back) with an
optional `composioIntegrationName`, or reuse a Code integration with provider
`dtos.CodeProviderComposio`. Read the key from the environment, never hard-code it:

```go
var id dtos.IdResponse
err := client.Hub.Code.SaveMarketplaceIntegration(ctx, map[string]any{
	"integration":             map[string]any{"listingViewId": "ml_composio_gmail_v1"},
	"composioApiKey":          os.Getenv("COMPOSIO_API_KEY"),
	"composioIntegrationName": "Composio",
}, &id)
```

A Composio connection has hundreds of tools: `GetMarketplaceFunctionCatalog` pages
them with `pageSize`, `startingAfter` and `prefix` (for example `GMAIL_`) and answers
`HasMore`. Before any connection exists, `GetMarketplaceListingTools(ctx, listingViewId, req, &out)`
pages a listing's tools the same way (`dtos.GetMarketplaceListingToolsResponse`: `Tools`, `Total`, `HasMore`).

## Marketplace functions from your app

`client.API.Code.InvokeMarketplaceFunction` calls an installed Marketplace
function (its `func_…` id in this environment) as the signed-in project user,
on the project API host, and answers in the same request:
`dtos.InvokeMarketplaceFunctionResponse` — `IsSuccess`, `Output`,
`VendorRequestId`. The user may call it when one of their roles holds
`marketplace:execute` on the function or on its connection — for example the
connection's "Functions only" package. The team's twin is
`client.Hub.Code.InvokeMarketplaceFunction`.

A built-in can limit how often one user calls it. Over the limit the call
fails with a `*errors.RateLimitError`: HTTP 429, `Code`
`CM-ERRORS-MARKETPLACE-055`, and `RetryAfterSeconds()` from the `Retry-After`
header. The SDK never resends the POST, so the call is not paid twice.

```go
var res dtos.InvokeMarketplaceFunctionResponse
err := client.API.Code.InvokeMarketplaceFunction(ctx, "func_…", map[string]any{
	"payload": map[string]any{"text": "house", "target": "lt"},
}, &res)
// res.Output → {"translatedText": "namas", "detectedSourceLanguage": "en", "sourceLanguage": "en", "targetLanguage": "lt"}

var rl *norbixerr.RateLimitError
if errors.As(err, &rl) && rl.Base.Code == "CM-ERRORS-MARKETPLACE-055" {
	// this user's limit: wait *rl.RetryAfterSeconds() seconds before calling again
}
```

## Marketplace function runs

Each call of a marketplace function is one run row: an invoke (user, API
key, AI), a trigger run or a scheduler fire.
`client.Hub.Code.GetMarketplaceFunctionRuns` lists them — pass exactly one
of `functionId` (every source, newest first, up to 50), `triggerId` or
`taskId`. A row (`dtos.MarketplaceFunctionRunDto`) carries `Status` (`ok` /
`failed` / `skipped`, empty on rows written before the field existed),
`DurationMs`, `Source`, `Event`, `CorrelationId` and `HasDetails`.

The input, steps and response of a run are written to the project log under
the row's `CorrelationId`, only while the environment's Norbix Logging is on
— then `HasDetails` is true. Read them with the logs route
(`GET /{version}/logs/audit`); its query field is `targetCorrelationId`:

```go
var runs dtos.GetMarketplaceFunctionRunsResponse
err := client.Hub.Code.GetMarketplaceFunctionRuns(ctx, map[string]any{"functionId": "func_…", "limit": 10}, &runs)

for _, run := range runs.Runs {
	if !run.HasDetails || run.CorrelationId == "" {
		continue // logs were off for this run
	}
	var details dtos.GetLogsByCorrelationIdResponse
	err = client.Hub.Logs.GetLogsByCorrelationId(ctx, map[string]any{"targetCorrelationId": run.CorrelationId}, &details)
	// details.Items: marketplace:run:started → marketplace:run:step … → completed | failed | skipped
}
```

## Marketplace MCP connections — tool catalog

An MCP connection stores its server's tool catalog when it is validated.
`client.Hub.Code.GetMarketplaceIntegrationTools` reads it
(`GET /{version}/code/marketplace/integrations/{IntegrationViewId}/tools`)
into `dtos.GetMarketplaceIntegrationToolsResponse`: `Tools`
(`Name`, `Title`, `Description`, `InputSchema` as JSON text, `ReadOnlyHint`,
`DestructiveHint`), `ListedAt`, `CatalogHash`, `Truncated`. A connection that
was never validated answers `CM-ERRORS-MARKETPLACE-020`.

```go
var catalog dtos.GetMarketplaceIntegrationToolsResponse
err := client.Hub.Code.GetMarketplaceIntegrationTools(ctx, "int_…", map[string]any{}, &catalog)
```

`ReadOnlyHint` / `DestructiveHint` are `*bool`: nil means the server did not
set the hint, a pointer to `false` means it said "no".

## Marketplace connections — access

Who may use a connection is set per role with generated access packages
(`dtos.MarketplaceAccessLevel`: `None`, `Viewer`, `FunctionsOnly`, `ReadOnly`,
`FullAccess`, plus the `manage` flag):

| Method | Call |
| --- | --- |
| `GetMarketplaceIntegrationAccess` | `GET …/integrations/{IntegrationViewId}/access` → `dtos.GetMarketplaceIntegrationAccessResponse` (`Roles`, `Packages`, `Tools`, `Functions`) |
| `SetMarketplaceIntegrationRoleAccess` | `PUT …/access/roles`, body `roleId`, `package`, `manage` → `dtos.IdResponse` (the role id) |
| `SaveMarketplaceIntegrationCustomAccess` | `POST …/access/roles/custom`, body `roleId`, `basePackage`, `tools`, `functions`, `manage`, `newPolicyForThisRoleOnly` → `dtos.SaveMarketplaceIntegrationCustomAccessResponse` |

`StartMarketplaceIntegrationSignIn` (`POST …/integrations/{IntegrationViewId}/oauth/start`
→ `dtos.StartMarketplaceIntegrationSignInResponse`) starts the OAuth sign-in of
an MCP connection: open `AuthorizeUrl` in a browser. A signed-in connection
shows `SignedIn`, `SignedInBy`, `SignedInAt`, `TokenExpiresAt`.

`SignOutMarketplaceIntegration` (`POST …/oauth/sign-out` → `dtos.SignOutMarketplaceIntegrationResponse`) signs an MCP connection out: `WasSignedIn`, `Revoke` (`Revoked`, `NoRevocationEndpoint`, `Failed` or empty).

`TestMarketplaceIntegration` also answers `AccessChanges` (`ReadOnlyAdded`,
`ReadOnlyRemoved`, `NotGrantable`) and each step's `ErrorCode`.

```go
err := client.Hub.Code.SetMarketplaceIntegrationRoleAccess(ctx, "int_…", map[string]any{
	"roleId": "acc_…_nr_…", "package": dtos.MarketplaceAccessLevelReadOnly, "manage": false,
}, nil)
```

## Workflows (beta)

Workflows are in beta; bugs may occur. A workflow is a definition of steps
(actions, data steps, waits, branches) saved as a draft, published as a
version and run from a trigger, a scheduled task or a call. The Hub Code
module has the 29 routes under `/{version}/code/workflows` (`SaveCodeWorkflow`,
`ValidateCodeWorkflow`, `PublishCodeWorkflow`, `GetCodeWorkflowDraft`,
`GetCodeWorkflowVersions`, `GetCodeWorkflowVersionDiff`, `InvokeCodeWorkflow`,
`GetCodeWorkflowRuns`, `GetCodeWorkflowRun`, `GetCodeWorkflowRunLogs`,
`ResumeCodeWorkflowRun`, `RetryCodeWorkflowRunStep`, `CancelCodeWorkflowRun`,
`GetCodeWorkflowSchema`, `EnableCodeWorkflows`, …); the request and answer types
are the generated `dtos.*`. The API client (`client.API.Code`) has the
eleven run routes: the four an app user needs — the inbox of runs waiting on
them (`GetCodeWorkflowWaitingRuns`, `assignee: "me"`), `ResumeCodeWorkflowRun`
and the signed resume link from a notification (`OpenCodeWorkflowResumeLink`,
`UseCodeWorkflowResumeLink` — no sign-in needed, the token is the key) — and
the seven an app's backend calls on the API host: `InvokeCodeWorkflow`,
`GetCodeWorkflowRuns`, `GetCodeWorkflowRun`, `GetCodeWorkflowRunLogs`,
`ResumeCodeWorkflowRunByKey`, `RetryCodeWorkflowRunStep`, `CancelCodeWorkflowRun`.
It also has `InvokeMarketplaceFunction` (see
[Marketplace functions from your app](#marketplace-functions-from-your-app)).

`GetCodeWorkflows` lists newest first and takes `"search"` (part of the name);
`GetCodeWorkflowRuns` (both hosts) takes `"workflowVersion"` for the runs of one
published version.

Data between steps: a step reads what the step before gives as `@Model.Input` (in a condition
or a transform: `Input`), and names the earlier steps it also reads in `uses` (`Uses` on
`dtos.WorkflowStepDto`). `ValidateCodeWorkflow` answers `Ports` (`dtos.WorkflowPortsDto`): what
the start hands over, and for each step what comes in, what it gives and which formats its
input-taking fields can take; a connection that carries another format is refused
(`CM-ERRORS-WORKFLOWS-055`). An `ai.invoke` step takes one value as data beside the prompt —
`config.context` (for example `"@Model.Input"`, the record that started the run; its file fields
go as files), `config.contextExclude` (fields that are not sent) and `config.reask` (0–3: ask
again on a wrong JSON answer). The formats are listed by `GetCodeWorkflowSchema` (`Formats`,
`StartEvents`).

The start event: `SetCodeWorkflowStartEvent` (`PUT …/{Id}/start-event`) sets the event that
starts the workflow and saves it as a draft; publishing that version writes the module's
trigger, linked to the workflow (`ManagedByWorkflowId` on the trigger DTOs) — the trigger
routes cannot change it (`CM-ERRORS-WORKFLOWS-052`), and a different start is refused
(`-054`). The condition reads `Old`, `New` and `Event`, like a trigger's activation code.
The same start can be written as `Trigger` in the definition. `TestCodeWorkflow`
(`POST …/{Id}/test`) starts a real run with a test record, user or manual payload;
`SaveCodeWorkflowCanvas` (`PUT …/{Id}/canvas`) saves the visual builder layout.

```go
var saved dtos.WorkflowResponse
err := client.Hub.Code.SetCodeWorkflowStartEvent(ctx, "wf_…", map[string]any{
	"start": map[string]any{
		"source": "database", "event": "database.record.inserted",
		"schema": "moto_listings", "condition": `return New.status == "review";`,
	},
}, &saved)
err = client.Hub.Code.PublishCodeWorkflow(ctx, "wf_…", map[string]any{}, &saved) // writes the trigger
```

Two helpers: `client.Hub.Code.WaitForWorkflowRun` reads the run until its
status is `succeeded`, `failed`, `cancelled` or `waiting` (defaults: 60 s
timeout, a read every second; a timeout is a `*hub.WorkflowRunTimeoutError`
with `LastStatus` and `LastRun`), and `hub.StepOutput[T]` decodes the output of
a step's latest successful execution (highest pass, then highest attempt).

Group approval: a wait step whose `config` has `"require": "all"` (or a number)
needs that many of its assignees to approve. A resume records the caller's
answer and answers the run still `waiting` until enough people answered — read
`run.WaitingOn[].Answers` (`UserId`, `Decision`, `At`) and
`run.WaitingOn[].Require` (`*float64`, nil when the first answer decides). A
second answer by the same person is the error `CM-ERRORS-WORKFLOWS-016`.

```go
var started dtos.InvokeCodeWorkflowResponse
err := client.Hub.Code.InvokeCodeWorkflow(ctx, "wf_…", map[string]any{
	"payload": map[string]any{"orderId": "ord_1042"},
}, &started)

run, err := client.Hub.Code.WaitForWorkflowRun(ctx, started.RunId, hub.WaitForWorkflowRunOptions{
	Timeout: 2 * time.Minute, PollInterval: 2 * time.Second,
})
var timeout *hub.WorkflowRunTimeoutError
if errors.As(err, &timeout) {
	// still timeout.LastStatus ("running") — read it again later
}

type Charge struct {
	PaymentID string `json:"paymentId"`
}
charge, ok, err := hub.StepOutput[Charge](run, "charge")
// ok is false when the step never succeeded in this run
```

## End-user AI chat and project AI settings

`client.API.Ai` is the end-user AI chat for a signed-in project user:
availability, sessions, entries, feedback, attachments, memory and
`StartEndUserChatTurn`, which answers at once with a `turnId`. The answer
streams over the gateway's SSE endpoint on the user's own channel
`ai-chat:{projectId}:{authId}` (events `ai.chat.turn.*`, `ai.chat.session.*`);
a subscription to another user's channel is refused with 403 and
`responseStatus.errorCode = "AiChatChannelRefused"` before the stream starts —
do not retry it. `client.API.Ai.AiChat` opens that stream (GET
`/event-stream?channels=ai-chat:{projectId}:{authId}` on the API host, with the
client's token) and calls your function for each event until it returns false,
the server closes the stream or the context ends. `GetEndUserAiTools` lists the
tools the user's chat may call and `InvokeEndUserAiTool` calls one. Tests:
`norbix/api/ai_chat_routes_test.go` (host, verb, path, query and body of every
route; the stream against a fake SSE server).

```go
var out dtos.StartEndUserChatTurnResponse
err := client.API.Ai.StartEndUserChatTurn(ctx, map[string]any{"sessionId": id, "message": "Hi"}, &out)

err = client.API.Ai.AiChat(ctx, authId, func(e api.AiChatEvent) bool {
	if e.EventName == "ai.chat.turn.token" {
		fmt.Print(e.Payload["text"])
	}
	return e.EventName != "ai.chat.turn.completed" && e.EventName != "ai.chat.turn.failed"
})
```

**Held actions.** A tool that changes something (sends, pays, creates,
deletes) is not run by the assistant: it lands in the chat as an
`action.pending` entry with the tool and its exact arguments, and runs only on
the signed-in user's own decision — never on the model's word.
`DecideEndUserChatAction` with `"decision": "apply"` runs it once, as the user;
`"dismiss"` runs nothing. The answer's `status` is `applied`, `failed` or
`skipped`; a second decision is refused with 409.

```go
err = client.API.Ai.DecideEndUserChatAction(ctx, sessionId, entryId, map[string]any{"decision": "apply"}, &out)
```

There is no developer chat in Cloud: developers connect their own AI tool over
MCP. The AI tool inventory an external agent can call (`GetAiTools`,
`InvokeAiTool`) is in [docs/hub/account.md](docs/hub/account.md#ai-tools).

Project owners configure the assistant on the Hub: `client.Hub.Account`
(`GetProjectAiSettings`, `UpdateProjectAiSettings`, `CreateProjectAiAssistant`,
`UpdateProjectAiAssistant`, `DeleteProjectAiAssistant`, `GetProjectAiUsage`)
and `client.Hub.Ai` (`GetEmbeddingIntegrations`,
`SaveEmbeddingIntegration`, `GetEmbeddingIntegration`,
`DeleteEmbeddingIntegration`, `TestEmbeddingIntegration`,
`SetLlmIntegrationAsDefault`).

## Module guides

- [Account and projects](docs/hub/account.md) — project settings, CORS
  documents, Admin Portal, public project config, project AI settings, AI
  service users, subscription bundles (`GetManagedServiceBundles`,
  `ChangeManagedServiceBundle`), discount codes (`CheckBundleDiscount`,
  `ApplyBundleDiscount`), trial limits (`GetTrialAvailability`,
  `JoinTrialWaitlist`), Flex clusters (`GetFlexClusters`,
  `UpgradeFlexCluster`), developer MCP endpoint
- [AI integrations](docs/hub/ai.md) — LLM and MCP integrations
- [Database](docs/hub/database.md) — schemas, records (Hub + Api), taxonomies and
  term trees, schema triggers, database integrations, saved aggregates
- [Push](docs/hub/push.md) — push integrations, templates, campaigns, devices
- [Notifications (API)](docs/api/notifications.md) — `c.API.Notifications`: Email, SMS and
  Push campaigns on the data API (44 routes) and the signed-in user's own push
  devices and messages
- [Logs](docs/hub/logs.md) — write your app's entries (`API.Logs.WriteLogs`), read
  and clean the log list, log settings, log integrations (MongoDB, Datadog, AWS
  CloudWatch, …) — test an integration after saving it: nothing is delivered
  until its last test passed
- [Scheduler](docs/hub/scheduler.md) — cron tasks (email / SMS / push campaigns, Code calls, workflow starts, webhook calls), run history, module enable / disable (PUT)

## Package layout

```
norbix/
  client.go, client_split.go, config.go   full / API-only / Hub-only clients
  errors/                                 error taxonomy
  internal/transport/                     shared HTTP layer + tests
  api/        <module>.go, namespace.go   API endpoint modules
  api/dtos/                               generated API DTO structs
  hub/        <module>.go, namespace.go   Hub endpoint modules
  hub/dtos/                               generated Hub DTO structs
  webhooks/                               receiver, signature, events + tests
examples/webhook-receiver/                runnable webhook sink
```

## Codegen notes

`norbix/api/dtos/dtos.go` and `norbix/hub/dtos/dtos.go` are generated from the
Norbix gateway's own contract, straight from a running gateway. They carry a
`DO NOT EDIT` header: a change made here is lost on the next run. If a type is
wrong, the gateway or the generator is wrong.

The endpoint modules (`norbix/api/*.go`, `norbix/hub/*.go`) are **not**
generated today — the script that made them is gone. They are maintained by
hand, with a test per method, and they keep their old header until a module
generator exists.

### Optional fields: `*bool` and `*float64`

A field the gateway reads as "not sent = unchanged" (a nullable value in the
contract) is a pointer: `*bool` for a true/false setting, `*float64` for a
number. nil leaves it out of the request; `norbix.Bool(...)` /
`norbix.Float64(...)` send the value, `false` and `0` included:

```go
req := dtos.SaveLogSettings{ // norbix/hub/dtos
	SkipHttpBodyMeta: norbix.Bool(false), // sent: switches the setting off
	// SkipCloudDashboardLogs is nil: not sent, the stored value stays
}
```

A required true/false field (`IsEnabled` on a logging or payment integration
request) is a plain `bool` and is always sent, `false` included. When you read a
response, check a pointer for nil before you use it.

Some true/false fields default to **true** on the gateway: empty = true. They
are `*bool`, so leaving one nil keeps the safe default, and `norbix.Bool(false)`
is the only way to switch it off:

| Field | Request | Empty (nil) means |
|---|---|---|
| `IsSandbox` | `MontonioPaymentIntegrationRequest` | sandbox, no live money |
| `DryRun` | `ImportUsersRequest`, `RepairLoginProjectIdsRequest`, `RepairContactRolesRequest`, `EndUserOwnRecordsReportRequest` | only check / count, write nothing |
| `Publish` | `ApplyDatabaseSchemaBundleRequest` | publish v1 |
| `IsEnabled` | `EmbeddingIntegrationRequest`, `EmailValidationIntegrationRequest`, `SaveWebhookDestinationRequest` | enabled |
| `GenerateRecoveryCodesAtSignup` | `SavePasskeySettings` | generated |
| `IncludeRawPayload` | `WebhookDeliverySettingsDto` | included |

### Regenerate the types

Start the gateway (API on `:5002`, Hub on `:5001`), then run the generator from
the private `typegen` toolchain — one command, both files:

```bash
python3 <typegen>/languages/go/generate.py --out .
go build ./norbix/... && go vet ./norbix/... && gofmt -l norbix/ && go test ./norbix/...
```

`--api-url` and `--hub-url` point it somewhere else; `--api-file` / `--hub-file`
read a saved contract export instead of a live gateway. Two runs on the same
gateway give byte-identical files, so a non-empty `git diff` after a run is a
real contract change — read it before committing.

## Versioning

The major version is frozen at **v2** until the public launch.

- A breaking change is released as a **minor** (for example v2.2.0 → v2.3.0), never as a new major.
- Write it as `feat(<scope>): <what>` and add a line `Breaking: <what changed and what callers must do>` in plain words, in the pull-request body and in the commit message.
- Never mark it the conventional-commits way: no `!` in the title (`feat!:`), no BREAKING CHANGE footer. The `PR title` check fails a pull request that does.
- As a safety net, the release config (`.releaserc.json` → `releaseRules`) maps breaking commits to a minor, so one that slips through still does not bump the major.

## License

MIT
