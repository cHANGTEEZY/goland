<p align="center">
  <img src="https://img.shields.io/badge/Go-1.25.4-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go 1.25.4" />
  <img src="https://img.shields.io/badge/module-github.com%2FcHANGTEEZY%2Fgoland-181717?style=for-the-badge&logo=github&logoColor=white" alt="Module" />
  <img src="https://img.shields.io/badge/focus-language%20fundamentals-2ea44f?style=for-the-badge" alt="Language fundamentals" />
</p>

<h1 align="center">goland</h1>

<p align="center">
  A hands-on Go workspace for structs, methods, pointers, interfaces, and small command-line programs.
</p>

---

## Contents

- [What this is](#what-this-is)
- [Topics](#topics)
- [Layout](#layout)
- [Requirements](#requirements)
- [Run an example](#run-an-example)
- [Tests](#tests)
- [Suggested order](#suggested-order)

## What this is

Each folder is a short, self-contained exercise. Most files are `package main`, so you run or test them on their own instead of starting one application.

The examples cover three kinds of work:

- **CLI programs** that read input, calculate a result, and write a text file (`go-foundation`).
- **Struct lessons** that build types, nest and embed them, and attach methods.
- **Interface lessons** that pass behavior through an interface, then recover the concrete type.

## Topics

| Area | What you practice |
| --- | --- |
| Functions and I/O | Prompts, formatted output, errors, and writing results to disk |
| Pointers | Passing a value versus a pointer, and mutating through a receiver |
| Structs | Constructors, nested fields, embedding, and method sets |
| Memory layout | How field order and types sit next to each other in a struct |
| Interfaces | A single method set implemented by more than one type |
| Type checks | Type assertions and type switches when the concrete type matters |

## Layout

```text
goland
├── go-foundation          CLI drills: bank balance and a profit calculator
│   └── fileops            Read a float back out of a text file
├── pointer                Pointer parameters
├── struct                 User type with value and pointer receivers
│   ├── 01_structs
│   ├── 02_nested_structs
│   ├── 03_embedded_structs
│   ├── 05_memory_layout
│   ├── 06_membership      Membership type and struct methods
│   ├── 07_send_message
│   └── 08_employee_interface
└── interfaces
    ├── 01_message_interface
    ├── 02_multiple_interface
    ├── 03_type_assertion
    ├── 04_type_switches
    └── 05_formatter        Format messages through a single interface method
```

`go-foundation` keeps several `main` functions in one folder (`balance.go`, `profit-calculator.go`, `test.go`). Run those by file name. The numbered `struct` and `interfaces` folders are separate packages, and most of them ship with `_test.go` files.

## Requirements

- [Go 1.25.4](https://go.dev/dl/) or newer. The version is pinned in `go.mod`.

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
```

Run one package with verbose output:

```bash
go test -v ./interfaces/04_type_switches
```

## Suggested order

1. `go-foundation` — input, errors, files, and a small loop.
2. `pointer` — what changes when a function receives a pointer.
3. `struct`, then `01` through `08` — types, embedding, methods, then an interface on employees.
4. `interfaces/01` through `04` — one interface, several implementations, then assertions and switches.
5. `interfaces/05_formatter` — implement one method on several types and let a shared helper call it.

Work through a folder, run its tests, then move to the next number. Later lessons assume the earlier ones.
