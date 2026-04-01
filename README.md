# Mathex

A command-line tool that converts mathematical expressions into clean SVG renders. Write math in a simple functional syntax, get back a properly typeset SVG — no LaTeX installation required.

![mathex output](./preview.png)

---

## Installation

Requires Go 1.21 or later.

```bash
git clone https://github.com/sklyerx/mathex
cd mathex
go build -o mathex ./cmd/main.go
```

---

## Usage

**Inline expression:**
```bash
mathex -expr "Frac(1, Power(x, 2))"
```

**From a file:**
```bash
mathex -source ./my-expressions.mathex
```

Output is always written to `output.svg` in the current working directory. Each line in a `.mathex` file is a separate expression rendered top-to-bottom.

---

## Documentation

### Syntax overview

All expressions are function calls. Numbers and single-letter identifiers are written as-is; everything else uses `FunctionName(arg1, arg2, ...)` notation. Expressions can be arbitrarily nested.

---

### Basic elements

| Expression | Syntax | Example |
|---|---|---|
| Number | literal | `42`, `3.14` |
| Variable | identifier | `x`, `n`, `theta` |
| Negation | `-expr` | `-x` |
| Absolute value | `Abs(expr)` | `Abs(x)` |

---

### Arithmetic & algebra

| Expression | Syntax | Example |
|---|---|---|
| Fraction | `Frac(num, denom)` | `Frac(1, x)` |
| Power / exponent | `Power(base, exp)` | `Power(x, 2)` |
| Square root | `Sqrt(expr)` | `Sqrt(x)` |
| nth root | `Sqrt(expr, n)` | `Sqrt(x, 3)` → ∛x |

---

### Calculus

| Expression | Syntax | Example |
|---|---|---|
| Integral | `Integral(body, lower, upper)` | `Integral(Power(x, 2), 0, 1)` |
| Summation | `Sum(body, var, start, end)` | `Sum(Power(x, 2), i, 0, n)` |
| Product | `Prod(body, var, start, end)` | `Prod(i, i, 1, n)` |
| Limit | `Lim(body, var, approaches)` | `Lim(Frac(1, x), x, 0)` |
| Derivative (Leibniz) | `Leibniz(body)` or `Leibniz(body, var)` | `Leibniz(Power(x, 2), x)` → d(x²)/dx |

> `Leibniz` defaults to `x` as the variable when the second argument is omitted.

---

### Linear algebra

| Expression | Syntax | Example |
|---|---|---|
| Matrix | `Matrix([r1...], [r2...], ...)` | `Matrix([1, 2], [3, 4])` |
| Column vector | `Vector(e1, e2, ...)` | `Vector(1, 2, 3)` |

---

### Text & symbols

| Expression | Syntax | Description |
|---|---|---|
| Plain text | `Text("string")` | Renders a string as-is |
| Math symbols | `TeXLabel(sym, sym, ...)` | Expands shorthand names into Unicode symbols |

**TeXLabel shorthands:**

| Shorthand | Symbol | Shorthand | Symbol |
|---|---|---|---|
| `forall` | ∀ | `exists` | ∃ |
| `st` | ∋ | `in` | ∈ |
| `notin` | ∉ | `implies` | ⟹ |
| `iff` | ⟺ | `inf` | ∞ |
| `eps` | ε | `delta` | δ |
| `lambda` | λ | `theta` | θ |
| `alpha` | α | `beta` | β |
| `gamma` | γ | `pi` | π |
| `sigma` | σ | `omega` | ω |
| `subset` | ⊂ | `union` | ∪ |
| `intersect` | ∩ | | |

---

### Example `.mathex` file

```
Frac(1, Power(x, 2))
Sqrt(Power(x, 2))
Sqrt(x, 3)
Power(x, 2)
Abs(x)
Integral(Power(x, 2), 0, 1)
Sum(Power(x, 2), i, 0, n)
Prod(i, i, 1, n)
Lim(Frac(1, x), x, 0)
Leibniz(Power(x, 2), x)
Matrix([1, 2, 3], [4, 5, 6], [7, 8, 9])
Vector(1, 2, 3)
Text("let eps = min(delta1, delta2)")
TeXLabel(forall, eps, st, exists, delta, implies, inf)
```

---

## Project structure

```
mathex/
├── cmd/
│   └── main.go          # CLI entry point
├── internal/
│   ├── lexer/
│   │   └── lexer.go     # Tokenizer
│   ├── parser/
│   │   └── parser.go    # Builds the AST
│   ├── ast/
│   │   └── nodes.go     # Node types, measurement, and SVG rendering
│   └── renderer/
│       └── svg.go       # Wraps nodes into a final SVG document
└── go.mod
```

---

## License

MIT
