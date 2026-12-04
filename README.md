# Product Management API

A REST API built with **Go** and the **Gin** framework that creates products with request validation. It demonstrates JSON **binding** (`ShouldBindJSON`) and **validation** using struct tags.

## Table of Contents
- [Features](#features)
- [Tech Stack](#tech-stack)
- [Project Structure](#project-structure)
- [Getting Started](#getting-started)
- [API Documentation](#api-documentation)
- [How Binding and Validation Work](#how-binding-and-validation-work)
- [Postman Testing](#postman-testing)
- [Test Summary](#test-summary)

## Features
- `POST /products` endpoint implemented in the `createProduct` handler
- JSON request binding with `ShouldBindJSON()`
- Field validation using struct tags (`binding:"..."`)
- `201 Created` for valid requests, `400 Bad Request` for invalid ones
- Clear, field-level error messages (using JSON field names)
- Handles wrong data types and malformed JSON

## Tech Stack
| Component | Version |
|---|---|
| Go | 1.21+ |
| Gin | v1.9.1 |
| Testing tool | Postman |

## Project Structure
```
product-management-api/
├── main.go                                  # Product struct, handler, router
├── go.mod / go.sum                          # Dependencies
├── Product-API.postman_collection.json      # Importable Postman tests
├── screenshots/                             # Postman screenshots used below
└── README.md
```

## Getting Started

**Prerequisites:** Go 1.21 or later and Postman.

```bash
# 1. Clone the repository
git clone https://github.com/niranjanavijayk/product-management-api.git
cd product-management-api

# 2. Install dependencies
go mod tidy

# 3. Run the server
go run main.go
```

The server starts on **http://localhost:8080**.

## API Documentation

### `POST /products`
Creates a product after validating the request body.

**Headers:** `Content-Type: application/json`

**Request body**

| Field | Type | Validation | Tag |
|---|---|---|---|
| `productName` | string | Required, minimum 3 characters | `required,min=3` |
| `description` | string | Required | `required` |
| `price` | number | Must be greater than 0 | `required,gt=0` |
| `category` | string | Required | `required` |
| `stock` | integer | Must be greater than or equal to 0 | `gte=0` |
| `email` | string | Required, valid email address | `required,email` |

**Example request**
```json
{
  "productName": "Wireless Mouse",
  "description": "Ergonomic 2.4GHz wireless mouse",
  "price": 799.5,
  "category": "Electronics",
  "stock": 25,
  "email": "seller@example.com"
}
```

**Responses**

| Status | Meaning |
|---|---|
| `201 Created` | Product is valid |
| `400 Bad Request` | Validation failed, wrong data type, or malformed JSON |

`201 Created`
```json
{
  "message": "Product created successfully",
  "product": {
    "productName": "Wireless Mouse",
    "description": "Ergonomic 2.4GHz wireless mouse",
    "price": 799.5,
    "category": "Electronics",
    "stock": 25,
    "email": "seller@example.com"
  }
}
```

`400 Bad Request` (example: invalid email)
```json
{
  "error": "invalid request",
  "details": {
    "email": "must be a valid email address"
  }
}
```

## How Binding and Validation Work

**Binding** converts the incoming JSON body into a Go struct. In `createProduct`, `c.ShouldBindJSON(&product)` reads the request body and decodes it into the `Product` struct, matching JSON keys to fields through the `json:"..."` tags. If the JSON is malformed or a value has the wrong type (for example `"price": "abc"` for a `float64`), binding fails with an error.

**Validation** checks the bound values against rules declared as `binding:"..."` struct tags. Gin passes these tags to the `go-playground/validator` library, and `ShouldBindJSON` runs validation automatically right after decoding:

```go
type Product struct {
    ProductName string  `json:"productName" binding:"required,min=3"`
    Description string  `json:"description" binding:"required"`
    Price       float64 `json:"price"       binding:"required,gt=0"`
    Category    string  `json:"category"    binding:"required"`
    Stock       int     `json:"stock"       binding:"gte=0"`
    Email       string  `json:"email"       binding:"required,email"`
}
```

**Error handling.** `ShouldBindJSON` only returns an error and does not write a response, so the handler decides the outcome: any error returns `400 Bad Request` with readable messages, otherwise `201 Created` is returned. The `formatError` helper separates validation errors, wrong-type errors, and malformed JSON so each gets a clear message.

> **Note:** `stock` is an `int`, so omitting it defaults to `0`, which satisfies `gte=0`.

## Postman Testing

Import `Product-API.postman_collection.json` into Postman, or create a `POST http://localhost:8080/products` request with a raw JSON body.

### 1. Valid product details: `201 Created`
![Valid product](screenshots/01-valid-product-201.png)

### 2. Product name with fewer than 3 characters: `400 Bad Request`
![Short product name](screenshots/02-short-name-400.png)

### 3. Invalid email address: `400 Bad Request`
![Invalid email](screenshots/03-invalid-email-400.png)

### 4. Negative price: `400 Bad Request`
![Negative price](screenshots/04-negative-price-400.png)

### 5. Incorrect data type for price: `400 Bad Request`
![Wrong price type](screenshots/05-wrong-price-type-400.png)

### Server running
![Server running](screenshots/06-server-running.png)

## Test Summary

| # | Scenario | Input | Expected | Result |
|---|---|---|---|---|
| 1 | Valid product | All fields valid | 201 | Pass |
| 2 | Short name | `"productName": "Ab"` | 400 | Pass |
| 3 | Invalid email | `"email": "seller@@example"` | 400 | Pass |
| 4 | Negative price | `"price": -10` | 400 | Pass |
| 5 | Wrong price type | `"price": "abc"` | 400 | Pass |

## Author
**Niranjana Vijay K**
GitHub: [@niranjanavijayk](https://github.com/niranjanavijayk)
