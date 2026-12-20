<p align="center">
  <img src="https://img.shields.io/badge/Go-1.27.0-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go 1.27.0" />
  <img src="https://img.shields.io/badge/module-github.com%2FcHANGTEEZY%2Fgoland-181717?style=for-the-badge&logo=github&logoColor=white" alt="Module" />
  <img src="https://img.shields.io/badge/focus-language%20fundamentals-2ea44f?style=for-the-badge" alt="Language fundamentals" />
</p>

<h1 align="center">goland</h1>

<p align="center">
  A hands-on Go workspace for structs, methods, pointers, interfaces, generics, enums, arrays, slices, errors, and small command-line programs.
</p>

---

## Contents

- [What this is](#what-this-is)
- [Topics](#topics)
- [Requirements](#requirements)
- [Run an example](#run-an-example)
- [Tests](#tests)
- [Suggested order](#suggested-order)
- [Daily challenges](#daily-challenges)
- [Arrays and slices](#arrays-and-slices)
- [Maps](#maps)
- [Pointers](#pointers)
- [Generics](#generics)
- [Enums](#enums)
- [Packages](#packages)

## What this is

Each folder is a short, self-contained exercise. Most files are `package main`, so you run or test them on their own instead of starting one application. `go-foundation` keeps several `main` functions in one folder, so run those by file name; the numbered `struct`, `interfaces`, `errors`, `loop`, `slices`, `generics`, and `enums` folders are separate packages, and most of them ship with `_test.go` files.

The examples cover several kinds of work:

- **CLI programs** that read input, calculate a result, and write a text file (`go-foundation`).
- **Struct lessons** that build types, nest and embed them, and attach methods.
- **Interface lessons** that pass behavior through an interface, then recover the concrete type.
- **Loop lessons** that walk a `for` loop through costs, conditions, `continue`, and `break`.
- **Error lessons** that return an error from a helper, check it before using the result, format a clear message, define a custom type that satisfies `error`, create simple errors with the `errors` package, and validate input with them.
- **Daily challenges** that combine a looping pattern with a small rule set, such as accumulating inventory changes until a shutdown marker.
- **Array and slice lessons** that build fixed-size arrays and work with slices.
- **Generics lessons** that write type parameters, constrain them, build generic structs, and define generic methods.
- **Enum lessons** that replace loose string values with a named type and constants, then validate against them.
- **Package lessons** that group helpers behind a package and provide a `main` entry point.

## Topics

| Area | What you practice |
| --- | --- |
| Functions and I/O | Prompts, formatted output, errors, and writing results to disk |
| Pointers | Passing a value versus a pointer, and mutating through a receiver |
| Structs | Constructors, nested fields, embedding, and method sets |
| Memory layout | How field order and types sit next to each other in a struct |
| Interfaces | A single method set implemented by more than one type |
| Type checks | Type assertions and type switches when the concrete type matters |
| Loops | Accumulating totals, condition-only loops, `continue` and `break`, and loop-driven counting |
| Errors | Returning an error alongside a value, handling it before continuing, implementing the `error` interface, creating errors with `errors.New`, and validating input |
| Daily challenges | Applying loop control (`continue` and `break`) to a small, realistic data problem |
| Arrays and slices | Fixed-size arrays, cumulative costs, and slice operations |
| Maps | Building a map from parallel slices and returning an error when the inputs do not line up |
| Generics | Type parameters, interface constraints, parametric constraints, generic structs, and generic methods |
| Enums | Named types, constants, and `iota` that replace loose string values |
| Packages | Grouping code into a package with a `main` entry point and running it |

## Requirements

- [Go 1.27.0](https://go.dev/dl/) or newer. The version is pinned in `go.mod`.

Check your toolchain:

```bash
go version
```

## Run an example

From the repository root:

```bash
# User struct: constructor, value receiver, pointer receiver
go run ./struct

# Bank menu. Reads and writes balance.txt in the current directory.
cd go-foundation && go run balance.go communication.go

# Revenue, expenses, and tax rate. Writes profit.txt, ebt.txt, and ratio.txt.
cd go-foundation && go run profit-calculator.go
```

`balance.go` expects `balance.txt` to already contain a number such as `1000.00`. The profit calculator creates its output files on a successful run.

Numbered lessons are easiest to explore through their tests (next section). A few of them are exercise files meant to be completed against the tests rather than started as apps.

## Tests

```bash
go test ./struct/...
go test ./interfaces/...
go test ./errors/...
go test ./loop/...
go test ./daily_challenges/...
go test ./slices/...
go test ./maps/...
go test ./pointers/...
go test ./generics/...
go test ./enums/...
```

Run one package with verbose output:

```bash
go test -v ./interfaces/04_type_switches
```

## Suggested order

1. `go-foundation` — input, errors, files, and a small loop.
2. `pointers/01_pointer` — what changes when a function receives a pointer.
3. `struct`, then `01` through `08` — types, embedding, methods, then an interface on employees.
4. `interfaces/01` through `04` — one interface, several implementations, then assertions and switches.
5. `interfaces/05_formatter` and `interfaces/06_interface` — implement one method on several types and let a shared helper call it.
6. `errors/01_error_interface` — return an error with the value and bail out early when it is not `nil`.
7. `errors/02_string_formatting` — build an error description with `fmt.Sprintf` and a format verb per value.
8. `errors/03_custom_error` — give a struct an `Error()` method so it can be returned as an `error`.
9. `errors/04_error_package` — create a simple error with `errors.New` and return it when the inputs are invalid.
10. `errors/05_error_input` — validate input against a set of rules and return a specific error for each violation.
11. `loop/01_for_loop` — add a per-iteration cost to a running total inside a `for` loop.
12. `loop/02_omitting_loop` — omit the init and post statements and stop when a cost crosses a threshold.
13. `loop/03_while_loop` — use a condition-only `for` loop as a `while` loop.
14. `loop/04_fizzbuzz` — replace multiples of three and five with `fizz`, `buzz`, and `fizzbuzz`.
15. `loop/05_prime_numbers` — print primes with `continue` and `break` in nested loops.
16. `loop/06_count_connections` — sum loop iterations to count connections in a network.
17. `daily_challenges/01_inventory_shutdown` — total inventory changes while skipping zero entries and stopping at a shutdown marker.
18. `slices/01_arrays` — build fixed-size arrays of messages and cumulative costs.
19. `slices/02_slices` — return a plan-appropriate slice of messages and reject unsupported plans.
20. `maps/01_maps` — build a map of users from parallel name and phone-number slices, rejecting mismatched lengths.
21. `generics/01_generics` — write a generic function with a type parameter.
22. `generics/02_constraints` — constrain type parameters with interfaces.
23. `generics/03_parametric_constraints` — pass a constrained type parameter to another interface.
24. `generics/04_generic_struct` — build a generic struct and a function that returns a slice of it.
25. `generics/05_generic_methods` — select typed events from an inbox with a generic method.
26. `enums/01_enum` — model email statuses with a named type and constants, then validate updates against them.
27. `enums/02_iota` — assign enum values with `iota` and map them back to readable names.

Work through a folder, run its tests, then move to the next number. Later lessons assume the earlier ones.

## Daily challenges

`daily_challenges/01_inventory_shutdown` is a small practice problem about choosing the right loop control for each rule:

- Skip an inventory change when its amount is `0` with `continue`.
- Stop processing as soon as a change is marked `Shutdown`.
- Otherwise, add the amount to the running total.

Run its tests with:

```bash
go test -v ./daily_challenges/01_inventory_shutdown
```

## Arrays and slices

- `slices/01_arrays` practices fixed-size arrays: build an array of reminder messages and an array of cumulative message costs.
- `slices/02_slices` uses slicing to return the right number of messages for a plan and an `errors.New` error for an unsupported plan.
- `slices/03_make` uses `make` to build a slice of message costs.
- `slices/03_variadic` practices variadic functions with a `sum` helper that adds a variable number of integers.
- `slices/04_append` appends the costs that match a given day to a growing slice.
- `slices/05_range` uses `range` to find the index of the first bad word in a message.
- `slices/06_slice_of_slices` builds a matrix as a slice of slices, filling each cell with `i * j`.
- `slices/07_message_filter` filters a mixed message slice by type using an interface.
- `slices/08_password_strength` validates a password's length, uppercase letter, digit, and disallowed special characters.
- `slices/09_message_tagger` applies a tagger function to each message, tagging urgent and promo content.

Run them with:

```bash
go test -v ./slices/...
```

## Maps

- `maps/01_maps` pairs each name with its phone number in a map and returns an `errors.New` error when the two inputs have different lengths.
- `maps/02_mutations` deletes a user from a map only when they are scheduled for deletion, returning an `errors.New` error when the name is missing.
- `maps/03_count_instances` counts messages per user, incrementing only the users that already exist in the map.
- `maps/04_nested_maps` groups names by their first rune in a nested map and counts how often each name appears.
- `maps/05_distinct_words` counts the unique words across a slice of messages, ignoring case.

Run it with:

```bash
go test -v ./maps/...
```

## Pointers

- `pointers/01_pointer` renders a message by passing a `Message` value into a helper.
- `pointers/02_pointer_references` mutates a message through a pointer, replacing profanity with asterisks.
- `pointers/03_pass_by_reference` updates shared analytics through a pointer while the message stays a value.
- `pointers/04_nil_pointer` sanitizes a message through a pointer and returns early when the pointer is nil.
- `pointers/05_pointer_receiver` mutates an email through a pointer receiver method.
- `pointers/06_update_balance` applies deposits and withdrawals to a customer through a pointer, returning errors for bad input.

Run it with:

```bash
go test -v ./pointers/...
```

## Generics

- `generics/01_generics` introduces a generic function with a type parameter.
- `generics/02_constraints` uses interface constraints to limit which types a type parameter accepts.
- `generics/03_parametric_constraints` defines a biller interface parameterized by a constrained customer type.
- `generics/04_generic_struct` builds a generic `envelope` struct and a `createEnvelopes` helper that returns a slice of envelopes.
- `generics/05_generic_methods` defines a generic `Select` method on an `inbox` that returns stored events matching the requested type.

Run them with:

```bash
go test -v ./generics/...
```

## Enums

- `enums/01_enum` handles an email bounce by updating the recipient's status and tracking the event, returning wrapped errors when either step fails.
- `enums/02_iota` builds an `emailStatus` enum with `iota` and returns a readable name for each status.

Run it with:

```bash
go test -v ./enums/...
```

## Packages

The `go_packages_course` folder groups the package lessons, including nested modules that import each other and an external dependency.

- `go_packages_course/packages/01_package` defines a small helper package and a `main` entry point that starts and stops a textio server.
- `go_packages_course/hellogo` imports the local `mystrings` module with a `replace` directive and prints a reversed message.
- `go_packages_course/datetest` imports the external `go-tinytime` package and prints a formatted time.

Run them with:

```bash
go run ./go_packages_course/packages/01_package
cd go_packages_course/hellogo && go run .
cd go_packages_course/datetest && go run .
```

