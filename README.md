# 📑 Billing & Fees API

A **Fees API** built with [Encore](https://encore.dev) and [Temporal](https://temporal.io), designed to support **progressive accrual of fees** during a billing period.  
Bills are managed as **Temporal workflows**, allowing items to be added until the billing is closed.  

At closure, the system provides:
- The **total amount being charged**  
- The **full list of items** included in the bill  

---

## 🚀 Features & Requirements

- ✅ Create a new bill (workflow started at the beginning of fee period)  
- ✅ Add line items to an existing open bill  
- ✅ Close an active bill and return:
  - Total amount charged  
  - All items being charged  
- ✅ Reject new items if bill is already closed  
- ✅ Query both **open** and **closed** bills  
- ✅ Handle multiple currencies (`USD`, `GEL`)  
- ✅ Temporal signals used for item accrual and bill closure  
- ✅ Unit tests included  
- ✅ Local Temporal development using **Temporalite**  

---

## 📦 Prerequisites

Make sure you have the following installed:

- **Go** ≥ 1.18  
- **Encore** → [Install](https://encore.dev/docs/install)  
- **Temporalite** → local Temporal server  
- **Docker** → for local DB and Temporalite  

---

## ⚙️ Setup & Run Locally

1. Clone the repository:
   ```bash
   git clone https://github.com/yourname/billing-api.git
   cd billing-api
2. Run temporalite:
   ```bash
    temporalite start --namespace default &
3. Run encore application:
   ```bash
    encore run

## 📖 API Description

Below are the key endpoints exposed by the Fees API.  
All requests are **JSON** over HTTP.  

---

### ➕ Add Item to Billing
`POST http://localhost:4000/v1/billing/items`

Adds one or more line items to an existing **open billing**.  
Line items cannot be added to a closed billing.  

```json
{
  "billing_id": "string (UUID)",
  "activity_id": "string (UUID)",
  "items": [
    {
      "item_name": "string",
      "currency": "usd|gel",
      "value": "decimal string (e.g. 10.50)",
      "currency_rate": "decimal string (optional, rate vs. billing currency)"
    }
  ]
}
```

### ➕ Create Billing
`POST http://localhost:4000/v1/billing`

Starts a new **billing workflow** in Temporal for a given account.  
The workflow stays active until the billing is closed.

#### Request Body
```json
{
  "account_name": "string",
  "currency": "usd|gel"
}
```

#### Response
```json
{
  "activity_id": "string",
}
```
---

### 🔒 Close Billing
`POST http://localhost:4000/v1/billing/close`

Closes an **active billing workflow**.  
After closing, the bill is marked as charged, and no more line items can be added.  

#### Request Body
```json
{
  "activity_id": "string (UUID)",
  "billing_id": "string (UUID)"
}
```
---
### 📂 List Open Billings
`GET http://localhost:4000/v1/billing/open`

Returns all currently **open billings** (active workflows not yet closed).  

#### Response
```json
{
  "billing": [
    {
      "billing_id": "string (UUID)",
      "activity_id": "string (UUID)",
      "account_name": "string",
      "is_open": true,
      "is_total_amount_charged": false,
      "close_datetime": "string (timestamp)",
      "total_amount": "string (decimal)",
      "currency": "usd|gel",
      "created_at": "string (timestamp)",
      "updated_at": "string (timestamp)"
    }
  ]
}
```
---
### 📂 List Closed Billings
`GET http://localhost:4000/v1/billing/closed`

Returns all currently **closed billings** 

#### Response
```json
{
  "billing": [
    {
      "billing_id": "string (UUID)",
      "activity_id": "string (UUID)",
      "account_name": "string",
      "is_open": true,
      "is_total_amount_charged": false,
      "close_datetime": "string (timestamp)",
      "total_amount": "string (decimal)",
      "currency": "usd|gel",
      "created_at": "string (timestamp)",
      "updated_at": "string (timestamp)"
    }
  ]
}
```
### 📂 List Billings Items
`GET http://localhost:4000/v1/billing/:billingID`

#### Path parameters
```sh
billingID: string  
```

#### Response
```json
{
  "billing_id": "string (UUID)",
  "items": [
    {
      "item_id": "string (UUID)",
      "item_name": "string",
      "currency": "usd|gel",
      "add_datetime": "string (timestamp)",
      "value": "string (decimal)"
    }
  ]
}

```
### 📊 Range Open Billings
`POST http://localhost:4000/v1/billing/range`

Fetches open billings filtered by a date/time range.

#### Request Body
```json
{
  "start_date": "string (timestamp, ISO8601)",
  "end_date": "string (timestamp, ISO8601)"
}

```

#### Response
```json
{
  "billing": [
    {
      "billing_id": "string (UUID)",
      "activity_id": "string (UUID)",
      "account_name": "string",
      "is_open": true,
      "currency": "usd|gel",
      "created_at": "string (timestamp)",
      "updated_at": "string (timestamp)"
    }
  ]
}

```
---


## 🏃 Example Flow (Local Run)

Once the app is running at **http://localhost:4000**, you can walk through a typical billing lifecycle:

---

### 1 Create a new billing
```sh
curl -X POST 'http://localhost:4000/v1/billing' \
  -d '{"account_name": "test-1", "currency": "usd"}'
```
Response sample:
```sh
{
  "activity_id": "8d9eb892-7935-4f78-9a61-e6851c281362"
}
```

### 2 Verify the bill was opened
```sh
curl 'http://localhost:4000/v1/billing/open'
```
Response sample:
```sh
{
  "billing": [
    {
      "billing_id": "65956143-c2e2-44d5-a2e0-b3c784ed4e0a",
      "activity_id": "3e4250a3-ba6d-4e43-93df-8bba8cafea59",
      "account_name": "test-2",
      "is_open": true,
      "is_total_amount_charged": false,
      "close_datetime": "0001-01-01T00:00:00Z",
      "total_amount": "0",
      "currency": "gel",
      "created_at": "2025-08-28T17:06:45.394622+03:00",
      "updated_at": "2025-08-28T17:06:45.394622+03:00"
    }
  ]
}
```
### 3 Add items to an open billing

```sh
curl -X POST 'http://localhost:4000/v1/billing/items' \
  -d '{
    "billing_id": "3928ef79-758c-4292-8633-dbc6b933d2fa",
    "activity_id":"8d9eb892-7935-4f78-9a61-e6851c281362",
    "items":[
      { "item_name":"bil-1-item1", "currency": "gel", "value": "120.2" },
      { "item_name":"bil-1-item-2", "currency": "usd", "value": "10.0" }
    ]
  }'
```

### 4 Verify bill with items
```sh
curl 'http://localhost:4000/v1/billing/open'

or

curl 'http://localhost:4000/v1/billing/items/65956143-c2e2-44d5-a2e0-b3c784ed4e0a'
```
Response:
```sh
{
  "billing": [
    {
      "billing_id": "3928ef79-758c-4292-8633-dbc6b933d2fa",
      "activity_id": "8d9eb892-7935-4f78-9a61-e6851c281362",
      "account_name": "test-1",
      "is_open": true,
      "is_total_amount_charged": false,
      "close_datetime": "0001-01-01T00:00:00Z",
      "total_amount": "52.92",
      "currency": "usd",
      "created_at": "2025-08-28T17:06:14.295811+03:00",
      "updated_at": "2025-08-28T17:18:56.745085+03:00",
      "items": [
        {
          "item_id": "5df6e87b-2092-4c51-a7b9-7271c6fd5099",
          "item_name": "bil-1-item1",
          "currency": "gel",
          "add_datetime": "2025-08-28T17:18:56.745085+03:00",
          "value": "120.20"
        },
        {
          "item_id": "8e4860e2-0b57-4115-8c61-350c24b28a67",
          "item_name": "bil-1-item-2",
          "currency": "usd",
          "add_datetime": "2025-08-28T17:18:56.745085+03:00",
          "value": "10.00"
        }
      ]
    }
  ]
}
```
### 5 Close bill
```sh
curl -X POST 'http://localhost:4000/v1/billing/close' \
  -d '{"activity_id": "8d9eb892-7935-4f78-9a61-e6851c281362", "billing_id": "3928ef79-758c-4292-8633-dbc6b933d2fa"}'
```
Response:
```sh
{
  "billing": [
    {
      "billing_id": "3928ef79-758c-4292-8633-dbc6b933d2fa",
      "activity_id": "8d9eb892-7935-4f78-9a61-e6851c281362",
      "account_name": "test-1",
      "is_open": false,
      "is_total_amount_charged": true,
      "close_datetime": "2025-08-28T17:29:16.705257+03:00",
      "total_amount": "52.92",
      "currency": "usd",
      "created_at": "2025-08-28T17:06:14.295811+03:00",
      "updated_at": "2025-08-28T17:29:16.705257+03:00",
      "items": [
        {
          "item_id": "5df6e87b-2092-4c51-a7b9-7271c6fd5099",
          "item_name": "bil-1-item1",
          "currency": "gel",
          "add_datetime": "2025-08-28T17:18:56.745085+03:00",
          "value": "120.20"
        },
        {
          "item_id": "8e4860e2-0b57-4115-8c61-350c24b28a67",
          "item_name": "bil-1-item-2",
          "currency": "usd",
          "add_datetime": "2025-08-28T17:18:56.745085+03:00",
          "value": "10.00"
        }
      ]
    }
  ]
}
```