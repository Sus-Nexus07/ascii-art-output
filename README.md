
# ASCII Art Output

A command-line tool written in Go that converts text into ASCII art and either prints it to the terminal or writes it to a file using the `--output=` flag.

---

## 📁 Project Structure

```
output-practice/
├── main.go           # Entry point - handles arguments and output routing
├── ascii/
│   ├── ascii.go      # Core logic - ReadBanner and Render functions
│   └── ascii_test.go # Unit tests for the ascii package
├── banners/
│   ├── standard.txt  # Standard ASCII art font
│   ├── shadow.txt    # Shadow ASCII art font
│   └── thinkertoy.txt# Thinkertoy ASCII art font
├── go.mod            # Go module definition
└── README.md         # Project documentation
```

---

## 🚀 Usage

```bash
go run . [OPTION] [STRING] [BANNER]
```

| Argument | Description | Required |
|---|---|---|
| `[OPTION]` | `--output=<fileName.txt>` flag to write to a file | Optional |
| `[STRING]` | The text to convert to ASCII art | Required |
| `[BANNER]` | The banner style: `standard`, `shadow`, `thinkertoy` | Optional (default: `standard`) |

---

## 📌 Examples

### Print to terminal (no flag)
```bash
go run . "hello"
```
```
 _              _   _          
| |            | | | |         
| |__     ___  | | | |   ___   
|  _ \   / _ \ | | | |  / _ \ 
| | | | |  __/ | | | | | (_) |
|_| |_|  \___| |_| |_|  \___/ 
```

---

### Print with a specific banner
```bash
go run . "hello" shadow
```

---

### Write output to a file
```bash
go run . --output=banner.txt "hello"
cat -e banner.txt
```

---

### Write output to a file with a specific banner
```bash
go run . --output=banner.txt "hello" shadow
cat -e banner.txt
```

---

### Special case: empty filename renders as ASCII art
```bash
go run . --output=
```
Renders `--output=` as ASCII art and prints to terminal.

---

## ⚠️ Error Cases

| Command | Result |
|---|---|
| `go run .` | Usage message printed |
| `go run . --output=banner.txt` | Usage message printed (no input string) |
| `go run . "hello" shadow thinkertoy extra` | Usage message printed (too many args) |
| `go run . "Hello🔥"` | Error: unsupported character |
| `go run . "hello" fakebanner` | Error: banner file not found |

---

## 🎨 Available Banners

### standard (default)
```
 _              _   _          
| |            | | | |         
| |__     ___  | | | |   ___   
|  _ \   / _ \ | | | |  / _ \ 
| | | | |  __/ | | | | | (_) |
|_| |_|  \___| |_| |_|  \___/ 
```

### shadow
```
                                
_|    _|   _|_|   _| _| _|_|_| 
_|    _| _|_|_|_| _| _| _|    
_|    _| _|       _| _| _|    
  _|_|     _|_|_| _| _|   _|_|_|
```

### thinkertoy
```
o  o     o o o   
|  |     | | |   
O--O o-o | | o-o 
|  | |-' | | |   
o  o o-o o o o-o 
```

---

## 🧪 Running Tests

Run all tests in the ascii package:
```bash
go test ./ascii/
```

Run tests with detailed output:
```bash
go test ./ascii/ -v
```

### What the Tests Cover

| Test | Description |
|---|---|
| `TestReadBannerStandard` | Verifies standard banner loads with 95 characters |
| `TestReadBannerShadow` | Verifies shadow banner loads without errors |
| `TestReadBannerThinkertoy` | Verifies thinkertoy banner loads without errors |
| `TestReadBannerInvalid` | Verifies non-existent banner returns an error |
| `TestRenderEmpty` | Verifies empty input produces empty output |
| `TestRenderNewlineOnly` | Verifies `\n` input produces a single newline |
| `TestRenderHello` | Verifies "Hello" produces exactly 8 lines |
| `TestRenderNewlineSplit` | Verifies `Hello\nThere` produces 16 lines |
| `TestRenderDoubleNewline` | Verifies `Hello\n\nThere` produces 17 lines |
| `TestRenderUnsupportedCharacter` | Verifies emoji returns an error |
| `TestRenderSupportedCharactersOnly` | Verifies valid ASCII input produces no error |
| `TestRenderRealNewlineInInput` | Verifies real newline character returns an error |
| `TestRenderWhitespaceOnly` | Verifies whitespace input doesn't crash |
| `TestRenderSpacesProduceOutput` | Verifies space produces 8 lines of blank art |
| `TestOutputFileCreation` | Verifies file writing pipeline works correctly |

---

## ⚙️ How It Works

### 1. Argument Parsing
The program reads command line arguments and determines:
- Whether an `--output=` flag was provided
- What the input string is
- Which banner font to use

### 2. Banner Loading (`ReadBanner`)
- Reads the banner `.txt` file from the `banners/` folder
- Maps each of the 95 printable ASCII characters (32–126) to its 8-line art block
- Validates the file has the correct number of lines (855 minimum)

### 3. Rendering (`Render`)
- Splits input on literal `\n` for multi-line support
- Renders each character row by row across all 8 rows
- Builds the full output using `strings.Builder` for efficiency

### 4. Output Routing
- If `--output=<file>` was given → writes ASCII art to the file
- Otherwise → prints ASCII art to the terminal

---

## ⏱️ Time Complexity

| Operation | Complexity |
|---|---|
| Banner loading | O(n) where n = lines in file |
| Character lookup | O(1) using Go map |
| Rendering | O(n) where n = input length |
| File writing | O(n) where n = output length |

Overall: **O(n)** — linear in input size, very efficient.

---

## 📦 Dependencies

Only Go standard library packages are used:
- `fmt` — terminal output and error formatting
- `os` — file system operations
- `strings` — string manipulation

---

## 🌐 Supported Characters

All **95 printable ASCII characters** (codes 32–126):
- Uppercase letters: `A-Z`
- Lowercase letters: `a-z`
- Digits: `0-9`
- Spaces and special characters: `! " # $ % & ' ( ) * + , - . / : ; < = > ? @ [ \ ] ^ _ ` { | } ~`

**Not supported:** emojis, accented characters, or any character outside ASCII 32–126.

---

## ✅ Good Practices Followed

- All errors are handled and never ignored
- Files are always closed using `defer`
- Functions have a single clear responsibility
- No global variables
- Unit tests cover all major cases
- Code is readable with clear comments throughout

## Author

- Richard Obodo

