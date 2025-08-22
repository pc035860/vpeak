package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/shinshin86/vpeak"
)

func main() {
	var (
		dirOpt      = flag.String("d", "", "Directory to read files from")
		outputOpt   = flag.String("o", "", "Output file path (Specify the name of the output directory if reading by directory (-d option))")
		narratorOpt = flag.String("n", "", "Specify the narrator (default: 夏色花梨). Aliases: karin")
		silentOpt   = flag.Bool("silent", false, "Silent mode (no sound)")
		debugOpt    = flag.Bool("debug", false, "Print the full voicepeak command before execution")
		listNarr    = flag.Bool("list-narrators", false, "List available narrators and exit")
		listEmo     = flag.Bool("list-emotions", false, "List emotions for the given narrator (or default) and exit")
	)

	// Repeatable -e: collects one or more emotion expressions (name or name=value or CSV)
	var emotionArgs []string
	flag.Func("e", "Specify emotion expression(s). Accepts name, name=value, or CSV (e.g., 'whisper=50,contempt=20'). Can be repeated.", func(v string) error {
		if strings.TrimSpace(v) == "" {
			return nil
		}
		emotionArgs = append(emotionArgs, v)
		return nil
	})

	// speed/pitch options
	const speedSentinel = -1
	const pitchSentinel = -1000
	speedOpt := flag.Int("speed", speedSentinel, "Speed (50 - 200)")
	pitchOpt := flag.Int("pitch", pitchSentinel, "Pitch (-300 - 300)")

	flag.Usage = func() {
		fmt.Printf("Usage: %s [OPTIONS] <text>\n", os.Args[0])
		fmt.Println("Options:")
		flag.PrintDefaults()
		fmt.Println("\nNarrator options:")
		fmt.Println("  Default narrator: 夏色花梨 (alias: karin)")
		fmt.Println("\nEmotion examples (accepts arbitrary names supported by your VOICEPEAK):")
		fmt.Println("  -e whisper=50 -e contempt=20")
		fmt.Println("  -e \"furious=70,overactive=30\"")
		fmt.Println("\nProsody controls:")
		fmt.Println("  --speed 50..200, --pitch -300..300")
		fmt.Println("\nNotes:")
		fmt.Println("  - The -e flag can be repeated; each value may be a single name, name=value, or a comma-separated list.")
	}

	help := flag.Bool("help", false, "Show help")

	flag.Parse()

	if *help {
		flag.Usage()
		os.Exit(0)
	}

	if (*listNarr || *listEmo) == false && len(flag.Args()) == 0 && *dirOpt == "" {
		log.Fatalf("Usage: %s [-n] <text>", os.Args[0])
	}

	// Handle listing commands
	if *listNarr {
		cmd := exec.Command(vpeak.VoicepeakPath, "--list-narrator")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Fatalf("Failed to list narrators: %v", err)
		}
		return
	}
	if *listEmo {
		narr := *narratorOpt
		if strings.TrimSpace(narr) == "" {
			narr = "夏色花梨"
		}
		// apply minimal alias mapping for listing path
		if strings.ToLower(strings.TrimSpace(narr)) == "karin" {
			narr = "夏色花梨"
		}
		cmd := exec.Command(vpeak.VoicepeakPath, "--list-emotion", narr)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Fatalf("Failed to list emotions: %v", err)
		}
		return
	}

	opts := vpeak.Options{
		Narrator: *narratorOpt,
		Output:   *outputOpt,
		Silent:   *silentOpt,
		Debug:    *debugOpt,
	}

	// Merge -e args into opts.Emotions
	if len(emotionArgs) > 0 {
		opts.Emotions = make(map[string]int)
		for _, raw := range emotionArgs {
			parseEmotionArg(raw, opts.Emotions)
		}
	}

	// Set speed/pitch if provided (range validated)
	if *speedOpt != speedSentinel {
		if *speedOpt < 50 || *speedOpt > 200 {
			log.Fatalf("Invalid --speed value: %d (expected 50-200)", *speedOpt)
		}
		v := *speedOpt
		opts.Speed = &v
	}
	if *pitchOpt != pitchSentinel {
		if *pitchOpt < -300 || *pitchOpt > 300 {
			log.Fatalf("Invalid --pitch value: %d (expected -300..300)", *pitchOpt)
		}
		v := *pitchOpt
		opts.Pitch = &v
	}

	if *dirOpt == "" {
		text := flag.Args()[0]
		if err := vpeak.GenerateSpeech(text, opts); err != nil {
			log.Fatalf("Error: %v", err)
		}
	} else {
		if err := vpeak.ProcessTextFiles(*dirOpt, opts); err != nil {
			log.Fatalf("Error: %v", err)
		}
	}

	fmt.Println("Commands executed successfully")
}

// parseEmotionArg parses one -e argument and merges into the provided map.
// It accepts:
//   name
//   name=value
//   csv: name1=v1,name2=v2
func parseEmotionArg(arg string, target map[string]int) {
	parts := strings.Split(arg, ",")
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		name := p
		strength := 100
		if i := strings.Index(p, "="); i >= 0 {
			name = strings.TrimSpace(p[:i])
			val := strings.TrimSpace(p[i+1:])
			if val != "" {
				if n, err := strconv.Atoi(val); err == nil {
					strength = n
				}
			}
		}
		if name == "" {
			continue
		}
		if strength < 0 {
			strength = 0
		}
		if strength > 100 {
			strength = 100
		}
		target[name] = strength
	}
}
