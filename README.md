# idrx-sdk

Zero-dependency Go SDK for the [IDRX API](https://docs.idrx.co).

## Features

- HMAC-SHA256 `base64url` request signing (`idrx-api-key`, `idrx-api-sig`, `idrx-api-ts`) and custom `User-Agent` header
- Chain metadata & mint amount decimal validation (`Polygon`/`BNB` 0 decimals, `Base`/`Celo`/`Monad`/`Kaia`/`Solana` 2 decimals)
- **Onboarding API**: `Onboard`, `ListMembers`, `AddBankAccount`, `ListBankAccounts`, `DeleteBankAccount`
- **Transaction API**: `CreateMintRequest` (Flow A & Flow B), `GetPaymentPayload`, `CreateRedeemRequest` (including idempotent replay handling), `CreateBridgeRequest`, `ListMethods`, `GetMintHistory`, `GetBurnHistory`, `GetBridgeHistory`, `GetAdditionalFees`
- **Callbacks**: `ParseMintCallback`, `ParseRedeemCallback`, terminal status helpers

## Quick Start

```go
package main

import (
	"context"
	"fmt"
	"log"

	idrx "github.com/fiandev/idrx-sdk"
)

func main() {
	client, err := idrx.NewClient("YOUR_API_KEY", "YOUR_BASE64_SECRET_KEY")
	if err != nil {
		log.Fatal(err)
	}

	mint, err := client.CreateMintRequest(context.Background(), idrx.MintRequest{
		ToBeMinted:               "20000",
		DestinationWalletAddress: "0x7D1398C397C64368B7079bD5b3EE904aaaf8A495",
		NetworkChainID:           idrx.ChainBase,
		ReturnURL:                "https://your-app.example.com/callback",
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Checkout URL:", mint.PaymentURL)
	fmt.Println("Order ID:", mint.MerchantOrderID)
}
```
