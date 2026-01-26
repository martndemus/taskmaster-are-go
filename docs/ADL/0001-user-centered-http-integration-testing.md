ADR-0001: User-Centered HTTP Integration Testing
================================================

Status
------

Accepted

Date
----

2026-01-26

Context
-------

We need a testing strategy for HTTP handlers that:

-	Tests the application from a user's perspective (black-box testing)
-	Verifies complete request/response cycles including redirects
-	Asserts on HTML content in a maintainable way
-	Remains readable and expressive as tests grow in complexity
-	Stays close to Go's standard library philosophy

Traditional unit testing with `httptest.NewRecorder` tests handlers in isolation, which is useful but doesn't verify the full HTTP stack including routing, middleware, and redirect behavior.

String-matching assertions on HTML (e.g., `strings.Contains(body, "<form")`) are brittle and hard to maintain as templates evolve.

Decision
--------

We adopt a **user-centered integration testing** pattern with these architectural elements:

### 1. Real HTTP Server Testing

Use `httptest.NewServer` to spin up an actual HTTP server for each test. This tests the complete request/response cycle including:

-	Route matching
-	Middleware execution
-	Redirect handling
-	Header processing

### 2. Fluent Assertion API

Provide a chainable, fluent API for test assertions that reads like a specification:

```go
client.Get("/tasks/new").
	ExpectStatus(http.StatusOK).
	ParseHTML().
	ExpectSelector(`form[action="/tasks"]`)
```

### 3. CSS Selector-Based HTML Assertions

Use CSS selectors (via goquery) for HTML assertions instead of string matching. This approach:

-	Mirrors how users and browsers locate elements
-	Is resilient to whitespace and formatting changes
-	Allows precise element targeting by attributes, classes, and structure
-	Leverages familiar web development patterns

### 4. Separation of Test Concerns

Structure test helpers into distinct responsibilities:

-	**TestClient**: HTTP request execution and server lifecycle
-	**Response**: Status, header, and redirect assertions
-	**HTMLDocument**: CSS selector queries on parsed HTML
-	**Selection**: Element-level assertions (text, attributes, count)

Consequences
------------

**Benefits:**

-	Tests read like user stories, improving documentation value
-	HTML assertions survive template refactoring if semantic structure is preserved
-	Full HTTP stack is tested, catching integration issues early
-	The fluent API guides test authors toward consistent patterns

**Trade-offs:**

-	Adds goquery as a test dependency
-	Integration tests are slower than unit tests (real HTTP overhead)
-	Requires maintaining test helper code alongside production code

**Guidance:**

-	Use integration tests for user-facing workflows (forms, redirects, page content)
-	Continue using `httptest.NewRecorder` for isolated handler unit tests
-	Prefer semantic selectors (`form[action=...]`, `.error-message`) over structural ones (`div > div > form`\)
