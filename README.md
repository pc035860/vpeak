# vpeak
`vpeak` is a tool that allows you to interact with [VOICEPEAK](https://www.ah-soft.com/voice/6nare/) from the command line or within your Go applications.

## Features

- **CLI Tool**: Use `vpeak` from the command line to generate speech audio.
- **Go Library**: Import `vpeak` into your Go projects to generate speech programmatically.

---
## Handling Audio Files: Platform Differences

### About audio files (.wav)

The behavior of audio file handling depends on the options provided:

- **On macOS**: Temporary `.wav` files are automatically deleted after playback unless explicitly preserved using the `-silent`, `-o`, or `-d` options.
- **On Windows**: `.wav` files are never automatically deleted after playback, ensuring compatibility with Windows' file handling.
You may need to manually delete the files after playback if you don't want them to persist.
---
## CLI Usage

### Installation

To install `vpeak` as a CLI tool, run the following command:

```sh
go install github.com/pc035860/vpeak/cmd/vpeak@natsuki-karin
```

This will download, build, and install the vpeak binary to your $GOBIN directory (usually $HOME/go/bin).

### Usage

Execute the following command to have VOICEPEAK speak the string passed as an argument (default narrator: 夏色花梨):

```sh
# Basic (default narrator: 夏色花梨)
vpeak -e "sasayaki=50" "こんにちは"

# Specify narrator by alias
vpeak -n karin -e "sasayaki=50,sagesumi=20" "こんにちは"

# Output to file
vpeak -e "sasayaki=100" -o ./hello.wav "こんにちは"

# Control speed/pitch (see ranges below)
vpeak -e "sasayaki=80" --speed 120 --pitch -50 "こんにちは"

# Debug: print the full voicepeak command before execution
vpeak --debug -e "sasayaki=100" "こんにちは"
```

Converts all text files(`.txt`) in the directory specified by the `-d` option to audio files (`.wav`).

```sh
# Process all .txt under a directory (default narrator: 夏色花梨)
vpeak -d your-dir

# With emotions and output directory override
vpeak -n karin -e "sasayaki=50,sagesumi=20" -o your-dir-2 -d your-dir
```

### Silent mode

When the `-silent` option is used, no voice playback is performed, and the generated files are not automatically deleted. This option is useful if you only want to generate audio files.

```
vpeak -silent "こんにちは"
```

### About audio files(.wav)

The audio file will remain only if outputPath is specified, executed per directory, or silent mode is enabled.

### Command infomation

Run the `help` command for more information.

```
vpeak -h
```

### Listing voices and emotions

```sh
# List available narrators from VOICEPEAK
vpeak --list-narrators

# List emotions for a narrator (defaults to 夏色花梨 if -n omitted)
vpeak --list-emotions -n "夏色花梨"
```

---
## Library Usage

You can also use `vpeak` as a Go library in your own applications.

### Installation

To install the library, run:

```sh
go get github.com/pc035860/vpeak@natsuki-karin
```

### Importing the Library

In your Go code, import the `vpeak` package:

```go
import "github.com/pc035860/vpeak"
```

### Example Usage

Here's an example of how to use `vpeak` in your Go program:

```go
package main

import (
    "fmt"
    "log"

    "github.com/pc035860/vpeak"
)

func main() {
    text := "こんにちは"
    speed := 120
    pitch := -50
    opts := vpeak.Options{
        Narrator: "夏色花梨",            // Or alias via CLI: -n karin
        Emotions: map[string]int{        // Official emotion names from VOICEPEAK
            "sasayaki": 80,
            "sagesumi": 20,
        },
        Speed:   &speed,                 // 50..200
        Pitch:   &pitch,                 // -300..300
        Output:  "hello.wav",
        Silent:  false,
        Debug:   false,
    }

    if err := vpeak.GenerateSpeech(text, opts); err != nil {
        log.Fatalf("Failed to generate speech: %v", err)
    }

    fmt.Println("Speech generated successfully.")
}
```

### Options

- `-n, --narrator`: Narrator name. Default: `夏色花梨`. Alias: `karin`.
- `-e, --emotion`: Emotion expression(s). Accepts a CSV like `name=val,name2=val2` and can be repeated.
  - Only emotions supported by the narrator are sent; unspecified supported ones are set to 0.
  - Example: `-e "sasayaki=50,sagesumi=20"` or `-e sasayaki=50 -e sagesumi=20`.
- `--speed`: 50..200
- `--pitch`: -300..300
- `-o, --out`: Output file path (or output directory in `-d` mode). If not set, defaults to `output.wav`.
- `-d`: Process all `.txt` files under a directory.
- `--silent`: Disable playback; never auto-delete output files.
- `--debug`: Print the full `voicepeak` command before execution.
- `--list-narrators`: Print `voicepeak --list-narrator` and exit.
- `--list-emotions`: Print `voicepeak --list-emotion <narrator>` and exit (uses `-n` or default narrator).

### Processing Text Files in a Directory

You can also process all text files in a directory:

```go
package main

import (
    "fmt"
    "log"

    "github.com/pc035860/vpeak"
)

func main() {
    dir := "your-dir"
    opts := vpeak.Options{
        Narrator: "f1",
        Emotion:  "happy",
        Output:   "your-dir-2", // Output directory
        Silent:   true,
    }

    if err := vpeak.ProcessTextFiles(dir, opts); err != nil {
        log.Fatalf("Failed to process text files: %v", err)
    }

    fmt.Println("Text files processed successfully.")
}
```

---

## Support
vpeak is currently tested under the following conditions. Compatibility with other environments is not guaranteed.

### OS
- macOS: M1 or later (arm64)
- Windows: Windows 11 (64-bit)

(We have not tested outside of these versions.)

### VOICEPEAK
- Updated to the latest version (tested with `1.2.7`)
- Default paths for macOS & Windows are defined in [the code](https://github.com/shinshin86/vpeak/blob/main/vpeak.go#L16-L24).
If VOICEPEAK is installed elsewhere, update the VoicepeakPath variable.

### Other OS
- Currently, Linux and other operating systems are not supported.

## License
[MIT](./LICENSE)

## Author

[Yuki Shindo](https://shinshin86.com/en)