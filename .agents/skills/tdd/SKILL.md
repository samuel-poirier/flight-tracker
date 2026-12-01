---
name: tdd
description: Red-green-refactor for a behavior change. Use when implementing a feature, fixing a bug, or when tests should be written before the code.
---

# Test-driven development

Test the seam named in the issue. Assert what a caller can observe. An expected value comes from the issue or a known example, not from re-coding the function inside the assertion.

Work one vertical slice at a time.

1. **Red.** Write one test for the next behavior. Run it. Confirm it fails because the behavior is missing.
2. **Green.** Write the minimum code that makes that test pass. Run it. Confirm it passes.
3. **Refactor.** With the tests green, improve names and structure without changing behavior. Run the tests again.

Then take the next slice. A pile of tests written before any implementation locks in a guess. Let each failure teach the next test.

Done when every new behavior has a test that failed first, and the suite is green.
