package main

import (
	_ "embed"
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/getlantern/systray"
	"github.com/ncruces/zenity"
)

//go:embed icon.ico
var iconData []byte

var (
	started bool
	paused  bool = true
)

func setupTray() {
	systray.Run(onReady, onExit)
}

func onReady() {
	systray.SetTitle("MP3 Player")
	systray.SetTooltip("Yara yara ya")
	systray.SetIcon(iconData)

	toggle := systray.AddMenuItem("Play", "")

	systray.AddSeparator()

	next := systray.AddMenuItem("Next", "Next song")
	prev := systray.AddMenuItem("Previous", "Previous song")

	systray.AddSeparator()

	vol := systray.AddMenuItem("Volume: 15", "Turn up volume")

	systray.AddSeparator()

	quit := systray.AddMenuItem("Quit", "Quit le stuff")

	go func() {
		for {
			select {
			case <-toggle.ClickedCh:
				if !started {
					Device.Exec("play")
					started = true
					paused = false
					toggle.SetTitle("Pause")
					continue
				}

				if paused {
					Device.Exec("resume")
					paused = false
					toggle.SetTitle("Pause")
				} else {
					Device.Exec("pause")
					paused = true
					toggle.SetTitle("Resume")
				}

			case <-next.ClickedCh:
				Device.Exec("next")

				started = true
				paused = false
				toggle.SetTitle("Pause")

			case <-prev.ClickedCh:
				Device.Exec("prev")

				started = true
				paused = false
				toggle.SetTitle("Pause")

			case <-vol.ClickedCh:
				strVol, err := zenity.Entry("Set the volume of the speaker: (0-30)")
				if err != nil {
					if strings.Contains(err.Error(), "dialog canceled") {
						continue
					}

					log.Println(err)
					continue
				}

				intVol, err := strconv.Atoi(strVol)
				if err != nil {
					log.Println(err)
					continue
				}

				if intVol < 0 {
					intVol = 0
				}

				if intVol > 30 {
					intVol = 30
				}

				Device.Execf("vol %d", intVol)

				vol.SetTitle(fmt.Sprintf("Volume: %d", intVol))
			case <-quit.ClickedCh:
				systray.Quit()
				return
			}
		}
	}()
}

func onExit() {
	if Device != nil {
		Device.Close()
	}
}
