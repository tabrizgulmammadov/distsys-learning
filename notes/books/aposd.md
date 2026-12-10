## Week 1

### 3 Key Ideas

#### 1. Software Complexity

Software complexity is not determined by how much or how little code a
system contains. The real measure is how difficult it is to understand,
modify, and extend the codebase when introducing new features.

Two major sources of complexity:

-   **Dependency:** Changes in one module affect other modules,
    requiring modifications across multiple parts of the system.
-   **Obscurity:** It is unclear how the code works or why certain
    design decisions were made.

#### 2. Deep Modules and Information Hiding

A good module hides a complex implementation behind a simple interface.

-   **Deep Module:** Provides significant functionality through a simple
    interface.
-   **Shallow Module:** Has a relatively complex interface compared to
    the functionality it provides.
-   **Information Hiding:** Keeps internal design decisions within the
    module so that other modules depend only on a stable interface.

The main goal is to reduce dependencies between modules and prevent
changes from spreading across the system.

#### 3. Tactical vs. Strategic Programming

-   **Tactical Programming:** Focuses on completing the current task as
    quickly as possible.
-   **Strategic Programming:** Focuses not only on the current task but
    also on long-term code quality and making future changes easier.

The author's main message is that we should invest time in improving
software design rather than accumulating technical debt just to finish
tasks faster.

### 1 Idea to Apply at Work

When developing a new feature, I will separate a module's interface from
its implementation.

For example, in a project, services that use the recording storage mechanism
should not depend on a specific storage implementation (filesystem, SMB,
etc.). Instead, they should interact through a simple and stable
interface.

**Practical check:** Whenever I introduce a new module, I will ask
myself:

*If I change this module's internal implementation, how many other
modules will need to be modified?*

If the answer is too many, I should reconsider the dependencies and
information-hiding boundaries.