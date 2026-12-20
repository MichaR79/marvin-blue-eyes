package main

import (
	"context"
	"embed"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/HuskerMinion/techo5/echod/pkg/addonapi"
)

// The original 480x480 still image remains the home face. Turn frames are
// separate 320x320 images to keep the decoded frame set comfortably below
// TECHO5's 12 MiB turn-frame budget.
//
//go:embed assets/*.png
var imageFiles embed.FS

type frameFile struct {
	name string
	file string
}

func readImage(file string) ([]byte, error) {
	return imageFiles.ReadFile("assets/" + file)
}

func run(ctx context.Context) error {
	client, err := addonapi.Dial(ctx, "")
	if err != nil {
		return err
	}
	defer client.Close()

	// Keep the standby home face unchanged.
	standby, err := readImage("eyes_standby.png")
	if err != nil {
		return err
	}
	if _, err := client.PutImage(ctx, "eyes_standby", standby); err != nil {
		return err
	}
	if err := client.SetScene(ctx, "page", addonapi.Canvas("eyes_standby", "")); err != nil {
		return err
	}
	log.Printf("home face ready")

	frames := []frameFile{{name: "standby", file: "eyes_standby_turn.png"}}
	for i := 1; i <= 6; i++ {
		frames = append(frames, frameFile{name: frameName("listen", i), file: frameName("eyes_listen", i) + ".png"})
	}
	for i := 1; i <= 12; i++ {
		frames = append(frames, frameFile{name: frameName("think", i), file: frameName("eyes_think", i) + ".png"})
	}
	for i := 1; i <= 6; i++ {
		frames = append(frames, frameFile{name: frameName("reply", i), file: frameName("eyes_reply", i) + ".png"})
	}

	for _, frame := range frames {
		data, err := readImage(frame.file)
		if err != nil {
			return err
		}
		if _, err := client.PutTurnFrame(ctx, frame.name, data); err != nil {
			return err
		}
		log.Printf("uploaded turn frame %s (%d bytes)", frame.name, len(data))
	}

	pack := addonapi.TurnPack{
		Place: "above",
		Over:  "page",
		At:    &addonapi.TurnAt{X: 0.5, Y: 0.5, Size: 1.0},
		Words: &addonapi.TurnWords{None: true},
		Phases: map[string]addonapi.TurnPhase{
			"listening": {Frames: frameNames("listen", 6), FPS: 10},
			"thinking":  {Frames: frameNames("think", 12), FPS: 10},
			"replying":  {Frames: frameNames("reply", 6), FPS: 10},
			"done":      {Frames: []string{"standby"}, FPS: 1, Once: true},
			"failed":    {Frames: []string{"standby"}, FPS: 1, Once: true},
		},
	}
	if err := client.SetTurnPack(ctx, pack); err != nil {
		return err
	}
	log.Printf("turn pack ready: 320px frames, 10 fps; listen=6, think=12, reply=6")

	events := client.Events()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-client.Done():
			return client.Err()
		case event, ok := <-events:
			if !ok {
				return client.Err()
			}
			if event.Event == "shutdown" {
				return nil
			}
		}
	}
}

func frameName(kind string, n int) string {
	return fmt.Sprintf("%s_%d", kind, n)
}

func frameNames(kind string, count int) []string {
	out := make([]string, 0, count)
	for i := 1; i <= count; i++ {
		out = append(out, frameName(kind, i))
	}
	return out
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx)
	stop()
	if err != nil {
		log.Printf("marvin-blue-eyes: %v", err)
		os.Exit(1)
	}
}
