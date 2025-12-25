# Transaction Script

This repository intentionally keeps the **whole business logic inside the `basket_service` application core**. It matches the **Transaction Script** pattern, where each method is a procedural use case (create, fetch, change, checkout) that loads DTOs from the infrastructure, manipulates them, and persists the result.

## Architecture overview

1. **Input adapters**: there is one HTTP entry point that triggers application service methods.
2. **Application core**: `/application/usecases/basket/service.go` contains the complete domain logic. The `Basket` and `Item` entities are simple data holders without behaviors; all rules live in procedural steps inside the service methods.
3. **Output adapters**: stubbed implementations of PostgreSQL repositories, a discount gRPC client, and a Kafka producer. These adapters satisfy interfaces, but the business logic does not exist on these objects—it is stitched together inside the service.

## The problem

- **Centralized procedural logic**: Each public method in `basket_service` loads the basket, applies checks, mutates its fields, calls downstream adapters, and saves everything back. There are no domain objects carrying their own invariants, so the service must reason about every rule and transition.
- **Spaghetti growth as scenarios grow**: The `ChangeItems` method already blends repository calls, validation, and item management, while `Checkout` includes discount fetching, rule checks, total calculation, and event emission. Adding new rules or operations will make these procedures longer and harder to read.
- **Hard-to-test formulas**: A simple total-with-discount computation requires setting up mocked repositories, discount client, and producer, even though the logic is purely arithmetic. All dependencies must be mocked to exercise the code, leading to verbose and brittle tests.
- **Duplication and mixing responsibilities**: Since DTOs have no behaviors, the same logic (e.g., recalculating totals) must be repeated anytime basket contents change. Every method that deals with baskets needs to manually enforce invariants, increasing the risk of bugs.

This setup showcases both the simplicity and the limitations of Transaction Script. It works for very straightforward flows, but as soon as the domain gets more complex, all logic converges in procedural services, making maintenance, testing, and reasoning increasingly painful.
