# GoIndic - Multi-Language Writing Assistant for Indic Languages

A comprehensive writing assistant tool inspired by GoTamil, supporting multiple Indic languages including Tamil, Hindi, Telugu, Kannada, Malayalam, Bengali, Marathi, Gujarati, Punjabi, and Odia.

## Features

### 🔤 Transliteration
Convert English/Roman script to native Indic scripts in real-time:
- **Tamil**: "vanakkam" → "வணக்கம்"
- **Hindi**: "namaste" → "नमस्ते"
- **Telugu**: "namaskaram" → "నమస్కారం"
- **And more...**

### ✅ Grammar & Spelling Checker
Intelligent grammar and spelling checking for supported Indic languages with real-time suggestions.

### 🎨 Writing Style Assistance
Get suggestions for tone and style appropriate for your context (formal, casual, business, etc.).

### 📚 Educational Mode
Learn as you write with explanations for corrections and suggestions.

## Supported Languages

- 🟢 Tamil (தமிழ்)
- 🟢 Hindi (हिंदी)
- 🟢 Telugu (తెలుగు)
- 🟢 Kannada (ಕನ್ನಡ)
- 🟢 Malayalam (മലയാളം)
- 🟢 Bengali (বাংলা)
- 🟢 Marathi (मराठी)
- 🟢 Gujarati (ગુજરાતી)
- 🟢 Punjabi (ਪੰਜਾਬੀ)
- 🟢 Odia (ଓଡ଼ିଆ)

## Installation

```bash
go get github.com/Skandesh/go-tamil-clone
```

## Usage

### As a Library

```go
package main

import (
    "fmt"
    "github.com/Skandesh/go-tamil-clone/pkg/transliterate"
)

func main() {
    // Transliterate to Tamil
    result, err := transliterate.Convert("vanakkam", "tamil")
    if err != nil {
        panic(err)
    }
    fmt.Println(result) // Output: வணக்கம்

    // Transliterate to Hindi
    result, err = transliterate.Convert("namaste", "hindi")
    if err != nil {
        panic(err)
    }
    fmt.Println(result) // Output: नमस्ते
}
```

### As a CLI Tool

```bash
# Install the CLI
go install github.com/Skandesh/go-tamil-clone/cmd/goindic@latest

# Transliterate text
goindic transliterate -lang tamil -text "vanakkam"

# Check grammar
goindic check -lang tamil -text "வணக்கம் நண்பா"

# Get style suggestions
goindic style -lang hindi -text "namaste dost" -context casual
```

### As an HTTP API

```bash
# Run the API server
go run cmd/api/main.go

# Make requests
curl -X POST http://localhost:8080/api/transliterate \
  -H "Content-Type: application/json" \
  -d '{"text": "vanakkam", "language": "tamil"}'
```

## Architecture

```
go-tamil-clone/
├── cmd/
│   ├── goindic/          # CLI interface
│   └── api/              # HTTP API server
├── pkg/
│   ├── transliterate/    # Core transliteration engine
│   ├── languages/        # Language-specific implementations
│   │   ├── tamil/
│   │   ├── hindi/
│   │   ├── telugu/
│   │   ├── kannada/
│   │   ├── malayalam/
│   │   ├── bengali/
│   │   ├── marathi/
│   │   ├── gujarati/
│   │   ├── punjabi/
│   │   └── odia/
│   ├── checker/          # Grammar/spelling checker
│   └── style/            # Style suggestions engine
├── internal/
│   └── common/           # Shared utilities
└── test/                 # Test files and fixtures
```

## Development

```bash
# Clone the repository
git clone https://github.com/Skandesh/go-tamil-clone.git
cd go-tamil-clone

# Install dependencies
go mod download

# Run tests
go test ./...

# Build
go build ./cmd/goindic
```

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

MIT License - see LICENSE file for details

## Acknowledgments

Inspired by [GoTamil](https://www.gotamil.in/) - A free Tamil spelling & grammar checker.
