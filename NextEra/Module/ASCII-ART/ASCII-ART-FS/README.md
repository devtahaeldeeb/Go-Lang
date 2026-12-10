<div align="center">

# 🎨 ASCII Art FS

### A selectable-banner ASCII-art rendering engine written in Go

![Go](https://img.shields.io/badge/Language-Go-00ADD8?logo=go&logoColor=white)
![CLI](https://img.shields.io/badge/Interface-CLI-4B5563)
![Rendering](https://img.shields.io/badge/Core-ASCII%20Renderer-7C3AED)
![Tests](https://img.shields.io/badge/Unit%20Tests-Prepared-22C55E)
![Banners](https://img.shields.io/badge/Banners-standard%20%7C%20shadow%20%7C%20thinkertoy-F59E0B)

**ASCII Art FS** is a command-line program that converts printable text into large terminal graphics using a banner selected by the user: `standard`, `shadow`, or `thinkertoy`.

The project focuses on file processing, banner selection, character addressing, row-based rendering, CLI input, newline handling, deterministic output, and unit testing.

</div>

---

## 📚 Table of Contents

- [Project Overview](#-project-overview)
- [Core Requirements](#-core-requirements)
- [How to Run](#-how-to-run)
- [High-Level Architecture](#-high-level-architecture)
- [Data Flow](#-data-flow)
- [Banner File Model](#-banner-file-model)
- [Rendering Algorithm](#-rendering-algorithm)
- [Function Reference](#-function-reference)
- [Data Structures & Types](#-data-structures--types)
- [ASCII Addressing Logic](#-ascii-addressing-logic)
- [Newline Handling](#-newline-handling)
- [Complexity Analysis](#-complexity-analysis)
- [Unit Testing](#-unit-testing)
- [Testing & Acceptance](#-testing--acceptance)
- [Project Structure](#-project-structure)
- [Engineering Decisions](#-engineering-decisions)
- [Edge Cases](#-edge-cases)
- [Learning Outcomes](#-learning-outcomes)
- [Future Extensions](#-future-extensions)
- [Reference](#-reference)

---

# 🎯 Project Overview

The program receives text and a banner name from the command line, selects the matching banner file, and renders each printable character using the corresponding glyph from that selected file.

Example:

```bash
go run . "Hello" standard
```

Conceptually:

```text
"Hello"
   ↓
Select banner
   ↓
Load selected banner file
   ↓
Locate each character glyph
   ↓
Combine matching glyph rows horizontally
   ↓
Return final ASCII-art text
   ↓
Print to terminal
```

Each supported printable ASCII character is represented by a glyph with:

```text
8 drawing rows
```

Each supported banner file stores characters in printable ASCII order, beginning at ASCII value `32` (`space`).

---

# ✅ Core Requirements

The current implementation supports:

- Printable ASCII characters
- Command-line text input
- Command-line banner selection
- Selectable ASCII-art banner rendering (`standard`, `shadow`, `thinkertoy`)
- Eight-row character glyphs
- Spaces inside input text
- Escaped newline input such as `\n`
- Multiple lines such as `Hello\nWorld`
- Consecutive newlines such as `Hello\n\nWorld`
- Empty-string handling
- Windows and Unix banner line endings
- Banner-name validation
- Unit testing for core rendering behavior and real banner files

Examples:

```bash
go run . "Hello" standard
go run . "Hello World" shadow
go run . "123" thinkertoy
go run . "Hello\nWorld" shadow
```

---

# ▶️ How to Run

## Prerequisites

- Go installed
- Go 1.22+ recommended because the current source can use integer ranging such as:

```go
for row := range 8 {
```

Check Go:

```bash
go version
```

The project directory should contain:

```text
ASCII-ART-FS/
├── go.mod
├── main.go
├── renderer.go
├── main_test.go
├── standard.txt
├── shadow.txt
└── thinkertoy.txt
```

Run with the standard banner:

```bash
go run . "Hello" standard
```

Run with the shadow banner:

```bash
go run . "Hello World" shadow
```

Run with the thinkertoy banner and a logical line break:

```bash
go run . "Hello\nWorld" thinkertoy
```

Run all unit tests:

```bash
go test -v
```

---

# 🧭 High-Level Architecture

```mermaid
flowchart TD
    A["💻 CLI Text<br/>os.Args[1]"] --> H["🎨 renderText"]
    B["🎭 CLI Banner<br/>os.Args[2]"] --> C["✅ Validate banner"]
    C --> D["📄 Select banner file"]
    D --> E["📖 os.ReadFile"]
    E --> F["🧱 []byte"]
    F --> G["🔤 Convert to string"]
    G --> I["🧹 Normalize CRLF"]
    I --> J["✂️ Split into lines"]
    J --> K["📚 []string banner lines"]

    K --> H
    H --> L["🔎 getGlyph"]
    K --> L
    L --> M["🧩 8-row glyph"]
    M --> H
    H --> N["📝 Final ASCII-art string"]
    N --> O["🖥️ fmt.Print"]

    classDef input fill:#DBEAFE,stroke:#2563EB,color:#111827;
    classDef process fill:#EDE9FE,stroke:#7C3AED,color:#111827;
    classDef data fill:#DCFCE7,stroke:#16A34A,color:#111827;
    classDef output fill:#FEF3C7,stroke:#D97706,color:#111827;

    class A,B input;
    class C,D,E,G,I,J,H,L process;
    class F,K,M,N data;
    class O output;
```

The design separates three responsibilities:

```text
Banner Selection & Validation
      ↓
Selected Banner Loading
      ↓
Glyph Lookup + Rendering
      ↓
Output
```

---

# 🔄 Data Flow

The complete data path is:

```text
CLI arguments
   │
   ├── os.Args[1] → input text
   │
   └── os.Args[2] → banner name
                     │
                     ▼
               validate banner
                     │
                     ▼
     standard / shadow / thinkertoy
                     │
                     ▼
                 bannerFile
                     │
                     ▼
                 os.ReadFile
                     │
                     ▼
                   []byte
                     │
                     ▼
                string(data)
                     │
                     ▼
             normalize "\r\n"
                     │
                     ▼
           strings.Split(...,"\n")
                     │
                     ▼
             []string banner lines
                     │
input text ──────────┤
                     ▼
                renderText
                     │
                     ▼
                 getGlyph
                     │
                     ▼
             row-by-row assembly
                     │
                     ▼
              final result string
                     │
                     ▼
                 fmt.Print
```

---

# 🗂️ Banner File Model

The selected external font source is one of:

```text
standard.txt
shadow.txt
thinkertoy.txt
```

Each banner contains printable ASCII characters in ascending order using the same structural format.

The printable range is:

```text
ASCII 32  → space
...
ASCII 65  → A
...
ASCII 97  → a
...
ASCII 126 → ~
```

There are:

```text
95 printable ASCII characters
```

Each character occupies a block of:

```text
1 separator line
+
8 drawing lines
=
9 lines
```

Therefore:

```text
95 × 9 = 855 lines
```

This structural model is shared by the three banner files used by the project.

---

# 🧮 ASCII Addressing Logic

The program calculates glyph positions directly.

For a rune `r`:

```go
block := int(r) - 32
```

Then:

```go
glyphStart := block*9 + 1
```

Why `32`?

Because ASCII `32` is the first printable character: `space`.

Why `9`?

Because each character block contains one separator line plus eight drawing rows.

Why `+1`?

Because the first line of each block is the separator, so the first drawing row starts one line later.

## Example: `A`

```text
A = ASCII 65

block:
65 - 32 = 33

block offset:
33 × 9 = 297

first drawing row:
297 + 1 = 298
```

So the glyph rows are:

```text
lines[298]
lines[299]
lines[300]
lines[301]
lines[302]
lines[303]
lines[304]
lines[305]
```

---

# 🎨 Rendering Algorithm

The key rendering idea is:

> Characters are not printed one complete glyph at a time. The output is assembled horizontally, one row at a time.

For:

```text
ABC
```

the renderer builds:

```text
output row 0 = A row 0 + B row 0 + C row 0
output row 1 = A row 1 + B row 1 + C row 1
...
output row 7 = A row 7 + B row 7 + C row 7
```

```mermaid
flowchart LR
    A["Input: ABC"] --> B["Row 0"]
    B --> C["A[0]"]
    B --> D["B[0]"]
    B --> E["C[0]"]
    C --> F["currentRow"]
    D --> F
    E --> F
    F --> G["Append newline"]
    G --> H["Next row"]
```

Conceptual pseudocode:

```text
for each row from 0 to 7:
    currentRow = ""

    for each character in input:
        glyph = getGlyph(character)
        currentRow += glyph[row]

    result += currentRow + newline
```

---

# 🧰 Function Reference

## `getGlyph`

```go
func getGlyph(r rune, lines []string) []string
```

**Responsibility:** locate and return the eight drawing rows belonging to one printable ASCII character.

**Inputs**

```text
r
→ rune representing the requested character

lines
→ []string containing the loaded banner
```

**Output**

```text
[]string
```

containing exactly eight rows.

---

## `renderText`

```go
func renderText(input string, lines []string) string
```

**Responsibility:** convert complete input text into final ASCII-art output.

It handles:

- Empty input
- `\n`
- Multiline logical segments
- Eight-row rendering
- Calls to `getGlyph`
- Horizontal concatenation
- Final result construction

---

## `main`

```go
func main()
```

**Responsibility:** orchestrate the program:

```text
CLI validation
→ banner-name validation
→ banner-file selection
→ selected banner loading
→ CRLF normalization
→ banner splitting
→ renderText
→ output
```

---

# 🧱 Data Structures & Types

| Type | Role | Example |
|---|---|---|
| `string` | Input, banner name, banner text, final output | `"Hello"`, `"shadow"` |
| `[]string` | Banner lines or glyph rows | 8 rows of `A` |
| `[]byte` | Raw file data from `os.ReadFile` | `data` |
| `rune` | One input character | `'A'` |
| `int` | Row/block indexes | `33`, `7` |
| `error` | File-read failure | `err` |

## Why `rune`?

The loop:

```go
for _, r := range input
```

provides each character as a `rune`.

The current project renders printable ASCII, so the rune value is directly usable in the ASCII addressing formula.

---

# ↩️ Newline Handling

Example:

```bash
go run . "Hello\nWorld" shadow
```

The renderer treats this as:

```text
Hello
World
```

Conceptually:

```text
"Hello\nWorld"
↓
strings.Split(input, "\\n")
↓
["Hello", "World"]
↓
render first block
↓
render second block
```

For:

```text
Hello\n\nWorld
```

the empty logical segment produces a blank line between the two rendered blocks.

---

# 🧼 Cross-Platform Line Endings

Any selected banner file can contain Unix:

```text
\n
```

or Windows:

```text
\r\n
```

The program normalizes Windows endings:

```go
text = strings.ReplaceAll(text, "\r\n", "\n")
```

Without this, a remaining `\r` can interfere with horizontal terminal rendering.

---

# ⏱️ Complexity Analysis

Let:

```text
C = number of input characters
R = glyph height = 8
B = total generated output characters
```

## `getGlyph`

It reads exactly eight rows.

Since `R = 8` is constant:

```text
Time  = O(1)
Space = O(1)
```

Relative to variable glyph height, it would be `O(R)`.

## `renderText`

At the algorithmic level:

```text
R × C
```

Since `R = 8`:

```text
Time ≈ O(C)
```

Repeated string concatenation may create additional copying because Go strings are immutable.

A future optimization could use:

```go
strings.Builder
```

Overall memory is dominated by:

```text
banner data + generated output
```

---

# 🧪 Unit Testing

The project includes:

```text
main_test.go
```

Current tests:

```text
TestGetGlyph
TestRenderSingleCharacter
TestRenderMultipleCharacters
TestRenderEmptyString
TestRenderNewlineOnly
TestRenderTextWithNewline
TestRenderDoubleNewline
TestRenderSpace
TestBannerFiles
```

Run:

```bash
go test -v
```

Expected result after running the complete project tests:

```text
=== RUN   TestGetGlyph
--- PASS: TestGetGlyph
=== RUN   TestRenderSingleCharacter
--- PASS: TestRenderSingleCharacter
=== RUN   TestRenderMultipleCharacters
--- PASS: TestRenderMultipleCharacters
=== RUN   TestRenderEmptyString
--- PASS: TestRenderEmptyString
=== RUN   TestRenderNewlineOnly
--- PASS: TestRenderNewlineOnly
=== RUN   TestRenderTextWithNewline
--- PASS: TestRenderTextWithNewline
=== RUN   TestRenderDoubleNewline
--- PASS: TestRenderDoubleNewline
=== RUN   TestRenderSpace
--- PASS: TestRenderSpace
=== RUN   TestBannerFiles
=== RUN   TestBannerFiles/standard.txt
=== RUN   TestBannerFiles/shadow.txt
=== RUN   TestBannerFiles/thinkertoy.txt
--- PASS: TestBannerFiles
    --- PASS: TestBannerFiles/standard.txt
    --- PASS: TestBannerFiles/shadow.txt
    --- PASS: TestBannerFiles/thinkertoy.txt
PASS
```

## Testing strategy

The unit tests use predictable in-memory banner data to verify the algorithm independently of terminal output.

This allows focused testing of:

```text
glyph lookup
row order
horizontal composition
newline behavior
```

The real `standard.txt`, `shadow.txt`, and `thinkertoy.txt` files are checked separately.

---

# ✅ Testing & Acceptance

Recommended manual acceptance:

```bash
go run . "Hello" standard
go run . "Hello World" shadow
go run . "123" thinkertoy
go run . "ABCabc" standard
go run . "Hello\nWorld" shadow
go run . "Hello\n\nWorld" thinkertoy
go run . "" standard
go run . "Hello" wrong
```

Automated tests:

```bash
go test
```

Verbose tests:

```bash
go test -v
```

Formatting and static analysis:

```bash
go fmt ./...
go vet ./...
```

---

# 📁 Project Structure

```text
ASCII-ART-FS/
├── go.mod
├── main.go
├── renderer.go
├── main_test.go
├── standard.txt
├── shadow.txt
├── thinkertoy.txt
└── README.md
```

### `main.go`

CLI validation, banner selection, banner-file loading, line-ending normalization, rendering orchestration, and final output.

### `renderer.go`

Reusable core rendering logic containing `getGlyph` and `renderText`.

### `main_test.go`

Unit tests for glyph lookup, rendering, newline behavior, spaces, and the three real banner files.

### `standard.txt`, `shadow.txt`, `thinkertoy.txt`

The three selectable ASCII-art banner sources.

### `go.mod`

Go module definition.

### `README.md`

Architecture, algorithms, data flow, testing, complexity, and usage documentation.

---

# 🧩 Engineering Decisions

## Separate rendering from printing

`renderText` returns a string instead of printing directly.

```text
render
↓
return string
↓
main chooses output destination
```

This improves reuse and testability.

## Selectable banners with one shared renderer

The banner choice is handled before rendering. Once the selected file is loaded and split into `lines`, the same `renderText` and `getGlyph` functions are reused for all three banners.

```text
banner name
↓
selected file
↓
[]string lines
↓
same renderer
```

## Direct glyph addressing

The program calculates the banner position instead of scanning the whole file.

```text
character
↓
ASCII offset
↓
block
↓
glyphStart
```

## Preserve whitespace

The banner is split with:

```go
strings.Split(text, "\n")
```

not `strings.Fields`, because spaces are part of the ASCII-art drawing.

## Row-first rendering

The outer loop processes rows; the inner loop processes characters.

That produces horizontal text correctly.

## Testable core

The core renderer is outside `main`, so tests can compare returned strings directly.

---

# ⚠️ Edge Cases

The implementation considers:

- Empty input
- Single character
- Multiple characters
- Spaces
- Numbers
- Printable punctuation
- Single newline
- Consecutive newlines
- Windows CRLF banners
- Unix LF banners
- Invalid banner names
- Missing or unreadable banner files

The supported printable ASCII range is:

```text
32 ... 126
```

---

# 🎓 Learning Outcomes

### Go fundamentals

- Strings
- Slices
- Bytes
- Runes
- Nested loops
- `append`
- Functions
- Errors
- CLI arguments
- `switch`-based banner validation and selection

### Standard library

```text
fmt
os
strings
testing
```

### Algorithms

- Direct indexed lookup
- Character-to-glyph mapping
- Row-major rendering
- Horizontal composition
- Newline segmentation
- Deterministic transformation

### File processing

- Selectable external banner-file loading
- Byte-to-string conversion
- Whitespace preservation
- Cross-platform line endings
- Fixed-size block addressing

### Software design

- Separation of concerns
- Small-function design
- Reusable rendering logic
- Testable core architecture
- Input → Process → Output flow

### Testing

- Unit tests
- Synthetic test data
- Expected vs actual comparison
- Edge-case coverage
- Validation of all three real banner files

---

# 🚀 Future Extensions

The same core can later support:

```text
ASCII-ART-OUTPUT
→ write rendered output to a file

ASCII-ART-COLOR
→ add terminal color

ASCII-ART-JUSTIFY
→ position output according to terminal width

ASCII-ART-REVERSE
→ decode ASCII art back into text
```

The core architectural principle is:

```text
Keep rendering reusable
while input, style, layout, or output behavior evolves.
```

---

# 🔗 Reference

Official 01Edu ASCII Art subject:

https://public.01-edu.org/subjects/ascii-art/

ASCII Art FS historical subject wording/reference:

https://github.com/Muslimah94/ascii-art

Go unit testing tutorial:

https://go.dev/doc/tutorial/add-a-test

---

<div align="center">

### 🟦 Input + Banner → 🟪 Banner Selection → 🟩 Glyph Rendering → 🟨 Output

Built with Go as an exercise in banner selection, file processing, ASCII addressing, deterministic rendering, testing, and clean program structure.

</div>
