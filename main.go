package main

import (
	"context"
	"embed"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/HuskerMinion/techo5/echod/pkg/addonapi"
)

// The images are compiled into the executable, so the add-on does not need
// to read loose files from the device after it starts.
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

	// 1) Upload the still image used by the home face.
	standby, err := readImage("eyes_standby.png")
	if err != nil {
		return err
	}
	if _, err := client.PutImage(ctx, "eyes_standby", standby); err != nil {
		return err
	}

	// A canvas background fills the Spot's square display area. The Spot's
	// circular mask is applied by TECHO5 itself.
	face := addonapi.Canvas("eyes_standby", "")
	if err := client.SetScene(ctx, "page", face); err != nil {
		return err
	}

	// 2) Upload the frames used by the voice-turn animation.
	frames := []frameFile{
		{name: "standby", file: "eyes_standby.png"},
		{name: "listen_1", file: "eyes_listen_1.png"},
		{name: "listen_2", file: "eyes_listen_2.png"},
		{name: "think_1", file: "eyes_think_1.png"},
		{name: "think_2", file: "eyes_think_2.png"},
		{name: "reply_1", file: "eyes_reply_1.png"},
		{name: "reply_2", file: "eyes_reply_2.png"},
	}

	for _, frame := range frames {
		data, err := readImage(frame.file)
		if err != nil {
			return err
		}
		if _, err := client.PutTurnFrame(ctx, frame.name, data); err != nil {
			return err
		}
	}

	// TECHO5 plays the matching frame sequence automatically for each voice
	// phase. No transcript or microphone access is requested.
	pack := addonapi.TurnPack{
		Place: "above",
		Phases: map[string]addonapi.TurnPhase{
			"listening": {Frames: []string{"listen_1", "listen_2"}, FPS: 4},
			"thinking":  {Frames: []string{"think_1", "think_2"}, FPS: 2},
			"replying":  {Frames: []string{"reply_1", "reply_2"}, FPS: 5},
			"done":      {Frames: []string{"standby"}, FPS: 1, Once: true},
			"failed":    {Frames: []string{"think_1"}, FPS: 1, Once: true},
		},
	}
	if err := client.SetTurnPack(ctx, pack); err != nil {
		return err
	}

	// Keep the connection alive and drain events. The daemon sends "shutdown"
	// before stopping an add-on; the connection is then closed by TECHO5.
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

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx)
	stop()
	if err != nil {
		log.Printf("marvin-blue-eyes: %v", err)
		os.Exit(1)
	}
}
