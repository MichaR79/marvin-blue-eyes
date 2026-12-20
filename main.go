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

	// Keep the existing home face unchanged: the user's chosen standby eyes
	// remain exactly as they are today.
	standby, err := readImage("eyes_standby.png")
	if err != nil {
		return err
	}
	if _, err := client.PutImage(ctx, "eyes_standby", standby); err != nil {
		return err
	}
	face := addonapi.Canvas("eyes_standby", "")
	if err := client.SetScene(ctx, "page", face); err != nil {
		return err
	}
	log.Printf("home face ready")

	// Upload the frames used by the voice-turn animation.
	frames := []frameFile{
		{name: "standby", file: "eyes_standby.png"},
		{name: "listen_1", file: "eyes_listen_1.png"},
		{name: "listen_2", file: "eyes_listen_2.png"},
		{name: "listen_3", file: "eyes_listen_3.png"},
		{name: "listen_4", file: "eyes_listen_4.png"},
		{name: "think_1", file: "eyes_think_1.png"},
		{name: "think_2", file: "eyes_think_2.png"},
		{name: "think_3", file: "eyes_think_3.png"},
		{name: "think_4", file: "eyes_think_4.png"},
		{name: "reply_1", file: "eyes_reply_1.png"},
		{name: "reply_2", file: "eyes_reply_2.png"},
		{name: "reply_3", file: "eyes_reply_3.png"},
		{name: "reply_4", file: "eyes_reply_4.png"},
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

	// turn2 uses the whole Spot face for the pictures instead of the narrow
	// room above the voice words. It also suppresses those words, leaving only
	// Marvin's eyes on the black background. The Spot supports turn2 from
	// spot-v1.4.65; this project targets v1.4.83 and later.
	pack := addonapi.TurnPack{
		Place: "above",
		Over:  "page",
		At: &addonapi.TurnAt{
			X:    0.5,
			Y:    0.5,
			Size: 1.0,
		},
		Words: &addonapi.TurnWords{None: true},
		Phases: map[string]addonapi.TurnPhase{
			"listening": {Frames: []string{"listen_1", "listen_2", "listen_3", "listen_4"}, FPS: 8},
			"thinking":  {Frames: []string{"think_1", "think_2", "think_3", "think_4"}, FPS: 5},
			"replying":  {Frames: []string{"reply_1", "reply_2", "reply_3", "reply_4"}, FPS: 9},
			"done":      {Frames: []string{"standby"}, FPS: 1, Once: true},
			"failed":    {Frames: []string{"standby"}, FPS: 1, Once: true},
		},
	}
	if err := client.SetTurnPack(ctx, pack); err != nil {
		return err
	}
	log.Printf("turn pack ready: page overlay, full size, listening 8 fps, thinking 5 fps, replying 9 fps")

	// Keep the connection alive and drain events. Frames and the pack live in
	// RAM only and are sent again whenever this process reconnects.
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
