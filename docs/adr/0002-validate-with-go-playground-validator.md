# Validate with go-playground/validator

Domain types are validated with `github.com/go-playground/validator/v10`. We chose one library so that every package declares and enforces its rules the same way, and so that a type's rules sit next to the fields they protect. Other layers that need validation, such as transport, should prefer the same library unless something better is found.

## Conventions

- **Rules are `validate` tags** on the fields they protect.
- **Generic rules use built-in tags**, such as `required` or `gte=1`.
- **Domain rules use tags registered by the package**, and each one delegates to a method on the domain type, so the rule itself lives in the domain.
- **No value lists in tags**: no `oneof`. A tag asks the type whether a value is one it defines, so values are listed only in the domain type, in its constants and its `IsValid`, never in a tag.
- **One rule per tag**, so a failure names exactly the rule that was broken.
- **A rule that relates two fields** takes the other field's name as its parameter, so the relationship is visible on the field.
- **Each package owns a private instance**, created once with `validator.WithRequiredStructEnabled()`, with its custom tags registered at that point. A failed registration panics at initialization. Tag names are lowercase snake case with no package prefix, since the instance is private.
- **Each domain type exposes `Validate() error`**. It reports every broken rule at once, joined with `errors.Join`, each as an exported sentinel error of the package that callers match with `errors.Is`. A broken rule with no sentinel is reported as the package's `ErrInvalid`, wrapping the original error. Every validation sentinel, `ErrInvalid` included, unwraps to the package's `ErrValidation`, so `errors.Is(err, ErrValidation)` recognizes any validation failure, alone or joined, without listing sentinels. No type of the library appears in the package's exported API.
- **Validation code lives in `validation.go`** (the instance, tag registrations, tag functions and `Validate`), and sentinels live in `errors.go`.
