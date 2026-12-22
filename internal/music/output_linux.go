package music

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"time"
)

func playPCM(ctx context.Context, mix func([]float64) int) error {
	cmd := exec.CommandContext(ctx, "pw-cat", "--playback", "--raw",
		"--rate", fmt.Sprint(SampleRate), "--channels", "1", "--format", "s16",
		"--latency", "10ms", "-")
	cmd.Stdin = &pcmStream{mix: mix, next: time.Now().Add(-lookAhead)}
	cmd.Stderr = os.Stderr
	err := cmd.Run()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil {
		return fmt.Errorf("music: PipeWire: %w", err)
	}
	return nil
}
