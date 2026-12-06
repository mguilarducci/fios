# Domain types are immutable values

Domain types are treated as immutable values. A domain operation is a method with a value receiver that returns a new value, and it never mutates its receiver: `Fio.MoveTo` returns a copy of the Fio in another Phase, and the original is unchanged, even when the move fails. We chose this so that a domain value can be shared and passed around safely, so that a failed operation has no side effects, and so that every operation reads the same way: take a value, get a new value or an error.

## Conventions

- **Operations return a new value**: a domain operation has a value receiver, builds a copy, and returns it. On error it returns the zero value alongside the error, so a half-built value is never used by mistake.
- **Value receivers, kept uniform**: value receivers are a convention. `recvcheck`, enabled in `.golangci.yml`, only keeps every method of a type on the same kind of receiver, so new methods follow the value receiver of `Validate`.
- **hugeParam is suppressed per method**: gocritic flags a large value receiver as `hugeParam`. Each domain operation suppresses it with a `//nolint:gocritic` that cites this ADR, so the check stays on for code outside domain types, where passing by pointer may matter.
- **Fields stay exported**: immutability is a convention, not enforced by the compiler. Writing to a field directly is discouraged but not prevented. This leaves [ADR 0001](0001-packages-own-their-layers.md)'s open question (whether outside code reads fields directly or goes through methods) open; this ADR does not settle it.

## Considered Options

- **Unexported fields with getters**: deferred. It enforces immutability through the compiler, but it needs a separate path to rehydrate a value from storage, since outside code can no longer build one with a struct literal, and it rewrites every existing test that builds a value that way. It can be revisited when ADR 0001's open question is decided.
- **Mutation through pointer receivers** (`func (f *Fio) MoveTo(p Phase) error`): rejected. A failed operation could leave the value half-changed, and a shared value could change under another holder.
