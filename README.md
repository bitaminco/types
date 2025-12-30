# types

Go type definitions for the WhatsApp Business Platform.


## Installation
```bash
go get github.com/bitaminco/types
```


## Overview
This package provides strongly-typed Go structs for working with the WhatsApp Business Cloud API, including:
- **Message Sending (Template & Regular)** - Regular messages (text, media, interactive) and template messages
- **Webhooks** - Incoming webhook payloads
- **Embedded Signup** - WhatsApp Business Embedded Signup flow types
- **Template Management** - WABA message template CRUD operations
- **Media** - Media handling types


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
```


## API Reference
For detailed information about the WhatsApp Business Platform, see:
- [WhatsApp Business Platform](https://developers.facebook.com/documentation/business-messaging/whatsapp/overview)
- [Webhook Components](https://developers.facebook.com/documentation/business-messaging/whatsapp/webhooks/overview)
- [Message Templates](https://developers.facebook.com/documentation/business-messaging/whatsapp/templates/overview)
- [Embedded Signup](https://developers.facebook.com/documentation/business-messaging/whatsapp/embedded-signup/overview)