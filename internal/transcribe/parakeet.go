package transcribe

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	maxCueChars    = 84
	maxCueDuration = 7 * time.Second
	maxCueGap      = time.Second
)

type span struct {
	start, end time.Duration
	text       string
}

var spanRe = regexp.MustCompile(`^  \[ *([\d.]+) -> *([\d.]+)\] (.*)$`)

func runParakeet(opt Options, wav, outBase string) error {
	args := []string{"-q", "-m", opt.ModelPath, "--timestamps", "token"}
	if opt.Lang != "auto" {
		args = append(args, "-l", opt.Lang)
	}
	out, err := exec.Command(opt.EnginePath, append(args, wav)...).Output()
	if err != nil {
		return err
	}

	segments, words := parseOutput(string(out))
	text := formatTxt(segments)
	if opt.Format == "srt" {
		text = formatSrt(groupCues(words))
	}
	return os.WriteFile(outBase+"."+opt.Format, []byte(text), 0o644)
}

func parseOutput(out string) (segments, words []span) {
	var section string
	for line := range strings.Lines(out) {
		line = strings.TrimRight(line, "\r\n")
		m := spanRe.FindStringSubmatch(line)
		if m == nil {
			section, _, _ = strings.Cut(line, ":")
			continue
		}
		s := span{seconds(m[1]), seconds(m[2]), strings.TrimSpace(m[3])}
		switch section {
		case "segments":
			segments = append(segments, s)
		case "words":
			words = append(words, s)
		}
	}
	return segments, words
}

func seconds(s string) time.Duration {
	f, _ := strconv.ParseFloat(s, 64)
	return time.Duration(f*1000+0.5) * time.Millisecond
}

func groupCues(words []span) []span {
	var cues []span
	for _, w := range words {
		if n := len(cues); n > 0 {
			c := &cues[n-1]
			joined := c.text + " " + w.text
			if !strings.ContainsAny(c.text[len(c.text)-1:], ".?!") &&
				w.start-c.end <= maxCueGap &&
				w.end-c.start <= maxCueDuration &&
				utf8.RuneCountInString(joined) <= maxCueChars {
				c.text, c.end = joined, w.end
				continue
			}
		}
		if w.text != "" {
			cues = append(cues, w)
		}
	}
	return cues
}

func formatTxt(segments []span) string {
	var b strings.Builder
	for _, s := range segments {
		fmt.Fprintln(&b, s.text)
	}
	return b.String()
}

func formatSrt(cues []span) string {
	var b strings.Builder
	for i, c := range cues {
		fmt.Fprintf(&b, "%d\n%s --> %s\n%s\n\n", i+1, srtTime(c.start), srtTime(c.end), c.text)
	}
	return b.String()
}

func srtTime(d time.Duration) string {
	ms := d.Milliseconds()
	return fmt.Sprintf("%02d:%02d:%02d,%03d", ms/3600000, ms/60000%60, ms/1000%60, ms%1000)
}
