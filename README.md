# types

Go type definitions for the Connectors and Platforms.

## Installation

Requires Go 1.25+ (see `go.mod`). Latest tag: `v1.0.6-beta.2`.

```bash
go get github.com/bitaminco/types@v1.0.6-beta.2
```

Currently consumed by `console-server`.

## Overview

This package provides strongly-typed Go structs for working with messaging platform APIs, including:

- **Message Sending (Template & Regular)** - Regular messages (text, media, interactive) and template messages; send via phone number (`to`) or Business-Scoped User ID (`recipient`)
- **Webhooks** - Incoming webhook payloads (messages, statuses, account updates incl. restrictions, account review decisions, display name updates, user preferences, standby (Meta Business Agent) traffic, history sync chunks, and message events such as edit/revoke/order); contacts include `wa_id` and BSUID `user_id`
- **Embedded Signup** - WhatsApp Business Embedded Signup flow types
- **Template Management** - WABA message template CRUD operations
- **Media** - Media handling types
- **IndiaMART Webhooks** - Lead Manager CRM push webhook payload types
- **Zoho CRM** - Embedded signup, lead/account records, and custom field operation types
- **Razorpay** - Payment order creation and webhook event payload types

## Package Structure

```
github.com/bitaminco/types/
├── facebook/
│   ├── catalog.go              # Facebook catalog types
│   ├── pagination.go           # Graph API pagination
│   ├── success.go              # Generic `success` response
│   └── whatsapp/
│       ├── embedded_signup/    # Embedded signup event types
│       ├── message/            # package `messages`
│       │   ├── regular/        # Regular message send types
│       │   ├── template/       # Template message send types
│       │   ├── components/     # Shared send/webhook components
│       │   ├── webhook.go      # Webhook payload types (incl. Standby, RestrictionInfo, UserPreference)
│       │   ├── incoming_message.go # Stored/frontend incoming message payload
│       │   └── mark_as_read.go
│       ├── phone/              # Media upload/URL types
│       └── waba/               # WABA account, phone numbers, template management
│
├── indiamart/
│   └── webhook.go             # IndiaMART webhook payload types
│
├── zoho/
│   ├── common.go               # Generic record request/response and pagination types
│   ├── custom.go               # Custom field create request/response types
│   ├── embedded_signup.go      # Zoho embedded signup token exchange types
│   └── records.go              # Lead/account record and lead conversion types
│
└── razorpay/
    ├── order.go                # Razorpay order creation request/response types
    └── webhook.go              # Razorpay payment webhook payload types
```

## API Reference

For detailed information about the WhatsApp Business Platform, see:

- [WhatsApp Business Platform](https://developers.facebook.com/documentation/business-messaging/whatsapp/overview)
- [Webhook Components](https://developers.facebook.com/documentation/business-messaging/whatsapp/webhooks/overview)
- [Message Templates](https://developers.facebook.com/documentation/business-messaging/whatsapp/templates/overview)
- [Embedded Signup](https://developers.facebook.com/documentation/business-messaging/whatsapp/embedded-signup/overview)
- [Business-Scoped User IDs (BSUID)](https://developers.facebook.com/documentation/business-messaging/whatsapp/business-scoped-user-ids/)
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
