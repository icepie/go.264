//go:build darwin && (amd64 || arm64)

package go264

import (
	"github.com/oops1/go.264/internal/hwaccel"
	"github.com/oops1/go.264/internal/hwaccel/videotoolbox"
)

const videoToolboxBackend = "videotoolbox"

func init() {
	hwaccel.Register(hwaccel.Backend{
		Name:        videoToolboxBackend,
		ProbeEncode: openVideoToolboxEncoder,
	})
}

func openVideoToolboxEncoder(p hwaccel.EncoderParams) (hwaccel.Encoder, bool) {
	if !videotoolbox.Loaded() {
		return nil, false
	}
	num, den := p.FPSNum, p.FPSDen
	if num <= 0 || den <= 0 {
		num, den = 30, 1
	}
	encoder, err := videotoolbox.Open(videotoolbox.Config{
		Width:                p.Width,
		Height:               p.Height,
		FPSNum:               num,
		FPSDen:               den,
		GOPSize:              p.GOPSize,
		QP:                   hwaccel.ConstantQP(p.QP),
		BitrateBitsPerSecond: p.BitrateKbps * 1000,
	})
	if err != nil {
		return nil, false
	}
	return encoder, true
}
