# 🛒 Shop Server (Go)
 
A web-based shop application written in Go with user authentication and product management.  
Users can register, log in, and manage products through a clean HTML/CSS interface rendered on the server.  
The project focuses on backend development, clean architecture, and JWT-based authentication.
 
---
 
## 📚 Contents
 
- [🛒 Shop Server (Go)](#-shop-server-go)
  - [📚 Contents](#-contents)
  - [✨ Features](#-features)
  - [📸 Screenshots](#-screenshots)
    - [Sign In](#sign-in)
    - [Sign Up](#sign-up)
    - [Home](#home)
    - [Edit Product](#edit-product)
    - [Cart](#cart)
  - [🔐 Authentication](#-authentication)
  - [🛒 Shopping Cart](#-shopping-cart)
- [🧱 Tech Stack](#-tech-stack)
  - [Backend](#backend)
  - [Frontend](#frontend)
- [📂 Project Structure](#-project-structure)
  - [🗄 Database](#-database)
  - [⚙️ Configuration](#️-configuration)
- [🚀 How to Run](#-how-to-run)
  - [Prerequisites](#prerequisites)
  - [🔑 Environment Variables](#-environment-variables)
  - [Installation](#installation)
---
 
## ✨ Features
 
- User registration and login with email & password
- JWT-based session management via HTTP cookie (24h expiry)
- Password hashing with bcrypt
- Protected routes — only authenticated users can access products
- Create, view, edit, and delete products
- User-linked shopping cart with quantity management
- SQLite database with proper constraints and foreign keys
- HTML templates using Go's `html/template`
- Clean separation of concerns (handlers / storage / auth / config)
- Structured logging with `log/slog`
- Simple, clean UI with custom CSS
---
 
## 📸 Screenshots
 
### Sign In
![Sign In](screenshots/login.png)
 
### Sign Up
![Sign Up](screenshots/register.png)
 
### Home
![Home](screenshots/home.png)
 
### Edit Product
![Edit Product](screenshots/edit.png)

### Cart
![Cart](screenshots/cart.png)
 
---
 
## 🔐 Authentication
 
The app uses **JWT tokens** stored in HTTP cookies to identify users across requests.
 
**How it works:**
1. 📝 User registers with email & password — password is hashed with **bcrypt** before storage.
2. 🔑 On login, credentials are verified and a signed **JWT** is issued (valid for 24 hours).
3. 🛡 Every protected route passes through `RequireAuth` middleware that validates the token.
4. 🚪 On logout, the cookie is cleared from the browser.
---

## 🛒 Shopping Cart

Each user has their own persistent cart linked to their account.

**How it works:**
1. 🛍 On the home page, each product has an **Add** button — clicking it adds the item to the cart.
2. ➕➖ Once in the cart, quantity can be increased or decreased directly from the product card.
3. 🗑 Decreasing quantity to 0 removes the item from the cart automatically.
4. 📋 The cart page shows all items, individual prices, and the total sum.

---
 
# 🧱 Tech Stack
 
### Backend
 
![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go&logoColor=white)
![net/http](https://img.shields.io/badge/net/http-Standard-blue)
![html/template](https://img.shields.io/badge/html/template-Standard-orange)
![SQLite](https://img.shields.io/badge/SQLite-modernc-blue?logo=sqlite)
![JWT](https://img.shields.io/badge/JWT-HS256-purple)
![bcrypt](https://img.shields.io/badge/bcrypt-golang.org/x/crypto-green)
![Clean Architecture](https://img.shields.io/badge/Architecture-Clean-brightgreen)
 
### Frontend
 
![HTML](https://img.shields.io/badge/HTML5-orange?logo=html5&logoColor=white)
![CSS](https://img.shields.io/badge/CSS3-blue?logo=css3&logoColor=white)
 
---
 
# 📂 Project Structure
 
```
shop-server/
├── cmd/
│   └── main.go
├── config/
│   └── local.yaml
├── internal/
│   ├── auth/
│   │   ├── islogged.go
│   │   ├── jwt.go
│   │   └── middleware.go
│   ├── config/
│   │   └── config.go
│   ├── handlers/
│   │   ├── cart.go
│   │   ├── createProduct.go
│   │   ├── deleteProduct.go
│   │   ├── getProduct.go
│   │   ├── handler.go
│   │   ├── helpers.go
│   │   ├── home.go
│   │   ├── login.go
│   │   ├── logout.go
│   │   ├── register.go
│   │   └── updateProduct.go
│   ├── logger/
│   │   └── logger.go
│   ├── product/
│   │   └── product.go
│   ├── storage/
│   │   ├── sqlite/
│   │   │   └── sqlite.go
│   │   └── storage.db
│   └── templates/
│       ├── base.html
│       ├── cart.html
│       ├── edit.html
│       ├── home.html
│       ├── login.html
│       └── register.html
├── static/
│   ├── css/
│   │   ├── auth.css
│   │   ├── base.css
│   │   ├── cart.css
│   │   ├── edit.css
│   │   └── home.css
│   └── icons/
│       ├── cart.svg
│       └── logout.svg
├── screenshots/
│   ├── login.png
│   ├── register.png
│   ├── home.png
│   ├── edit.png
│   └── cart.png
├── .env
├── .env.example
├── .gitignore
├── docker-compose.yml
├── Dockerfile
├── go.mod
├── go.sum
├── Makefile
└── README.md
```
 
---
 
### 🗄 Database
 
SQLite database with three tables:
 
**`users`**
 
| Column        | Type    | Description                       |
| ------------- | ------- | --------------------------------- |
| id            | INTEGER | Primary key (AUTOINCREMENT)       |
| email         | TEXT    | User email (UNIQUE, NOT NULL)     |
| password_hash | TEXT    | bcrypt-hashed password (NOT NULL) |
 
**`products`**
 
| Column | Type    | Description                          |
| ------ | ------- | ------------------------------------ |
| id     | INTEGER | Primary key (AUTOINCREMENT)          |
| name   | TEXT    | Product name (UNIQUE, NOT NULL)      |
| price  | INTEGER | Price in units (NOT NULL, CHECK > 0) |
 
**`cart_items`**

| Column     | Type    | Description                         |
| ---------- | ------- | ----------------------------------- |
| user_id    | INTEGER | FK → users(id) ON DELETE CASCADE    |
| product_id | INTEGER | FK → products(id) ON DELETE CASCADE |
| quantity   | INTEGER | Item count (NOT NULL, CHECK > 0)    |
|            |         | PRIMARY KEY (user_id, product_id)   |
 
---
 
### ⚙️ Configuration
 
The app is configured via `config/local.yaml` and environment variables.
 
`config/local.yaml`:
```yaml
env: local
storage_path: "./internal/storage/storage.db"
http_server:
  address: ":5001"
  timeout: 4s
  idle_timeout: 10s
```
 
---
 
# 🚀 How to Run
 
### Prerequisites
 
Make sure you have the following installed:
 
- **Go** (version 1.21+ recommended)
- **SQLite3** (for database)
- **Make** (optional, for `make` commands)
- **Docker** (optional)
### 🔑 Environment Variables
 
Create a `.env` file in the project root:
 
```bash
JWT_SECRET=your_secret_here
```
 
You can use `.env.example` as a starting point:
 
```bash
cp .env.example .env
```
 
---
 
### Installation
 
1. **Clone the repository:**
```bash
git clone https://github.com/onaq21/shop-server
cd shop-server
```
 
2. **Install Go dependencies:**
```bash
go mod tidy
```
 
3. **Run the application:**
- Using Go directly:
```bash
export JWT_SECRET=your_secret_here
go run ./cmd/main.go
```
 
- Using Make (loads `.env` automatically):
```bash
make service-run
```

- Using Docker:
```bash
make docker-up     # Start the Docker container
make docker-down   # Stop the Docker container
```
 
4. **Access the web interface:**
Open your browser and go to:
 
```
http://localhost:5001
```

