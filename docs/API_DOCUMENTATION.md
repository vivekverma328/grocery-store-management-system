# API Documentation

Base URL:

```txt
http://localhost:8080/api/v1
```

## Authentication

Protected routes require this header:

```txt
Authorization: Bearer <jwt_token>
```

Roles used in this project:

```txt
admin
staff
customer
```

---

# Auth APIs

## Signup

```txt
POST /auth/signup
```

Auth required: No

### Request Body

```json
{
  "name": "Vivek",
  "email": "vivek@example.com",
  "password": "secret123"
}
```

### Success Response

```json
{
  "status": "success",
  "message": "Signup successful",
  "data": {
    "id": 1,
    "name": "Vivek",
    "email": "vivek@example.com",
    "role": "customer"
  }
}
```

---

## Login

```txt
POST /auth/login
```

Auth required: No

### Request Body

```json
{
  "email": "vivek@example.com",
  "password": "secret123"
}
```

### Success Response

```json
{
  "status": "success",
  "message": "Login successful",
  "data": {
    "token": "jwt_token_here",
    "role": "admin"
  }
}
```

---

# Product APIs

## Get Products

```txt
GET /products
```

Auth required: No

### Success Response

```json
{
  "status": "success",
  "data": [
    {
      "id": 1,
      "name": "Milk",
      "price": 60,
      "stock": 20
    }
  ]
}
```

---

## Get Product By ID

```txt
GET /products/{id}
```

Auth required: No

---

## Create Product

```txt
POST /products
```

Auth required: Yes  
Allowed roles: admin, staff

### Request Body

```json
{
  "name": "Rice",
  "price": 80,
  "stock": 50
}
```

---

## Update Product

```txt
PUT /products/{id}
```

Auth required: Yes  
Allowed roles: admin, staff

### Request Body

```json
{
  "name": "Rice",
  "price": 85,
  "stock": 40
}
```

---

## Delete Product

```txt
DELETE /products/{id}
```

Auth required: Yes  
Allowed roles: admin, staff

---

# Cart APIs

## Get Cart

```txt
GET /cart
```

Auth required: Yes  
Allowed roles: customer, admin, staff

### Success Response

```json
{
  "status": "success",
  "data": {
    "items": [
      {
        "id": 1,
        "product_id": 2,
        "name": "Milk",
        "price": 60,
        "quantity": 2,
        "subtotal": 120
      }
    ],
    "total": 120
  }
}
```

---

## Add Item To Cart

```txt
POST /cart/items
```

Auth required: Yes  
Allowed roles: customer, admin, staff

### Request Body

```json
{
  "product_id": 2,
  "quantity": 2
}
```

### Business Rules

- Quantity must be greater than 0
- Product must exist
- Requested quantity cannot exceed available stock
- Product with stock 0 cannot be added to cart

---

## Remove Cart Item

```txt
DELETE /cart/items/{itemId}
```

Auth required: Yes  
Allowed roles: customer, admin, staff

---

# Order APIs

## Place Order

```txt
POST /orders
```

Auth required: Yes  
Allowed roles: customer, admin, staff

### Request Body

```json
{}
```

### Business Rules

- Cart must not be empty
- Stock is checked again before order placement
- Order is created from cart items
- Product stock is reduced
- Cart is cleared after successful order
- Operation uses database transaction

---

## Get My Orders

```txt
GET /orders
```

Auth required: Yes  
Allowed roles: customer, admin, staff

### Success Response

```json
{
  "status": "success",
  "data": [
    {
      "id": 1,
      "user_id": 3,
      "total_amount": 120,
      "status": "pending",
      "created_at": "2026-06-07T10:30:00Z",
      "items": [
        {
          "id": 1,
          "product_id": 2,
          "name": "Milk",
          "quantity": 2,
          "price_at_purchase": 60,
          "subtotal": 120
        }
      ]
    }
  ]
}
```

---

# Admin Order APIs

## Get All Orders

```txt
GET /admin/orders
```

Auth required: Yes  
Allowed roles: admin, staff

---

## Update Order Status

```txt
PUT /admin/orders/{id}/status
```

Auth required: Yes  
Allowed roles: admin, staff

### Request Body

```json
{
  "status": "packed"
}
```

### Allowed Status Values

```txt
pending
packed
delivered
cancelled
```

---

# Dashboard APIs

## Get Dashboard Stats

```txt
GET /admin/dashboard
```

Auth required: Yes  
Allowed roles: admin, staff

### Success Response

```json
{
  "status": "success",
  "data": {
    "total_products": 10,
    "total_orders": 5,
    "pending_orders": 2,
    "delivered_orders": 3,
    "low_stock_items": 1,
    "revenue": 1500
  }
}
```

---

# AI Summary API

## Generate Store Summary

```txt
GET /admin/ai/store-summary
```

Auth required: Yes  
Allowed roles: admin, staff

### Success Response

```json
{
  "status": "success",
  "message": "AI store summary generated successfully",
  "data": {
    "summary": "Your store currently has 10 products and 5 total orders..."
  }
}
```

---

# Common Error Response

```json
{
  "status": "error",
  "message": "Invalid or expired token"
}
```

---

# Notes

- Products are public for browsing.
- Product creation, update, and deletion are protected for admin/staff.
- Cart and orders are linked to the logged-in user using JWT.
- Order placement uses a transaction to keep order creation, stock reduction, and cart cleanup consistent.
