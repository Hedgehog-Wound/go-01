# Cashtrail

Cashtrail is a small Go CLI for summarizing household transactions and projecting recurring subscriptions.

It accepts JSON input files for one-off transactions and monthly subscriptions, then prints a compact report with category totals, net cash flow, and upcoming recurring charges.

## Usage

```powershell
go run ./cmd/cashtrail -transactions examples/transactions.json -subscriptions examples/subscriptions.json -from 2026-08-01 -to 2026-10-31
```

## Input

Transactions:

```json
[
  {
    "id": "txn-001",
    "date": "2026-08-03",
    "description": "Salary",
    "category": "income",
    "amount": 4200.00
  }
]
```

Subscriptions:

```json
[
  {
    "name": "Streaming",
    "category": "entertainment",
    "amount": 18.99,
    "started_at": "2026-01-31",
    "interval_months": 1
  }
]
```

## Tests

```powershell
go test ./...
```
