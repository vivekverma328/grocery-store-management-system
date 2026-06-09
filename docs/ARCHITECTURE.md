# Architecture Diagram

## High-Level System Architecture

```mermaid
flowchart TD
    A[Frontend: HTML CSS JavaScript] --> B[Routes: Gorilla Mux]

    B --> C[Middleware]
    C --> C1[JSON Middleware]
    C --> C2[CORS Middleware]
    C --> C3[Logger Middleware]
    C --> C4[Auth Middleware]
    C --> C5[Role Middleware]

    B --> D[Handlers]

    D --> E[Services]
    E --> F[Repositories]
    F --> G[(PostgreSQL Database)]

    E --> H[Utils]
    D --> H

    H --> H1[Validation]
    H --> H2[API Errors]
    H --> H3[JSON Response]
```

---

## Layered Backend Architecture

```mermaid
flowchart LR
    A[HTTP Request] --> B[Handler]
    B --> C[Service]
    C --> D[Repository]
    D --> E[(Database)]
    E --> D
    D --> C
    C --> B
    B --> F[JSON Response]
```

---

## Business Flow

```mermaid
flowchart TD
    A[Customer Signup/Login] --> B[JWT Token]
    B --> C[Browse Products]
    C --> D[Add Products to Cart]
    D --> E[Place Order]
    E --> F[Create Order]
    E --> G[Create Order Items]
    E --> H[Reduce Product Stock]
    E --> I[Clear Cart]

    J[Admin/Staff Login] --> K[Manage Products]
    J --> L[View All Orders]
    J --> M[Update Order Status]
    J --> N[View Dashboard]
    J --> O[Generate Store Summary]
```

---

## Database Relationship Diagram

```mermaid
erDiagram
    AUTH_USERS ||--o{ CARTS : owns
    CARTS ||--o{ CART_ITEMS : contains
    PRODUCTS ||--o{ CART_ITEMS : added_to

    AUTH_USERS ||--o{ ORDERS : places
    ORDERS ||--o{ ORDER_ITEMS : contains
    PRODUCTS ||--o{ ORDER_ITEMS : purchased_as

    AUTH_USERS {
        int id
        string name
        string email
        string password_hash
        string role
        timestamp created_at
    }

    PRODUCTS {
        int id
        string name
        decimal price
        int stock
    }

    CARTS {
        int id
        int user_id
        timestamp created_at
    }

    CART_ITEMS {
        int id
        int cart_id
        int product_id
        int quantity
    }

    ORDERS {
        int id
        int user_id
        decimal total_amount
        string status
        timestamp created_at
    }

    ORDER_ITEMS {
        int id
        int order_id
        int product_id
        int quantity
        decimal price_at_purchase
    }
```

---

## Request Flow Example: Place Order

```mermaid
sequenceDiagram
    participant Frontend
    participant Handler
    participant Service
    participant Repository
    participant Database

    Frontend->>Handler: POST /api/v1/orders + JWT
    Handler->>Service: PlaceOrder(userID)
    Service->>Repository: PlaceOrder(userID)
    Repository->>Database: Begin Transaction
    Repository->>Database: Fetch cart items
    Repository->>Database: Validate stock
    Repository->>Database: Insert order
    Repository->>Database: Insert order_items
    Repository->>Database: Update product stock
    Repository->>Database: Clear cart
    Repository->>Database: Commit Transaction
    Repository->>Service: Order
    Service->>Handler: Order
    Handler->>Frontend: JSON response
```
