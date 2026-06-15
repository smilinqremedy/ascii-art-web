# ASCII Art Web

## Description

ASCII Art Web is a Go web application that converts user text into ASCII art using different banner styles.

Supported banners:

- standard
- shadow
- thinkertoy

---

## Authors

OCHECHE FREDRICK

---

## Usage

Clone repository:

```bash
git clone <repo>
```

Run:

```bash
go run .
```

Open:

```text
http://localhost:8080
```

---

## Implementation Details

1. HTTP server handles GET and POST requests.
2. Templates render the web interface.
3. Banner files are loaded and parsed.
4. Characters are converted into ASCII art.
5. Results are rendered back to the browser.