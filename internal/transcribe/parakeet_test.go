package transcribe

import "testing"

const sample = `run: ok
text: Так, а что? Опа.
segments: 2
  [   4.40 ->    5.04] Так, а что?
  [3661.50 -> 3662.00] Опа.
words: 4
  [   4.40 ->    4.72] Так,
  [   4.72 ->    4.96] а
  [   4.96 ->    5.04] что?
  [3661.50 -> 3662.00] Опа.
tokens: 1
  [   4.40 ->    4.72] p=0.990  Так
`

func TestParakeetOutput(t *testing.T) {
	segments, words := parseOutput(sample)
	if got, want := formatTxt(segments), "Так, а что?\nОпа.\n"; got != want {
		t.Errorf("txt = %q, want %q", got, want)
	}
	want := "1\n00:00:04,400 --> 00:00:05,040\nТак, а что?\n\n2\n01:01:01,500 --> 01:01:02,000\nОпа.\n\n"
	if got := formatSrt(groupCues(words)); got != want {
		t.Errorf("srt = %q, want %q", got, want)
	}
}
