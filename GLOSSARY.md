# Glossary

**Fio**: A thread that holds activities in order, like a timeline.
_Avoid_: thread

**Number**: The sequential number that identifies a Fio to people, like a pull request number. Every new Fio gets the next one. Today all Fios share one sequence.

**Profile**: A person who can author or be assigned to a Fio.

**Author**: The Profile who created a Fio. Every Fio has exactly one.

**Assignee**: A Profile responsible for working on a Fio. A Fio may have none or many, and the Author may also be an Assignee.

**Priority**: How urgent a Fio is: `urgent`, `high`, `medium`, `low` or `none`.

**Status**: Each Phase belongs to exactly one Status: `backlog`, `todo`, `in_progress` and `review` belong to `open`; `done` and `canceled` belong to `closed`.

**Phase**: Where a Fio stands in its workflow: `backlog`, `todo`, `in_progress`, `review`, `done` or `canceled`. Phase complements Status rather than replacing it. A new Fio starts in `backlog`. A Fio may move from any Phase to any other.
