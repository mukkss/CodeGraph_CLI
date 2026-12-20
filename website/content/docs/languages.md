---
title: Languages
description: The 12 supported languages, the file extensions they map to, and what each adapter extracts.
order: 7
---

The default config indexes all 12 languages below. The scanner maps these extensions to
languages. Files with other extensions are not indexed. To index a subset, set `languages` in
[Configuration](/docs/configuration/).

| Language | Extensions | Adapter file (`internal/adapters/`) |
| --- | --- | --- |
| Go | `.go` | `go_adapter.go` |
| Python | `.py` | `python_adapter.go` |
| JavaScript | `.js`, `.jsx`, `.mjs` | `typescript_adapter.go` (shared with TypeScript) |
| TypeScript | `.ts`, `.tsx` | `typescript_adapter.go` |
| Java | `.java` | `java_adapter.go` |
| Rust | `.rs` | `rust_adapter.go` |
| C | `.c`, `.h` | `c_adapter.go` |
| C++ | `.cpp`, `.cc`, `.cxx`, `.hpp` | `cpp_adapter.go` |
| C# | `.cs` | `csharp_adapter.go` |
| Ruby | `.rb` | `ruby_adapter.go` |
| Kotlin | `.kt` | `kotlin_adapter.go` |
| PHP | `.php` | `php_adapter.go` |

## PHP

PHP extracts functions, classes, interfaces, traits and enums (reported as classes), and
methods with their enclosing class, trait or enum as `ParentName`. Qualified calls
(`\App\helper()`, `Foo\bar()`) are recorded under their final name, `helper` and `bar`.

Calls are recorded for plain function calls, `$obj->method()`, `$obj?->method()` and
`Class::method()`. Dynamic calls (`$fn()`, `call_user_func`, `$obj->$name()`) are not followed.
`use` imports are not indexed.
