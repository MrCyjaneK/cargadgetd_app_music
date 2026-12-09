package main

import (
	"strings"
	"sync"

	"github.com/cargadgetd/music/internal/player"
	"github.com/mrcyjanek/cargadgetd_sdk/cfg"
)

const (
	musicSetBackend = iota
	musicSetCover
	musicSetEnabled
	musicSetCount
)

var (
	musicSettingsMu  sync.Mutex
	musicSettingsErr string
)

func musicSettingsCount() int { return musicSetCount }

func musicSettingsLabel(i int) string {
	switch i {
	case musicSetBackend:
		return "Music"
	case musicSetCover:
		return "Cover"
	case musicSetEnabled:
		return "Enabled"
	default:
		return ""
	}
}

func musicSettingsType(i int) int {
	switch i {
	case musicSetBackend, musicSetCover:
		return 1
	case musicSetEnabled:
		return 0
	default:
		return -1
	}
}

func musicEnabled() bool {
	on, ok := cfg.OwnBool("music", "enabled")
	if !ok {
		return true
	}
	return on
}

func musicSettingsGetBool(i int) int {
	if i != musicSetEnabled || !musicEnabled() {
		return 0
	}
	return 1
}

func musicSettingsSetBool(i, v int) int {
	musicClear()
	if i != musicSetEnabled {
		return musicFail("not a bool")
	}
	if v != 0 && v != 1 {
		return musicFail("not a bool")
	}
	val := "off"
	if v == 1 {
		val = "on"
	}
	if err := cfg.OwnSet("music", "enabled", val); err != nil {
		return musicFail(err.Error())
	}
	if v == 0 {
		app.releaseLive()
	}
	return 0
}

func musicSettingsEnums(i int) string {
	switch i {
	case musicSetBackend:
		bs := player.Backends()
		parts := make([]string, len(bs))
		for n, b := range bs {
			parts[n] = b.Label
		}
		return strings.Join(parts, ",")
	case musicSetCover:
		return strings.Join(coverChoices(), ",")
	default:
		return ""
	}
}

func musicSettingsGetEnum(i int) string {
	switch i {
	case musicSetBackend:
		app.mu.Lock()
		kind := app.kind
		app.mu.Unlock()
		return player.Label(kind)
	case musicSetCover:
		return loadCover()
	default:
		return ""
	}
}

func musicSettingsSetEnum(i int, v string) int {
	musicClear()
	if musicSettingsType(i) != 1 {
		return musicFail("not an enum")
	}
	known := false
	for _, t := range strings.Split(musicSettingsEnums(i), ",") {
		if t == v {
			known = true
		}
	}
	if !known {
		return musicFail("unknown value")
	}
	switch i {
	case musicSetBackend:
		if err := app.setBackend(v); err != nil {
			return musicFail(err.Error())
		}
	case musicSetCover:
		if err := patchCover(v); err != nil {
			return musicFail(err.Error())
		}
	default:
		return musicFail("not an enum")
	}
	return 0
}

func musicClear() {
	musicSettingsMu.Lock()
	musicSettingsErr = ""
	musicSettingsMu.Unlock()
}

func musicFail(msg string) int {
	musicSettingsMu.Lock()
	musicSettingsErr = msg
	musicSettingsMu.Unlock()
	return 1
}
