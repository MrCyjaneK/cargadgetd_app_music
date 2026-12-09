package main

import (
	"bytes"
	"image"
	"image/png"

	"golang.org/x/image/draw"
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
	edge := loadCoverEdge()
	if src == nil {
		c.coverSrc = nil
		c.coverEdge = 0
		c.coverPNG = nil
		return nil
	}
	if src == c.coverSrc && c.coverEdge == edge && c.coverPNG != nil {
		return c.coverPNG
	}
	pngBytes := encodeCover(src, edge)
	c.coverSrc = src
	c.coverEdge = edge
	c.coverPNG = pngBytes
	return pngBytes
}

func encodeCover(src image.Image, edge int) []byte {
	if src == nil {
		return nil
	}
	fitted := fitCover(src, edge)
	var buf bytes.Buffer
	if err := png.Encode(&buf, fitted); err != nil {
		return nil
	}
	return buf.Bytes()
}

func fitCover(src image.Image, edge int) image.Image {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w < 1 || h < 1 || edge < 1 || (w <= edge && h <= edge) {
		return src
	}
	nw, nh := edge, h*edge/w
	if h > w {
		nh, nw = edge, w*edge/h
	}
	if nw < 1 {
		nw = 1
	}
	if nh < 1 {
		nh = 1
	}
	dst := image.NewNRGBA(image.Rect(0, 0, nw, nh))
	draw.ApproxBiLinear.Scale(dst, dst.Bounds(), src, b, draw.Over, nil)
	return dst
}
