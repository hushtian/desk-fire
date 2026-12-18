package main

import (
	"encoding/binary"
	"math"
	"math/rand"
	"unsafe"
)

var liveSound []byte

func playMem(wav []byte) {
	if len(wav) < 44 {
		return
	}
	liveSound = wav
	procPlaySoundW.Call(
		uintptr(unsafe.Pointer(&liveSound[0])),
		0,
		sndAsync|sndMemory|sndNoDefault,
	)
}

func buildWAV(samples []int16, rate int) []byte {
	dataBytes := len(samples) * 2
	buf := make([]byte, 44+dataBytes)
	copy(buf[0:], "RIFF")
	binary.LittleEndian.PutUint32(buf[4:], uint32(36+dataBytes))
	copy(buf[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(buf[16:], 16)
	binary.LittleEndian.PutUint16(buf[20:], 1)
	binary.LittleEndian.PutUint16(buf[22:], 1)
	binary.LittleEndian.PutUint32(buf[24:], uint32(rate))
	binary.LittleEndian.PutUint32(buf[28:], uint32(rate*2))
	binary.LittleEndian.PutUint16(buf[32:], 2)
	binary.LittleEndian.PutUint16(buf[34:], 16)
	copy(buf[36:], "data")
	binary.LittleEndian.PutUint32(buf[40:], uint32(dataBytes))
	for i, s := range samples {
		binary.LittleEndian.PutUint16(buf[44+i*2:], uint16(s))
	}
	return buf
}

func synthWaka() []byte {
	const rate = 22050
	secs := 0.085
	n := int(secs * float64(rate))
	s := make([]int16, n)
	for i := 0; i < n; i++ {
		t := float64(i) / rate
		env := math.Sin(math.Pi * t / 0.085)
		freq := 280 + 460*(t/0.085)
		s[i] = int16(math.Sin(2*math.Pi*freq*t) * env * 7800)
	}
	return buildWAV(s, rate)
}

func synthBoom() []byte {
	const rate = 22050
	secs := 0.55
	n := int(secs * float64(rate))
	s := make([]int16, n)
	rng := rand.New(rand.NewSource(7))
	for i := 0; i < n; i++ {
		t := float64(i) / rate
		env := math.Exp(-3.2 * t)
		noise := (rng.Float64()*2 - 1) * 14000 * env
		thump := math.Sin(2*math.Pi*(90-70*t)*t) * 12000 * math.Exp(-6*t)
		v := noise + thump
		if v > 32000 {
			v = 32000
		}
		if v < -32000 {
			v = -32000
		}
		s[i] = int16(v)
	}
	return buildWAV(s, rate)
}

var (
	wakaWAV = synthWaka()
	boomWAV = synthBoom()
)

func playWaka() { playMem(wakaWAV) }
func playBoom() { playMem(boomWAV) }
