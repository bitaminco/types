# types

## Folders

```
types/
├── core/
├── busy/custom/
├── email/{custom,message}/
├── facebook/custom/
├── indiamart/custom/
├── instagram/{custom,message}/
├── postgres/custom/
├── razorpay/custom/
├── rcs/{custom,message}/
├── tally/custom/
├── whatsapp/
│   ├── custom/
│   └── message/{components,regular,template}/
└── zoho/custom/
```

## Core

```
core/
├── platform.go   # Platform
├── auth.go       # AuthType, ConnectionProtocol
├── wallet.go     # TokenType, WalletTransactionType, WalletSource
└── bot.go        # NodeType, NodeSubtype, and the config of trigger, condition and operation nodes
```

## Using Tags

1. `git tag` - List all tags
2. `git tag -a v1.0.1 -m "Initial release"` - Tag the current commit
3. `git show v1.0.1` - View tag details
4. `git push origin v1.0.1` - Push a specific tag
5. `go get github.com/bitaminco/types@v1.0.1` in the respective project

## Beta Tag Usage

Create and push a prerelease tag so the change can be tested before a stable release:


```bash
git tag -a v0.1.0-beta.5 -m "beta: BSUID webhook types"
git push origin v0.1.0-beta.5
```

Use the beta version in the consuming project:

```bash
go get github.com/bitaminco/types@v0.1.0-beta.5
```

After the beta is confirmed, create and push the stable tag:

```bash
git tag -a v0.1.0 -m "BSUID webhook types"
git push origin v0.1.0
```

Then update the consuming project to the stable version:

```bash
go get github.com/bitaminco/types@v0.1.0
```
