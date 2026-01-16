# Go Hiring Challenge

This repository contains a Go application for managing products and their prices, including functionalities for CRUD operations and seeding the database with initial data.

## Project Structure

1. **cmd/**: Contains the main application and seed command entry points.

   - `server/main.go`: The main application entry point, serves the REST API.
   - `seed/main.go`: Command to seed the database with initial product data.

2. **app/**: Contains the application logic.
3. **sql/**: Contains a very simple database migration scripts setup.
4. **models/**: Contains the data models and repositories used in the application.
5. `.env`: Environment variables file for configuration.

## Setup Code Repository

1. Create a github/bitbucket/gitlab repository and push all this code as-is.
2. Create a new branch, and provide a pull-request against the main branch with your changes. Instructions to follow.

## Application Setup

- Ensure you have Go installed on your machine.
- Ensure you have Docker installed on your machine.
- Important makefile targets:
  - `make tidy`: will install all dependencies.
  - `make docker-up`: will start the required infrastructure services via docker containers.
  - `make seed`: ⚠️ Will destroy and re-create the database tables.
  - `make test`: Will run the tests.
  - `make run`: Will start the application.
  - `make docker-down`: Will stop the docker containers.

Follow up for the assignemnt here: [ASSIGNMENT.md](ASSIGNMENT.md)

## API

### GET `/catalog`

- Returns a paginated list of products with category metadata.
- Supports query params: `offset`, `limit` (defaults: 0/10, limit must be 1–100), `category` (category code), and `priceLessThan`.
- Response includes `total` count plus a list of `{code, price, category: {code, name}}`.

### GET `/catalog/{code}`

- Returns a single product with its category and variants.
- Variants without explicit price inherit the product price.
- Variant payload: `{name, sku, price}`.

### GET `/categories`

- Streams `{code, name}` for every category so consumers can populate filters.

### POST `/categories`

- Creates a new category from `{code, name}` JSON.
- Codes are normalized to uppercase; duplicates return `409 Conflict`.
