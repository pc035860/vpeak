package vpeak

import (
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
)

var VoicepeakPath string

func init() {
	if runtime.GOOS == "darwin" {
		VoicepeakPath = "/Applications/voicepeak.app/Contents/MacOS/voicepeak"
	} else if runtime.GOOS == "windows" {
		VoicepeakPath = "C:\\Program Files\\VOICEPEAK\\voicepeak.exe"
	} else {
		log.Fatal("Unsupported operating system")
	}
}

const (
	WavName = "output.wav"
)

var (
	narratorMap = map[string]string{
		"karin": "夏色花梨",
	}
)

// Options struct holds the settings for speech generation
type Options struct {
	Narrator string
	Emotion  string
	// Emotions allows specifying multiple emotions with strengths (0-100),
	// e.g., {"whisper":50, "contempt":20}. If empty and Emotion is provided,
	// Emotion will be used as a single emotion with default strength 100 unless
	// it already contains an explicit strength in the form name=value.
	Emotions map[string]int
	// Optional prosody controls
	Speed *int // 50 - 200 (if supported by Voicepeak CLI)
	Pitch *int // -300 - 300 (if supported by Voicepeak CLI)
	Output   string
	Silent   bool
	Debug    bool
}

// GenerateSpeech generates speech audio from the given text and options
func GenerateSpeech(text string, opts Options) error {
	options := buildOptions(text, opts)
	output := opts.Output
	if output == "" {
		output = WavName
	}

	if opts.Debug {
		log.Printf("voicepeak command: %s %s", VoicepeakPath, joinArgsForLog(options))
	}

	cmd1 := vpCmd(options)
	if err := cmd1.Run(); err != nil {
		return fmt.Errorf("voicepeak command failed: %v", err)
	}

	if !opts.Silent {
		if err := PlayAudio(output); err != nil {
			return err
		}

		// if the output is not specified, delete the generated wav file
		if runtime.GOOS != "windows" && output == WavName {
			if err := os.Remove(WavName); err != nil {
				return fmt.Errorf("failed to delete %s: %v", WavName, err)
			}
		}
	}

	return nil
}

// PlayAudio plays the specified audio file
func PlayAudio(wavName string) error {
	var cmd *exec.Cmd
	if runtime.GOOS == "darwin" {
		cmd = exec.Command("afplay", wavName)
	} else if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/c", "start", "", wavName)
	} else {
		return fmt.Errorf("unsupported operating system")
	}

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("wav file play failed: %v", err)
	}
	return nil
}

// ProcessTextFiles processes text files in a directory and generates audio files
func ProcessTextFiles(dir string, opts Options) error {
	files, err := ioutil.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("error reading directory: %v", err)
	}

	for _, file := range files {
		if !file.IsDir() && filepath.Ext(file.Name()) == ".txt" {
			filePath := filepath.Join(dir, file.Name())
			content, err := readTextFile(filePath)
			if err != nil {
				log.Printf("Error reading file (%s): %v", file.Name(), err)
				continue
			}

			outputName := convertWavExt(file.Name())
			outputPath := filepath.Join(dir, outputName)

			if opts.Output != "" {
				// Override directory output
				outputPath = filepath.Join(opts.Output, outputName)
			}

			localOpts := opts
			localOpts.Output = outputPath

			if err := GenerateSpeech(content, localOpts); err != nil {
				log.Printf("Error generating speech for file (%s): %v", file.Name(), err)
				continue
			}
		}
	}

	return nil
}

func vpCmd(options []string) *exec.Cmd {
	_, err := exec.LookPath(VoicepeakPath)
	if err != nil {
		log.Fatalf("Command not found: %v", err)
	}

	return exec.Command(VoicepeakPath, options...)
}

func convertWavExt(filename string) string {
	oldExt := filepath.Ext(filename)
	return strings.TrimSuffix(filename, oldExt) + ".wav"
}

func buildOptions(text string, opts Options) []string {
	options := []string{"-s", text}

	// Resolve narrator: default to 夏色花梨, apply alias if provided
	resolvedNarrator := resolveNarratorName(opts.Narrator)
	if resolvedNarrator != "" {
		options = append([]string{"--narrator", resolvedNarrator}, options...)
	}

	// Build emotion CSV once if provided (supports multiple emotions)
	emotionCSV := buildEmotionCSV(opts)
	if emotionCSV != "" {
		options = append(options, "--emotion", emotionCSV)
	}

	// Optional speed/pitch
	if opts.Speed != nil {
		options = append(options, "--speed", strconv.Itoa(*opts.Speed))
	}
	if opts.Pitch != nil {
		options = append(options, "--pitch", strconv.Itoa(*opts.Pitch))
	}

	if opts.Output != "" {
		options = append([]string{"-o", opts.Output}, options...)
	}

	return options
}

// buildEmotionCSV converts Options.Emotions (or legacy Options.Emotion) into
// a Voicepeak-compatible emotion CSV string: "name1=V1,name2=V2".
func buildEmotionCSV(opts Options) string {
	// Merge inputs without aliasing; use official names as provided
	canonical := normalizeEmotions(opts)
	if len(canonical) > 0 {
		// Fetch supported emotions for the resolved narrator and zero-fill others
		resolvedNarrator := resolveNarratorName(opts.Narrator)
		supported := getSupportedEmotions(resolvedNarrator)
		if len(supported) == 0 {
			// Fallback to a common set when CLI listing is unavailable
			supported = []string{"sasayaki", "sagesumi", "nageki", "buchigire", "hightension"}
		}
		// Build final map from supported only
		final := make(map[string]int, len(supported))
		for _, name := range supported {
			if v, ok := canonical[name]; ok {
				final[name] = v
			} else {
				final[name] = 0
			}
		}

		names := make([]string, 0, len(final))
		for name := range final {
			names = append(names, name)
		}
		sort.Strings(names)
		parts := make([]string, 0, len(names))
		for _, name := range names {
			parts = append(parts, fmt.Sprintf("%s=%d", name, final[name]))
		}
		return strings.Join(parts, ",")
	}

	// Fallback to legacy behavior
	if strings.TrimSpace(opts.Emotion) == "" {
		return ""
	}
	em := strings.TrimSpace(opts.Emotion)
	if strings.Contains(em, "=") {
		return em
	}
	return fmt.Sprintf("%s=%d", em, 100)
}

// normalizeEmotions merges legacy and new emotion inputs without aliasing.
func normalizeEmotions(opts Options) map[string]int {
	if len(opts.Emotions) == 0 && strings.TrimSpace(opts.Emotion) == "" {
		return nil
	}

	result := make(map[string]int)

	// from new map (keep names as provided)
	for k, v := range opts.Emotions {
		name := strings.TrimSpace(k)
		if name == "" {
			continue
		}
		if v < 0 {
			v = 0
		}
		if v > 100 {
			v = 100
		}
		result[name] = v
	}

	// from legacy string (supports csv)
	if s := strings.TrimSpace(opts.Emotion); s != "" {
		parts := strings.Split(s, ",")
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if p == "" {
				continue
			}
			name := p
			val := 100
			if i := strings.Index(p, "="); i >= 0 {
				name = strings.TrimSpace(p[:i])
				raw := strings.TrimSpace(p[i+1:])
				if raw != "" {
					if n, err := strconv.Atoi(raw); err == nil {
						val = n
					}
				}
			}
			if name == "" {
				continue
			}
			if val < 0 {
				val = 0
			}
			if val > 100 {
				val = 100
			}
			result[name] = val
		}
	}

	if len(result) == 0 {
		return nil
	}
	return result
}

func readTextFile(filePath string) (string, error) {
	content, err := ioutil.ReadFile(filePath)
	if err != nil {
		return "", err
	}
	return string(content), nil
}

// zeroFillWithList ensures that all names in the provided list exist in the map with at least 0.
func zeroFillWithList(m map[string]int, list []string) {
	for _, name := range list {
		if _, ok := m[name]; !ok {
			m[name] = 0
		}
	}
}

// resolveNarratorName applies alias mapping and default.
func resolveNarratorName(input string) string {
	name := strings.TrimSpace(input)
	if name == "" {
		return "夏色花梨"
	}
	if mapped, ok := narratorMap[strings.ToLower(name)]; ok {
		return mapped
	}
	return name
}

// getSupportedEmotions calls voicepeak --list-emotion <narrator> and returns the list of emotion names.
func getSupportedEmotions(narrator string) []string {
	if narrator == "" {
		return nil
	}
	cmd := exec.Command(VoicepeakPath, "--list-emotion", narrator)
	// Read only stdout to avoid debug noise from stderr
	out, err := cmd.Output()
	if err != nil {
		return nil
	}
	lines := strings.Split(string(out), "\n")
	var res []string
	validName := regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*$`)
	for _, ln := range lines {
		ln = strings.TrimSpace(ln)
		if ln == "" {
			continue
		}
		if validName.MatchString(ln) {
			res = append(res, ln)
		}
	}
	return res
}

// joinArgsForLog formats command-line arguments for readable debug output.
// It adds quotes if necessary and escapes inner quotes.
func joinArgsForLog(args []string) string {
	quoted := make([]string, 0, len(args))
	for _, a := range args {
		needsQuote := strings.ContainsAny(a, " \t\n\"'=")
		if needsQuote {
			// escape existing double quotes and backslashes
			escaped := strings.ReplaceAll(a, "\\", "\\\\")
			escaped = strings.ReplaceAll(escaped, "\"", "\\\"")
			quoted = append(quoted, "\""+escaped+"\"")
		} else {
			quoted = append(quoted, a)
		}
	}
	return strings.Join(quoted, " ")
}
