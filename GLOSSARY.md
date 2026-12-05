# Glossary

**Fio**: A thread that holds activities in order, like a timeline.
_Avoid_: thread

**Profile**: A person who can author or be assigned to a Fio.

**Author**: The Profile who created a Fio. Every Fio has exactly one.

**Assignee**: A Profile responsible for working on a Fio. A Fio may have none or many, and the Author may also be an Assignee.

**Priority**: How urgent a Fio is: `urgent`, `high`, `medium`, `low` or `none`.

**Status**: Whether a Fio is still active: `open` or `closed`. A Fio is `closed` exactly when its Phase is `done` or `cancelled`.

**Phase**: Where a Fio stands in its workflow: `backlog`, `todo`, `in_progress`, `review`, `done` or `cancelled`. Phase complements Status rather than replacing it.
