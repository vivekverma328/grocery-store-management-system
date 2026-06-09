# Grocery Store Management System

A full-stack Grocery Store Management System built with Go, PostgreSQL, JWT Authentication, and Vanilla JavaScript following a layered architecture.

## Features
- Authentication & Authorization (Admin, Staff, Customer)
- Product Management
- Inventory Tracking
- Cart Management
- Order Management
- Admin Dashboard
- AI Store Summary

## Tech Stack
- Go
- PostgreSQL
- Gorilla Mux
- JWT
- HTML/CSS/JavaScript

## Architecture

Frontend -> Handlers -> Services -> Repositories -> PostgreSQL

## Running Locally

1. Create .env
2. Run: go mod tidy
3. Run: go run main.go
4. Open frontend/index.html

## Future Enhancements
- Staff Management
- Product Categories
- Real OpenAI Integration
- Docker Deployment
