# types
Go type definitions for the Connectors and Platforms.


## Installation
```bash
go get github.com/bitaminco/types
```


## Overview
This package provides strongly-typed Go structs for working with messaging platform APIs, including:
- **Message Sending (Template & Regular)** - Regular messages (text, media, interactive) and template messages
- **Webhooks** - Incoming webhook payloads (messages, statuses, account updates, history sync chunks, and message events such as edit/revoke/order)
- **Embedded Signup** - WhatsApp Business Embedded Signup flow types
- **Template Management** - WABA message template CRUD operations
- **Media** - Media handling types
- **IndiaMART Webhooks** - Lead Manager CRM push webhook payload types


## Package Structure
```
github.com/bitaminco/types/
├── facebook/
│   ├── catalog.go              # Facebook catalog types
│   ├── pagination.go           # Graph API pagination
│   └── whatsapp/
│       ├── embedded_signup/    # Embedded signup event types
│       ├── message/
│       │   ├── regular/        # Regular message send types
│       │   ├── template/       # Template message send types
│       │   ├── components/     # Shared message components
│       │   ├── webhook.go      # Webhook payload types
│       │   └── mark_as_read.go
│       ├── phone/              # Phone and media types
│       └── waba/               # WABA template management
│
└── indiamart/
    └── webhook.go              # IndiaMART webhook payload types
```


## API Reference
For detailed information about the WhatsApp Business Platform, see:
- [WhatsApp Business Platform](https://developers.facebook.com/documentation/business-messaging/whatsapp/overview)
- [Webhook Components](https://developers.facebook.com/documentation/business-messaging/whatsapp/webhooks/overview)
- [Message Templates](https://developers.facebook.com/documentation/business-messaging/whatsapp/templates/overview)
- [Embedded Signup](https://developers.facebook.com/documentation/business-messaging/whatsapp/embedded-signup/overview)


## Using Tags
1. ```git tag``` - List all tags
2. ```git tag -a v1.0.0 -m "Initial release"``` - Tag a specific commit
3. ```git show v1.0.0```- View tag details
4. ```git push origin v1.0.0``` - Push a specific tag