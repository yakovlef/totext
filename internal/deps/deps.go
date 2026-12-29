// Package deps detects and, with confirmation, installs totext's runtime
// dependencies: ffmpeg, a transcription engine and its model file.
package deps

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

type Engine struct {
	Name      string
	Binary    string
	BrewPkg   string
	RepoURL   string
	ModelFile string
	ModelURL  string
	ModelSize string
}

var Parakeet = Engine{
	Name:      "parakeet",
	Binary:    "transcribe-cli",
	BrewPkg:   "yakovlef/totext/transcribe-cpp",
	RepoURL:   "https://github.com/handy-computer/transcribe.cpp#build",
	ModelFile: "parakeet-ultra-Q8_0.gguf",
	ModelURL:  "https://huggingface.co/handy-computer/parakeet-ultra-gguf/resolve/39eeb55181f0d354fd934f06e92fd8d5037fed8e/parakeet-ultra-Q8_0.gguf",
	ModelSize: "~740MB",
}

var Whisper = Engine{
	Name:      "whisper",
	Binary:    "whisper-cli",
	BrewPkg:   "whisper-cpp",
	RepoURL:   "https://github.com/ggml-org/whisper.cpp#quick-start",
	ModelFile: "ggml-large-v3-turbo.bin",
	ModelURL:  "https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-large-v3-turbo.bin",
	ModelSize: "~1.5GB",
}

var parakeetLangs = strings.Fields("auto en de fr es it pt ru uk hr sl lv lt et fi sv da nl pl cs sk hu ro bg el mt")

type Status struct {
	Engine     Engine
	FFmpegPath string
	EnginePath string
	ModelPath  string
}

func (s Status) OK() bool {
	return s.FFmpegPath != "" && s.EnginePath != "" && s.ModelPath != ""
}

// Check looks for ffmpeg, the engine binary and its model without installing anything.
// model is "parakeet", "whisper", a path to a model file, or empty to pick by language.
func Check(model, lang string) (Status, error) {
	var s Status
	if model == "" {
		if p := os.Getenv("TOTEXT_MODEL"); p != "" && fileExists(p) {
			model = p
		}
	}
	switch model {
	case "":
		s.Engine = Whisper
		if slices.Contains(parakeetLangs, lang) {
			s.Engine = Parakeet
		}
		s.ModelPath = findModel(s.Engine)
	case Parakeet.Name:
		s.Engine = Parakeet
		s.ModelPath = findModel(s.Engine)
	case Whisper.Name:
		s.Engine = Whisper
		s.ModelPath = findModel(s.Engine)
	default:
		if !fileExists(model) {
			return s, fmt.Errorf("model not found: %s", model)
		}
		s.Engine = Whisper
		if strings.EqualFold(filepath.Ext(model), ".gguf") {
			s.Engine = Parakeet
		}
		s.ModelPath = model
	}
	s.lookupBinaries()
	return s, nil
}

func (s *Status) lookupBinaries() {
	if p, err := exec.LookPath("ffmpeg"); err == nil {
		s.FFmpegPath = p
	}
	if p, err := exec.LookPath(s.Engine.Binary); err == nil {
		s.EnginePath = p
	}
}

func findModel(e Engine) string {
	if e == Whisper {
		if p := os.Getenv("WHISPER_MODEL"); p != "" && fileExists(p) {
			return p
		}
		if home, err := os.UserHomeDir(); err == nil {
			legacy := filepath.Join(home, "whisper-models", e.ModelFile)
			if fileExists(legacy) {
				return legacy
			}
		}
	}
	if managed := managedModelPath(e); fileExists(managed) {
		return managed
	}
	return ""
}

func managedModelPath(e Engine) string {
	dir, err := os.UserCacheDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "totext", e.ModelFile)
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// Ensure prompts the user once for confirmation and then installs whatever
// is missing from Status, using the best available method for the current OS.
func Ensure(s Status) (Status, error) {
	if s.OK() {
		return s, nil
	}

	var missing []string
	if s.FFmpegPath == "" {
		missing = append(missing, "ffmpeg")
	}
	if s.EnginePath == "" {
		missing = append(missing, s.Engine.Binary)
	}
	if s.ModelPath == "" {
		missing = append(missing, fmt.Sprintf("model %s (%s)", s.Engine.ModelFile, s.Engine.ModelSize))
	}

	fmt.Fprintf(os.Stderr, "totext: missing dependencies: %s\n", strings.Join(missing, ", "))
	if !confirm("Install automatically?") {
		return s, fmt.Errorf("dependencies not installed, aborting")
	}

	if s.FFmpegPath == "" || s.EnginePath == "" {
		if err := installBinaries(s); err != nil {
			return s, err
		}
	}
	if s.ModelPath == "" {
		target := managedModelPath(s.Engine)
		if err := downloadModel(s.Engine, target); err != nil {
			return s, err
		}
		s.ModelPath = target
	}

	s.lookupBinaries()
	if !s.OK() {
		return s, fmt.Errorf("some dependencies are still missing, see totext doctor")
	}
	return s, nil
}

func confirm(prompt string) bool {
	fmt.Fprintf(os.Stderr, "%s [y/N] ", prompt)
	reader := bufio.NewReader(os.Stdin)
	line, err := reader.ReadString('\n')
	if err != nil {
		return false
	}
	line = strings.ToLower(strings.TrimSpace(line))
	return line == "y" || line == "yes"
}

func installBinaries(s Status) error {
	switch runtime.GOOS {
	case "darwin":
		return installViaBrew(s)
	case "linux":
		if _, err := exec.LookPath("brew"); err == nil {
			return installViaBrew(s)
		}
		return installLinuxFallback(s)
	case "windows":
		return installWindows(s)
	default:
		return fmt.Errorf("unsupported OS: %s, install ffmpeg and %s manually", runtime.GOOS, s.Engine.Binary)
	}
}

func installViaBrew(s Status) error {
	if _, err := exec.LookPath("brew"); err != nil {
		return fmt.Errorf("brew not found, install Homebrew (https://brew.sh) or install ffmpeg and %s manually", s.Engine.Binary)
	}
	var pkgs []string
	if s.FFmpegPath == "" {
		pkgs = append(pkgs, "ffmpeg")
	}
	if s.EnginePath == "" {
		pkgs = append(pkgs, s.Engine.BrewPkg)
	}
	if len(pkgs) == 0 {
		return nil
	}
	return runVisible("brew", append([]string{"install"}, pkgs...)...)
}

func installLinuxFallback(s Status) error {
	if s.FFmpegPath == "" {
		mgr, args := linuxPackageManager("ffmpeg")
		if mgr == "" {
			fmt.Fprintln(os.Stderr, "totext: no supported package manager found, install ffmpeg manually")
		} else if err := runVisible(mgr, args...); err != nil {
			return err
		}
	}
	if s.EnginePath == "" {
		fmt.Fprintf(os.Stderr, "totext: automatic %s install is not supported on Linux without Homebrew.\n", s.Engine.Binary)
		fmt.Fprintln(os.Stderr, "Install Homebrew (https://brew.sh) and rerun totext doctor, or build it manually:")
		fmt.Fprintln(os.Stderr, "  "+s.Engine.RepoURL)
	}
	return nil
}

func linuxPackageManager(pkg string) (string, []string) {
	switch {
	case commandExists("apt-get"):
		return "sudo", []string{"apt-get", "install", "-y", pkg}
	case commandExists("dnf"):
		return "sudo", []string{"dnf", "install", "-y", pkg}
	case commandExists("pacman"):
		return "sudo", []string{"pacman", "-S", "--noconfirm", pkg}
	default:
		return "", nil
	}
}

func installWindows(s Status) error {
	if s.FFmpegPath == "" {
		if commandExists("winget") {
			if err := runVisible("winget", "install", "-e", "--id", "Gyan.FFmpeg"); err != nil {
				return err
			}
		} else {
			fmt.Fprintln(os.Stderr, "totext: winget not found, install ffmpeg manually (https://ffmpeg.org/download.html)")
		}
	}
	if s.EnginePath == "" {
		fmt.Fprintf(os.Stderr, "totext: automatic %s install is not supported on Windows.\n", s.Engine.Binary)
		fmt.Fprintln(os.Stderr, "Easiest option: install WSL2 + Homebrew and run totext there, or build it yourself:")
		fmt.Fprintln(os.Stderr, "  "+s.Engine.RepoURL)
	}
	return nil
}

func commandExists(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func runVisible(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return cmd.Run()
}

func downloadModel(e Engine, target string) error {
	if !confirm(fmt.Sprintf("Download the model (%s) to %s?", e.ModelSize, target)) {
		return fmt.Errorf("model not downloaded, aborting")
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	tmp := target + ".part"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	defer out.Close()

	resp, err := http.Get(e.ModelURL)
	if err != nil {
		os.Remove(tmp)
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		os.Remove(tmp)
		return fmt.Errorf("model download failed: HTTP %d", resp.StatusCode)
	}

	fmt.Fprintln(os.Stderr, "totext: downloading model, this will take a couple of minutes...")
	if _, err := io.Copy(out, resp.Body); err != nil {
		os.Remove(tmp)
		return err
	}
	out.Close()
	return os.Rename(tmp, target)
}
