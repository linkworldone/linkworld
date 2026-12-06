# LinkWorld

### Connectivity for people who cross borders.

LinkWorld is an early-stage project building a simpler way to discover and access mobile connectivity across countries. We are developing the platform for Web3 users, frequent travelers, and anyone who needs dependable service on the move.

Our direction is to connect users with telecom operators through flexible regional plans, with clear pricing and a practical way to access data when it is needed. We are currently in discussions with operators about plan availability and fulfilment. Our intended product is operator-backed data cards that can be issued to users; coverage and fulfilment will depend on the partners and regions available.

> **Current status:** LinkWorld is a prototype. The public app uses Arbitrum Sepolia testnet assets. It does not currently activate a commercial SIM/eSIM or provide real mobile data.

## Try the demo

[Open LinkWorld](https://186.244.215.115/)

The app currently demonstrates two separate experiences:

- **LinkWorld testnet flow:** connect a wallet on Arbitrum Sepolia, register, and explore the MockUSDT deposit and connectivity-card prototype.
- **Roamzy data explorer:** view live provider data, compare usage rates, estimate costs, and try a clearly labelled browser-only checkout simulation.

These are prototypes. Test tokens have no intended real-world value, and the checkout simulation does not purchase or activate service.

## What works in the demo

### Arbitrum Sepolia prototype

- Connect a wallet using MetaMask and interact with the app on **Arbitrum Sepolia** (chain ID `421614`).
- Explore the test registration and deposit flow using the project's **MockUSDT** token.
- The current concept uses deposit tiers of **10, 20, 50, and 100 MockUSDT**. The product experiment explores **10 USDT for one one-day unlimited-data card**, with a choice of supported destination.
- View the app's connectivity-card and account flows as testnet prototypes.

To request MockUSDT, email [linkworldone@outlook.com](mailto:linkworldone@outlook.com) with your **public wallet address**. Never send a seed phrase, private key, password, or recovery code.

You will also need **Arbitrum Sepolia ETH** for testnet transaction fees. Ethereum Sepolia ETH is on a different network and cannot be used directly for Arbitrum Sepolia transactions. Do not use mainnet assets in this demo.

### Roamzy API integration

The [Roamzy explorer](https://186.244.215.115/roamzy) connects to Roamzy's public API through LinkWorld's Go backend. It currently reads:

- Service status
- Country and region catalog, including coverage and usage rates
- Available payment networks and the provider's minimum top-up
- Country-specific details
- Indicative cost estimates for a selected destination and data volume

The LinkWorld backend exposes these read and estimate routes:

- `GET /api/roamzy/status`
- `GET /api/roamzy/countries`
- `GET /api/roamzy/payment-options`
- `GET /api/roamzy/countries/:slug`
- `POST /api/roamzy/estimate`

The checkout on this page is a **local browser simulation only**. It does not call Roamzy's order-creation endpoint, connect a wallet, send a payment, create an invoice, or activate an eSIM. The displayed payment options are provider information; LinkWorld does not currently process those payments. Roamzy's public API describes order creation as a real order and payment-invoice operation, and does not document a sandbox order mode. Real ordering remains disabled while we design and validate a safe operator, account, and payment flow.

Roamzy is an API integration for live information; it is separate from the Arbitrum Sepolia MockUSDT prototype. Testnet assets cannot pay for Roamzy orders.

## Working with telecom operators

We are currently engaging with telecom operators to understand plan inventory, regional coverage, pricing, and fulfilment. Our goal is to make connectivity available through operator-backed data cards, with clear information about where each plan works and how long it lasts.

Operator integrations and real-world card delivery are still in progress. We will announce supported operators, destinations, and fulfilment details when those flows are ready. If you represent an operator or connectivity provider, we would be glad to hear from you.

## If an Arbitrum Sepolia deposit fails

Approval and deposit are separate transactions. If approval succeeds but the deposit fails:

- Confirm MetaMask is on Arbitrum Sepolia and the wallet has completed the app's test registration.
- Read the wallet's error before retrying.
- If MetaMask says the maximum fee is below the block base fee, refresh the fee estimate or use the wallet's suggested fee. Network fees change; no fixed fee setting is guaranteed.
- Review the approval amount and only approve the amount you intend to deposit.
- If the problem continues, send the team the public transaction hash and error message. Never share wallet secrets.

## Technology

- **Frontend:** React, TypeScript, Vite
- **Wallet integration:** wagmi, RainbowKit, viem
- **Backend:** Go, Gin, GORM; SQLite and PostgreSQL support
- **Smart contracts:** Solidity, Hardhat, OpenZeppelin
- **Test network:** Arbitrum Sepolia

## What's next

Our immediate work is focused on operator conversations, validating coverage and plan fulfilment, and shaping a purchase experience that is clear about price, destination, and service duration. Longer term, we want to explore flexible connectivity plans—including pay-later options—so users can stay connected across borders without paying for more than they need.

LinkWorld is at an early stage, and we are learning from every test and conversation. Suggestions, issue reports, operator introductions, and partnership inquiries are very welcome.

## Contact

- **Email:** [linkworldone@outlook.com](mailto:linkworldone@outlook.com)
- **X:** [@Mandyzix](https://x.com/Mandyzix)
- **Telegram:** [@linkworldteam](https://t.me/linkworldteam)

Thank you for trying LinkWorld and helping us improve.

---

*LinkWorld is an experimental project. The demo uses testnet tokens and does not guarantee real mobile coverage, eSIM/SIM activation, or commercial availability.*
