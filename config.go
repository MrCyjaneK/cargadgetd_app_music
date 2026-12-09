package main

import (
	"strconv"
	"strings"

	"github.com/mrcyjanek/cargadgetd_sdk/cfg"
)

const coverDefault = "512x512"

// coverChoices is the Cover setting, largest first. Each value is the
// longest edge of the album art sent to the head unit.
func coverChoices() []string {
	return []string{
		"2048x2048", "1024x1024", "512x512", "256x256",
		"128x128", "64x64", "32x32", "16x16",
	}
}

// loadBackend is plugins/music.yaml key backend. Missing means mpris.
func loadBackend() string {
	if v, ok := cfg.OwnGet("music", "backend"); ok && strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v)
	}
	return "mpris"
}

func patchBackend(kind string) error {
	return cfg.OwnSet("music", "backend", kind)
}

// loadCover is plugins/music.yaml key cover. Missing or unknown means 512x512.
func loadCover() string {
	if v, ok := cfg.OwnGet("music", "cover"); ok && coverKnown(strings.TrimSpace(v)) {
		return strings.TrimSpace(v)
	}
	return coverDefault
}

func patchCover(label string) error {
	return cfg.OwnSet("music", "cover", label)
}

func coverKnown(label string) bool {
	for _, c := range coverChoices() {
		if c == label {
			return true
		}
	}
	return false
}

// loadCoverEdge is the longest edge, in pixels, of album art sent to the head unit.
func loadCoverEdge() int {
	n, _, ok := strings.Cut(loadCover(), "x")
	if !ok {
		return 512
	}
	edge, err := strconv.Atoi(n)
	if err != nil || edge < 1 {
		return 512
	}
	return edge
}
