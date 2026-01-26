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

### 2. Standalone Helper Functions

Provide simple helper functions that follow Go conventions (`t *testing.T` as first argument) rather than a fluent/chainable API:

```go
resp := httpGet(t, server, "/tasks/new")
expectStatus(t, resp, http.StatusOK)

doc := parseHTML(t, resp)
expectSelector(t, doc, "h1", withText("Create New Task"))
expectSelector(t, doc, `form[action="/tasks"]`, withAttr("method", "POST"))
```

This approach:

-	Keeps control flow explicit and visible
-	Uses familiar Go patterns (no custom API to learn)
-	Allows mixing with any Go code naturally
-	Makes test failures easy to trace

### 3. CSS Selector-Based HTML Assertions

Use CSS selectors (via goquery) for HTML assertions instead of string matching. This approach:

-	Mirrors how users and browsers locate elements
-	Is resilient to whitespace and formatting changes
-	Allows precise element targeting by attributes, classes, and structure
-	Leverages familiar web development patterns

### 4. Functional Options for Selector Assertions

Use functional options to compose selector assertions:

```go
expectSelector(t, doc, "form", withAttr("action", "/tasks"), withAttr("method", "POST"))
expectSelector(t, doc, "input#title", withAttr("name", "title"), hasAttr("required"))
```

This keeps assertions readable while allowing multiple checks on a single element.

### Complete Example

```go
func TestCanVisitNewTaskPage(t *testing.T) {
	server := httptest.NewServer(NewRouter())
	defer server.Close()

	resp := httpGet(t, server, "/tasks/new")
	expectStatus(t, resp, http.StatusOK)
	expectHeader(t, resp, "Content-Type", "text/html")

	doc := parseHTML(t, resp)
	expectSelector(t, doc, "h1", withText("Create New Task"))
	expectSelector(t, doc, `form[action="/tasks"]`, withAttr("method", "POST"))
	expectSelector(t, doc, `input[name="title"]`, hasAttr("required"))
	expectSelector(t, doc, `textarea[name="description"]`)
	expectSelector(t, doc, `button[type="submit"]`, withText("Create Task"))
}
```

Consequences
------------

**Benefits:**

-	Tests read clearly with explicit control flow
-	HTML assertions survive template refactoring if semantic structure is preserved
-	Full HTTP stack is tested, catching integration issues early
-	Helper functions are simple to understand and extend
-	No learning curve beyond standard Go testing

**Trade-offs:**

-	Adds goquery as a test dependency
-	Integration tests are slower than unit tests (real HTTP overhead)
-	Slightly more verbose than fluent APIs

**Guidance:**

-	Use integration tests for user-facing workflows (forms, redirects, page content)
-	Continue using `httptest.NewRecorder` for isolated handler unit tests
-	Prefer semantic selectors (`form[action=...]`, `.error-message`) over structural ones (`div > div > form`\)

Addendum (2026-01-26)
---------------------

After implementing the integration testing pattern, we discovered that the same expressive test style can be achieved at the unit test level using `httptest.NewRecorder` instead of `httptest.NewServer`. This approach:

-	**Eliminates TCP/IP overhead**: Direct handler invocation is faster than real HTTP
-	**Maintains the same abstraction**: Test helpers use identical signatures, just operating on `*httptest.ResponseRecorder` instead of `*http.Response`
-	**Preserves CSS selector assertions**: goquery-based HTML assertions work identically

The unit test helpers in `internal/testutil/` mirror the integration test helpers:

| Integration (`*http.Response`\) | Unit (`*httptest.ResponseRecorder`\) |
|---------------------------------|--------------------------------------|
| `HTTPGet(t, server, path)`      | `HTTPGet(t, handler, path)`          |
| `ExpectStatus(t, resp, ...)`    | `ExpectStatus(t, rr, ...)`           |
| `ExpectHeader(t, resp, ...)`    | `ExpectHeader(t, rr, ...)`           |
| `ParseHTML(t, resp)`            | `ParseHTML(t, rr)`                   |
| `ExpectSelector(t, doc, ...)`   | `ExpectSelector(t, doc, ...)`        |

**Revised guidance:** Prefer unit tests with `httptest.NewRecorder` for handler testing. Reserve full integration tests (`httptest.NewServer`) only when testing behaviors that require the complete HTTP stack (e.g., redirect chains across multiple handlers, cookie handling across requests).
