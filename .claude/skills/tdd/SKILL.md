---

name: tdd

description: Test-Driven Development guidelines for writing good tests and implementing code. Use when writing tests, implementing features, or following TDD workflow.
-----------------------------------------------------------------------------------------------------------------------------------------------------------------------

Test-Driven Development
=======================

Follow strict Red-Green-Refactor cycle when developing features.

Writing Good Tests
------------------

### User-Centric Testing

Tests should exercise code as a user would. Focus on behavior, not implementation details.

**For HTML/DOM testing:**

-	Select inputs by label text
-	Find headings, links, buttons by accessible role
-	Use user-visible text, not CSS classes or test IDs
-	Query the DOM as a screen reader or user would
-	See [ADR-0001](../../../docs/ADL/0001-user-centered-http-integration-testing.md) for project-specific HTTP testing patterns

**For other code:**

-	Test through public interfaces only
-	Observe inputs and outputs without touching internals
-	Never assert on implementation details

### Dependency Injection and Test Doubles

Light use of stubs or stand-ins is acceptable. Mocks that verify calls are not.

**Acceptable:**

```
// Inject an in-memory repository, then assert state
repo := NewInMemoryUserRepo()
service := NewUserService(repo)
service.CreateUser("alice")
if repo.Count() != 1 {
    t.Error("expected user to be created")
}
```

**Not acceptable:**

```
// Don't verify that methods were called
mock.AssertCalled(t, "Save", user)
mock.AssertNumberOfCalls(t, "Save", 1)
```

The distinction: assert on observable outcomes (a record exists, a value changed, output was produced), not on how the code achieved that outcome.

### Test Structure

Follow Arrange-Act-Assert order. Use whitespace to separate phases visually—do not add literal `// Arrange`, `// Act`, `// Assert` comments:

```
func TestUserCreation(t *testing.T) {
    repo := NewInMemoryUserRepo()
    service := NewUserService(repo)

    err := service.CreateUser("alice")

    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if repo.Count() != 1 {
        t.Error("expected one user in repository")
    }
}
```

### Readability

-	Hide setup noise in helper functions
-	Keep the test body focused on what's being tested
-	Extract common setup to `t.Helper()` functions
-	Name tests descriptively: `TestUserService_CreateUser_ReturnsErrorForDuplicateEmail`

### Single Aspect

Each test should verify one behavior or aspect:

-	One logical assertion per test (multiple `if` checks for the same outcome are fine)
-	If a test name needs "and", split it into multiple tests
-	Easier to diagnose failures when each test checks one thing

Implementation: Red-Green-Refactor
----------------------------------

### One Test at a Time

Write exactly one failing test, make it pass, then write the next test. Never write multiple tests before implementing.

This ensures:

-	Each test drives a specific piece of implementation
-	You always know which test you're making pass
-	The codebase stays in a working state

### Red Phase

1.	Write a single test that fails
2.	Run the test to confirm it fails
3.	The failure must be because the feature is not implemented, not because of a typo or syntax error
4.	The test should fail with a clear assertion failure

**Do not proceed to implementation until you have a properly failing test.**

### Green Phase

1.	Write the minimal code to make the test pass
2.	Only fix the specific error the test is reporting
3.	Run the test after each small change
4.	Stop as soon as the test passes

**Critical rules:**

-	Do not write speculative code
-	Do not add error handling for cases not covered by tests
-	Do not refactor yet
-	Do not add features the test doesn't require

### Refactor Phase

1.	Only refactor when tests are green
2.	Keep tests passing throughout refactoring
3.	Improve code structure without changing behavior
4.	Run tests after each refactoring step

Common Mistakes to Avoid
------------------------

1.	**Writing implementation first** - Always start with a failing test
2.	**Testing implementation details** - Test behavior, not how it's achieved
3.	**Speculative code** - Only write code required by current tests
4.	**Mock verification** - Assert on state, not on method calls
5.	**Skipping the red phase** - Confirm the test fails before implementing
6.	**Over-implementing** - Stop when the test passes, even if the code seems incomplete
7.	**Multiple tests at once** - Write one test, make it pass, then write the next
8.	**Verbose comments** - Don't add `// Arrange`, `// Act`, `// Assert` comments; use whitespace
