# Batching Small Same-Shape Work

Part of agent-driven-development.

**Batch small same-shape work.** When the plan lists several tasks that are
each a small, independent edit of the same kind — the same one-line fix,
constant change, or field addition repeated across files — do not dispatch
one agent per task. Compose ONE dispatch brief listing every file and
its change, send the whole batch to a single agent, and review its diff
as one unit. Reserve one-dispatch-per-task for work that needs its own
judgment, its own tests, or its own review surface.
