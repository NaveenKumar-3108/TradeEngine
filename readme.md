## TradeEngine
Place limit order

## Prerequisites

- **Go:** v1.23+
- **MYSQL:** v1.10.9
- **Git**

## Getting Started

### 1. Clone the Repository

```bash
git clone https://github.com/NaveenKumar-3108/TradeEngine.git
```

### 2. Configure the Database

Update `dbconfig.toml` with your Mysql credentials: 

```toml
[database]
PostgresServer= "localhost"
PostgresPort= 5432
PostgresUser= "postgres"
PostgresPassword = "Root"
PostgresDatabase = "postgres"
PostgresDBType = "postgres"
```

### 3. Initialize & Run

```bash
go mod tidy
go run cmd/server/main.go
```

App will start on: `http://localhost:29105` 

## 4. LOG file 
To track execution flow and for debugging purpose, the application generates logs during runtime.
LOCATION : log/logfile19042025.12.20.03.610924298.txt

## Database details in separate file
database_schema.sql

## Author
Maintained by NaveenKumar A. 

## Sample API Requests 
1. API: To add currency pairs
Method: POST
Route: /api/pairs
Host: localhost:29105

sample request:
http://localhost:29105/api/pairs

**Sample Request** (Success):
```json
{
    "base":"BTC",
    "quote":"USDT"
}
```

**Sample Response** (Success):
```json
{ 
    "status":"S",
    "msg":"Uploaded Successfully"
}
```

**Sample Response** (error):
```json
{ 
    "status":"E",
    "msg":"Reqired data is missing"
}
```

2. API: To Place orders
Method: POST
Route: /api/orders
Host: localhost:29105

sample request:
http://localhost:29105/api/orders

**Sample Request** (Success):
```json
{
  "pair": "BTC/USD",
  "side": "sell",
  "price": 29500.00,
  "quantity": 0.2,
  "user_id": 104
}
```

**Sample Response** (Success):
```json
{
    "order_details": {
        "id": 9,
        "user_id": 104,
        "pair": "BTC/USD",
        "side": "sell",
        "price": 29500,
        "quantity": 0.2,
        "filled_quantity": 0,
        "status": "open",
        "createdat": "2025-08-10T14:31:40.3095096-07:00"
    },
    "status": "S",
    "msg": "Order Placed Successfully"
}
```

**Sample Response** (error):
```json
{
    "order_details": {
        "id": 0,
        "user_id": 0,
        "filled_quantity": 0,
        "status": "",
        "createdat": "0001-01-01T00:00:00Z"
    },
    "status": "E",
    "msg": "Unsupported currency pairs"
}

```

3. API: To Fetch OrderBook
Method: GET
Route: /api/orderbook
Host: localhost:29105

sample request:
http://localhost:29105/api/orderbook?pair=BTC/USD&depth=10


**Sample Response** (Success):
```json
{
    "status": "success",
    "msg": "Fetched Sucessfully",
    "buy": [
        {
            "price": 29500,
            "quantity": 0.3
        }
    ],
    "sell": [
        {
            "price": 29500,
            "quantity": 1
        }
    ]
}
```

**Sample Response** (error):
```json
{
    "status": "E",
    "msg": "missing  query param"
}
```

4. API: To Fetch UserOrders
Method: GET
Route: /api/orders
Host: localhost:29105

sample request:
http://localhost:29105/api/orders?user_id=104


**Sample Response** (Success):
```json
{
    "orders": [
        {
            "id": 9,
            "user_id": 104,
            "pair": "BTC/USD",
            "side": "sell",
            "price": 29500,
            "quantity": 0.2,
            "filled_quantity": 0,
            "status": "open",
            "createdat": "2025-08-10T14:31:40.299084Z"
        }
    ],
    "status": "success",
    "msg": "Fetched Sucessfully"
}
```

**Sample Response** (error):
```json
{
    "status": "E",
    "msg": "No records Found"
}
```