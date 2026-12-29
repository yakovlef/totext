package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/yakovlef/totext/internal/deps"
)

var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Check and, if needed, install dependencies",
	RunE: func(cmd *cobra.Command, args []string) error {
		status, err := deps.Check(modelFlag, lang)
		if err != nil {
			return err
		}
		printStatus(status)
		if status.OK() {
			return nil
		}
		status, err = deps.Ensure(status)
		if err != nil {
			return err
		}
		fmt.Println("---")
		printStatus(status)
		return nil
	},
}

func printStatus(s deps.Status) {
	report("ffmpeg", s.FFmpegPath)
	report(s.Engine.Binary, s.EnginePath)
	report("model", s.ModelPath)
}

func report(name, path string) {
	if path == "" {
		fmt.Printf("✗ %s: not found\n", name)
		return
	}
	fmt.Printf("✓ %s: %s\n", name, path)
}
