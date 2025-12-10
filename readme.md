DISCOUNT ENGINE 

A lightweight rule-based Discount Engine that applies dynamic discount rules based on order amount and customer type.
Supports priority handling, percentage or fixed discounts, concurrency safety, and dynamic rule loading.

- Run the HTTP Server

Start the server:

go run ./cmd/server/main.go 


Server runs at:

http://localhost:8080

- API: Apply Discount

POST /apply-discount

Example Request:
{
  "order_total": 150,
  "customer_type": "regular"
}

Example Response:
{
  "applied_rule": "rule_1",
  "discount_amount": 15,
  "final_total": 135,
  "matched_rules": [
    {
      "rule_id": "rule_1",
      "description": "10% off for orders over $100",
      "priority": 1,
      "discount": 15,
      "final_total": 135
    }
  ],
  "message": "discount applied"
}

- Rule Definitions Loaded from rules.json

A rule can contain:

min_order_value

customer_type

discount_percentage

discount_fixed

priority

Example rule:

{
  "rule_id": "rule_1",
  "description": "10% off for orders over $100",
  "conditions": { "min_order_value": 100 },
  "discount_percentage": 10,
  "priority": 1
}


applied_discounts

- Engine Features

- Applies best matching discount rule

- Resolves conflicts by priority

- Breaks ties by highest monetary value

- Handles percentage and fixed discounts

- Fully concurrency safe

- All rules cached in memory for speed

- Saves applied discounts to DB

- Unit Tests

Run tests:

go test ./unit_test -v


Included test cases:

No discount applicable

Conflicting rules

Equal priority & tie-break

Concurrency safety (multi-goroutine evaluation)



- Project Structure 
cmd/server/         → main server entrypoint
engine/             → core discount evaluation logic
handlers/           → HTTP handlers
models/             → DB models
config/             → MySQL connection + migration
unit_test/          → test suite
rules.json          → sample rule definitions

-Summary

This Discount Engine:

Loads rules from JSON or database

Evaluates conditions dynamically

Applies the most advantageous discount

Handles high concurrency safely

Offers a simple HTTP API for clients

Includes complete unit-test coverage

