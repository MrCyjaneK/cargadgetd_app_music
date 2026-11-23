package main

import (
	"bytes"
	"image"
	"image/png"
)

type nowTrack struct {
	Title, Artist, Album, App string
	State, Duration, Position int
	PNG                       []byte
}

func (c *card) nowPlaying() (nowTrack, bool) {
	tr, _ := c.read()
	if !tr.Live() {
		return nowTrack{}, false
	}
	state := 1
	switch tr.Status {
	case "Playing":
		state = 2
	case "Paused":
		state = 3
	}
	return nowTrack{
		Title:    tr.Title,
		Artist:   tr.Artist,
		Album:    tr.Album,
		App:      "Music",
		State:    state,
		Duration: usToSec(tr.LengthUs),
		Position: usToSec(tr.PositionUs),
		PNG:      c.cachedCover(tr.Art),
	}, true
}

func usToSec(us int64) int {
	if us <= 0 {
		return 0
	}
	return int(us / 1_000_000)
}

func (c *card) cachedCover(src image.Image) []byte {
	c.mu.Lock()
	defer c.mu.Unlock()
	if src == nil {
		c.coverSrc = nil
		c.coverPNG = nil
		return nil
	}
	if src == c.coverSrc && c.coverPNG != nil {
		return c.coverPNG
	}
	pngBytes := encodeCover(src)
	c.coverSrc = src
	c.coverPNG = pngBytes
	return pngBytes
}

func encodeCover(src image.Image) []byte {
	if src == nil {
		return nil
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, src); err != nil {
		return nil
	}
	return buf.Bytes()
}
