---
paths: ["**/*.py", "**/*.pyi"]
---

# Python style

This file belongs to the template: do not edit it. A rule listed under
Departures in `AGENTS.md` does not apply here.

## Authorities

Where they disagree, the higher one wins. The project's configuration comes before all of them.

1. The language reference and the standard library documentation, for the version in `pyproject.toml`; the Tutorial,
   FAQ and glossary where they state an idiom.
2. PEP 8, and PEP 257 for docstrings.
3. The typing documentation's best practices.
4. The Google Python Style Guide.

Layout is `ruff format`'s. For tests, the pytest documentation; for packaging, the Python Packaging User Guide. Where
no source decides, match the standard library, then the surrounding file. Not authorities: PEP 20, PEPs that are already
implemented, blog posts.

Write Python as a maintainer of its standard library would, never a pattern carried over from another language. The
rules below are the ones that ruff and pyright cannot see.

## Language

- **PY-1** Use the newest form that the Python version in `pyproject.toml` allows, and nothing for older ones: no
  `typing_extensions`, no fallback import, no version check. That version may be newer than you remember, so read its
  What's New before you write a helper or rule a feature out. If pyright rejects a form that is valid, use the older
  form; do not silence it. (standard library documentation)

## Errors

- **PY-2** Try the operation and catch its exception; do not ask first. `if path.exists():` before a read is a race and
  says everything twice. The `try` body holds only the call that can fail, and what follows goes in `else`. (glossary,
  EAFP; PEP 8)
- **PY-3** Report failure by raising, never with an error value or a `(result, error)` pair. A handler re-raises, or
  does something that the caller can tell from success: logging and then returning `None`, `0` or an empty list turns a
  failure into wrong data. (Google 2.4)

## Types

- **PY-4** Data from outside (JSON, environment, HTTP) is `object` until it is checked, once, where it enters, and
  leaves that function as a dataclass, the idiomatic record. `cast` only right after the check that proves it: pyright
  believes a wrong `cast`. (Tutorial 9.7; typing best practices)
- **PY-5** Parameters take the abstract type (`Iterable`, `Sequence`, `Mapping`); returns give the concrete one
  (`list`, `dict`). Callers can then pass anything that works and use all they get. (typing best practices)
- **PY-6** Branch over an enum or a union with `match` and no `case _`. pyright reports a missing case there, and says
  nothing about an `if` chain.

## Structure

- **PY-7** A comprehension has one `for` and at most one `if`; anything more is a loop. To flatten, use
  `itertools.chain.from_iterable`. (Google 2.7)
- **PY-8** Start with functions in a module. Write a class only when it holds state; no `@staticmethod`, no getter that
  only returns an attribute. Nest a function only when it uses a local variable of the outer one. (Google 2.6, 2.17,
  3.15)

## Comments, docstrings and messages

- **PY-9** A docstring says what the signature cannot: units, side effects, what is raised and when. Use `Args:`,
  `Returns:` and `Raises:`, never `:param:`, and leave them out when they would only repeat the names. Never repeat a
  type: the annotation is checked, the copy goes stale. (PEP 257; Google 3.8.3)
- **PY-10** A `#` comment on its own line is a sentence with a period; after code, a fragment without one. Both start
  with a capital, unless an identifier comes first. (PEP 8; Google 3.8.5)
- **PY-11** No guide decides the form of messages. Match the standard library, then the surrounding file: messages end
  without a period, and those of exceptions and `assert` mostly start in lower case.
- **PY-12** Write `# TODO(https://…): Do this when that ships.` only with a link that exists; never invent one to pass
  the check. Without a link, finish the work or say in your answer what is left. (Google 3.12)
- **PY-13** Fix the code before you silence a check. If you must, name the rule and give the reason on the same line:
  `# noqa: S101 - the caller has checked it`. (Google 2.1)
