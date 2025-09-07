# md2html

A simple but modular **Markdown to HTML converter** written in Go.  
Built as a CLI tool, it reads a Markdown file (or stdin) and outputs HTML, with optional standalone wrapping and syntax highlighting.

---

## Features

- Convert Markdown to HTML from file or stdin
- Output to file or stdout
- Standalone HTML document wrapping (`<!doctype html>`)
- Custom `<title>` support
- Optional CSS injection
- Syntax highlighting for fenced code blocks
- Modular structure:
  - `cmd/md2html` → CLI entrypoint
  - `converter/` → Markdown → HTML logic
  - `options/` → CLI flags and configuration

---

## Installation

Clone the repository and build:
```bash
git clone https://github.com/Probatio-Diabolica/md2html.git
cd html_ConV
go mod tidy
go build -o bin/md2html 
```

Or install globally:
```bash
go install ./cmd/md2html
```
# Usage
> Convert a file:
```bash
./md2html -in README.md -out out.html -title "My Doc"
```

> Pipe from stdin:
```bash
echo "# Hello World" | md2html > out.html
```

> Include a CSS file:
```bash
./md2html -in notes.md -out notes.html -css "style.css"
```
> Flags
```bash
  -in         Input Markdown file (default: stdin)
  -out        Output HTML file (default: stdout)
  -title      Document title (default: input filename or "Document")
  -standalone Wrap in full HTML document (default: true)
  -css        Optional CSS file/URL <link>
  -unsafe     Allow raw HTML in Markdown
```