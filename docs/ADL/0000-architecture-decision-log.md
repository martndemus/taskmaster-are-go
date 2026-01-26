ADR-0000: Use an Architecture Decision Log
==========================================

Status
------

Accepted

Date
----

2026-01-26

Context
-------

As this project evolves, architectural decisions will be made that have long-term implications. Without a formal record of these decisions and their rationale, future contributors (including our future selves) may:

-	Not understand why certain choices were made
-	Repeat discussions that have already been resolved
-	Inadvertently reverse decisions without understanding the trade-offs
-	Lack context when evaluating whether a decision should be revisited

Decision
--------

We will maintain an Architecture Decision Log (ADL) in the `docs/ADL` directory using Architecture Decision Records (ADRs).

Each ADR will be a markdown file following the naming convention `NNNN-title-with-dashes.md`, where `NNNN` is a zero-padded sequence number.

### Immutability Policy

ADRs are **immutable by default**. Once accepted, an ADR's content should not be modified except for:

1.	**Minor corrections**: Fixing typos, broken links, or formatting issues that do not change the meaning
2.	**Dated addendums**: Additions appended to the end of the document with a clear date, used to:
	-	Reference newer ADRs that have impact on this decision
	-	Note that this ADR has been superseded by a later ADR
	-	Provide clarifications based on implementation experience

Addendums must be clearly separated and dated, preserving the original decision record intact.

### ADR Template

Each ADR should include:

-	**Title**: A short noun phrase describing the decision
-	**Status**: Proposed, Accepted, Deprecated, or Superseded
-	**Date**: When the decision was made
-	**Context**: The circumstances and forces at play
-	**Decision**: What we decided to do
-	**Consequences**: The resulting context after applying the decision

Consequences
------------

-	We have a documented history of architectural decisions
-	New team members can understand the reasoning behind past choices
-	We can reference previous decisions when making new ones
-	The immutability policy ensures the historical record remains accurate
-	Addendums provide a mechanism to evolve understanding without rewriting history
