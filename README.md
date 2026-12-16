# types

Go type definitions for the Connectors and Platforms.

## Installation

Requires Go 1.25+ (see `go.mod`). The layout below starts at `v1.1.0`; `v1.0.6` and older have the old `facebook/whatsapp/...` import paths.

```bash
go get github.com/bitaminco/types@v1.1.0
```

Consumed by `console-server` (all platforms) and `wamd-server` (`core.Platform` values).

## Overview

This package provides strongly-typed Go structs for the platforms Bitamin talks to. Each platform is a directory named after its value in the `core.platform_type` enum of the database, and every platform directory has the same files:

| File | Holds |
|------|-------|
| `auth.go` | `Platform`, `AuthType`, and `AuthConfig` (the decrypted `auth_config` of `core.organization_platform_credentials`), plus token exchange and embedded signup types |
| `bot.go` | The bot node subtypes of the platform (`core.bot_nodes.subtype`) and the `config` of each |
| `custom.go` | Types Bitamin defines on top of the platform, as opposed to the provider's wire format |
| `pagination.go` | How the provider pages its list responses |
| `message/` | Messaging platforms only: `send.go` (requests and responses) and `webhook.go` (incoming payloads) |

Anything else in a platform directory is one file per provider resource (`templates.go`, `order.go`, `records.go`, ...).

What each platform covers:

- **core** - Platform, auth type and connection protocol values; wallet token type, transaction type and source values; the bot node model (`NodeType`, `NodeSubtype`), the `trigger` subtype shared by every platform, and the subtypes and config of condition and operation nodes
- **facebook** - Graph API token types, pagination, catalogs
- **whatsapp** - Embedded signup, WABA accounts, phone numbers, template management, media; messages: regular and template sends (by phone number `to` or Business-Scoped User ID `recipient`), read receipts, and webhooks (messages, statuses, account updates incl. restrictions, account review decisions, display name updates, user preferences, standby (Meta Business Agent) traffic, history sync chunks, and message events such as edit/revoke/order; contacts include `wa_id` and BSUID `user_id`)
- **instagram** - Business login token types; messages: text, media, templates, quick replies, reactions and private replies, and webhooks (messages, postbacks, reactions, reads, referrals, edits, comments and mentions)
- **rcs** - Jio agent credentials, file upload, capabilities; messages typed against the Google RBM API shape: agent messages (text, files, rich cards, carousels, suggestions), agent events, and webhooks (user messages and events)
- **email** - Amazon SES v2: send requests (simple, raw, template), and the SNS webhook envelope with SES events (delivery, bounce, complaint, open, click, ...) and received emails
- **razorpay** - Credentials, order creation, payment webhooks
- **zoho** - OAuth credentials and embedded signup, lead/account records, lead conversion, custom fields
- **indiamart** - Credentials, Lead Manager CRM push webhook payloads, lead types
- **postgres** - Connection details of an organization's own database
- **tally**, **busy** - Connector credentials (api key) checked by the wamd server

## Package Structure

```
github.com/bitaminco/types/
├── core/
│   ├── platform.go             # Platform values (core.platform_type)
│   ├── auth.go                 # AuthType and ConnectionProtocol values
│   ├── wallet.go               # TokenType, WalletTransactionType, WalletSource values
│   └── bot.go                  # Node types, trigger, condition and operation subtypes and config
│
├── facebook/
│   ├── auth.go                 # AuthConfig, access token and debug token responses
│   ├── bot.go                  # (no subtypes yet)
│   ├── custom.go               # (none yet)
│   ├── pagination.go           # Graph API pagination
│   ├── catalog.go              # Facebook catalog types
│   └── success.go              # Generic `success` response
│
├── whatsapp/
│   ├── auth.go                 # AuthConfig, embedded signup event types
│   ├── bot.go                  # trigger, send_message, send_template
│   ├── custom.go               # MessageType, stored/frontend incoming message payload
│   ├── pagination.go           # Graph API pagination
│   ├── account.go              # WABA accounts
│   ├── phones.go               # WABA phone numbers
│   ├── templates.go            # Template management
│   ├── media.go                # Media upload/URL types
│   └── message/
│       ├── send.go             # Regular and template send types, send components, response
│       ├── webhook.go          # Webhook payload types (incl. Standby, RestrictionInfo, UserPreference)
│       ├── webhook_components.go # Webhook value components
│       └── read.go             # Read receipt and typing indicator
│
├── instagram/
│   ├── auth.go                 # AuthConfig, business login token responses
│   ├── bot.go                  # trigger, send_message
│   ├── custom.go               # (none yet)
│   ├── pagination.go           # Graph API pagination
│   └── message/
│       ├── send.go             # Send request, attachments, templates, quick replies, response
│       └── webhook.go          # Messaging and comment webhook payload types
│
├── rcs/
│   ├── auth.go                 # AuthConfig of a Jio agent
│   ├── bot.go                  # trigger, send_message
│   ├── custom.go               # MessageType
│   ├── pagination.go           # (none yet)
│   ├── media.go                # File upload
│   ├── capabilities.go         # Features a phone number supports
│   └── message/
│       ├── send.go             # Agent message, rich cards, suggestions, response
│       ├── webhook.go          # Webhook envelope, user messages and events
│       └── read.go             # Agent events (read, typing)
│
├── email/
│   ├── auth.go                 # AuthConfig for Amazon SES
│   ├── bot.go                  # trigger, send_message
│   ├── custom.go               # (none yet)
│   ├── pagination.go           # NextToken / PageSize
│   └── message/
│       ├── send.go             # SES v2 SendEmail request and response
│       └── webhook.go          # SNS envelope, SES events, received emails
│
├── razorpay/
│   ├── auth.go                 # AuthConfig (keys, webhook secret, mode)
│   ├── bot.go                  # trigger, create_order
│   ├── custom.go               # (none yet)
│   ├── pagination.go           # Collection list response
│   ├── order.go                # Order creation request/response types
│   └── webhook.go              # Payment webhook payload types and events
│
├── zoho/
│   ├── auth.go                 # AuthConfig, embedded signup token exchange types
│   ├── bot.go                  # trigger and lead/contact/account subtypes
│   ├── custom.go               # BusinessType
│   ├── pagination.go           # `info` pagination object
│   ├── records.go              # Record request/response, lead/account records, lead conversion
│   └── fields.go               # Custom field create request/response types
│
├── indiamart/
│   ├── auth.go                 # AuthConfig (api key)
│   ├── bot.go                  # trigger
│   ├── custom.go               # LeadType
│   ├── pagination.go           # (none yet)
│   └── webhook.go              # Webhook payload types and query types
│
├── tally/
│   └── auth.go                 # AuthConfig (api key the Tally connector sends to wamd)
│
├── busy/
│   └── auth.go                 # AuthConfig (api key the Busy connector sends to wamd)
│
└── postgres/
    ├── auth.go                 # AuthConfig (host, port, database, user, password, ssl mode)
    ├── bot.go                  # (no subtypes yet)
    ├── custom.go               # (none yet)
    └── pagination.go           # (none)
```

## Migrating from v1.0.x

The layout above replaces the `facebook/whatsapp/...` tree of `v1.0.6` and earlier. Type names, fields and JSON tags are unchanged; only the import paths (and so the package a type is in) changed.

| Old import path | New import path |
|-----------------|-----------------|
| `types/facebook/whatsapp/message` | `types/whatsapp/message` (`IncomingMessagePayload`, `IncomingMessagePayloadData`: `types/whatsapp`) |
| `types/facebook/whatsapp/message/components` | `types/whatsapp/message` |
| `types/facebook/whatsapp/message/regular` | `types/whatsapp/message` |
| `types/facebook/whatsapp/message/template` | `types/whatsapp/message` |
| `types/facebook/whatsapp/waba` | `types/whatsapp` |
| `types/facebook/whatsapp/phone` | `types/whatsapp` |
| `types/facebook/whatsapp/embedded_signup` | `types/whatsapp` (`AccessTokenResponse`, `DebugTokenResponse`, `GranularScopes`: `types/facebook`) |
| `types/facebook`, `types/zoho`, `types/razorpay`, `types/indiamart` | unchanged |

## API Reference

For detailed information about the platforms, see:

- [WhatsApp Business Platform](https://developers.facebook.com/documentation/business-messaging/whatsapp/overview)
- [Webhook Components](https://developers.facebook.com/documentation/business-messaging/whatsapp/webhooks/overview)
- [Message Templates](https://developers.facebook.com/documentation/business-messaging/whatsapp/templates/overview)
- [Embedded Signup](https://developers.facebook.com/documentation/business-messaging/whatsapp/embedded-signup/overview)
- [Business-Scoped User IDs (BSUID)](https://developers.facebook.com/documentation/business-messaging/whatsapp/business-scoped-user-ids/)
- [Instagram Messaging API](https://developers.facebook.com/docs/instagram-platform/instagram-api-with-instagram-login/messaging-api)
- [Instagram Webhooks](https://developers.facebook.com/docs/instagram-platform/webhooks)
- [RCS Business Messaging](https://developers.google.com/business-communications/rcs-business-messaging/reference/rest)
- [Amazon SES API v2](https://docs.aws.amazon.com/ses/latest/APIReference-V2/Welcome.html)
- [Amazon SES event contents](https://docs.aws.amazon.com/ses/latest/dg/event-publishing-retrieving-sns-contents.html)
- [IndiaMART](https://help.indiamart.com/knowledge-base/lms-crm-integration-v2/)
- [Zoho CRM](https://www.zoho.com/crm/developer/docs/api/v8/)
- [Razorpay Webhooks](https://razorpay.com/docs/webhooks/)

## Using Tags

1. `git tag` - List all tags
2. `git tag -a v1.0.1 -m "Initial release"` - Tag a specific commit
3. `git show v1.0.1`- View tag details
4. `git push origin v1.0.1` - Push a specific tag
5. `go get github.com/bitaminco/types@v1.0.1` in the respective project

## Beta Tag Usage

Create and push a prerelease tag so the change can be tested before a stable release:

```bash
git tag -a v1.0.6-beta.1 -m "beta: BSUID webhook types"
git push origin v1.0.6-beta.1
```

Use the beta version in the consuming project:

```bash
go get github.com/bitaminco/types@v1.0.6-beta.1
```

After the beta is confirmed, create and push the stable tag:

```bash
git tag -a v1.0.6 -m "BSUID webhook types"
git push origin v1.0.6
```

Then update the consuming project to the stable version:

```bash
go get github.com/bitaminco/types@v1.0.6
```
