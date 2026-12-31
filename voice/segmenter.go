package voice

import (
	"encoding/binary"
	"math"
	"sync"
)

const (
	defaultSampleRate       = 24000
	defaultSilenceThreshold = 900
	defaultSilenceSeconds   = 0.8
	defaultMaxUtterance     = 45
	defaultMinUtterance     = 0.35
)

type Segmenter struct {
	mu               sync.Mutex
	sampleRate       int
	threshold        int
	silenceThreshold int
	silenceSamples   int
	minSpeechSamples int
	maxSpeechSamples int
	onUtterance      func([]byte)
	onSpeechStart    func()
	speaking         bool
	samples          []int16
}

type SegmenterOptions struct {
	SampleRate    int
	Threshold     int
	SilenceSecond float64
	MaxSeconds    int
	MinSeconds    float64
	OnUtterance   func([]byte)
	OnSpeechStart func()
}

func NewSegmenter(opts SegmenterOptions) *Segmenter {
	sampleRate := opts.SampleRate
	if sampleRate <= 0 {
		sampleRate = defaultSampleRate
	}
	threshold := opts.Threshold
	if threshold <= 0 {
		threshold = defaultSilenceThreshold
	}
	silenceSeconds := opts.SilenceSecond
	if silenceSeconds <= 0 {
		silenceSeconds = defaultSilenceSeconds
	}
	maxSeconds := opts.MaxSeconds
	if maxSeconds <= 0 {
		maxSeconds = defaultMaxUtterance
	}
	minSeconds := opts.MinSeconds
	if minSeconds <= 0 {
		minSeconds = defaultMinUtterance
	}

	return &Segmenter{
		sampleRate:       sampleRate,
		threshold:        threshold,
		silenceThreshold: int(float64(sampleRate) * silenceSeconds),
		minSpeechSamples: int(float64(sampleRate) * minSeconds),
		maxSpeechSamples: sampleRate * maxSeconds,
		onUtterance:      opts.OnUtterance,
		onSpeechStart:    opts.OnSpeechStart,
	}
}

func (s *Segmenter) WriteSample(sample []int16) error {
	if len(sample) == 0 {
		return nil
	}
	peak := 0
	for _, value := range sample {
		abs := int(value)
		if abs < 0 {
			abs = -abs
		}
		if abs > peak {
			peak = abs
		}
	}
	active := peak >= s.threshold

	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.speaking {
		if !active {
			return nil
		}
		s.speaking = true
		s.samples = s.samples[:0]
		if s.onSpeechStart != nil {
			go s.onSpeechStart()
		}
	}

	s.samples = append(s.samples, sample...)
	if active {
		s.silenceSamples = 0
	} else {
		s.silenceSamples += len(sample)
	}

	if len(s.samples) >= s.maxSpeechSamples || s.silenceSamples >= s.silenceThreshold {
		s.flushLocked()
	}

	return nil
}

func (s *Segmenter) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.speaking && len(s.samples) >= s.minSpeechSamples {
		s.flushLocked()
	}
	s.speaking = false
	s.samples = nil

	return nil
}

func (s *Segmenter) flushLocked() {
	pcm := append([]int16(nil), s.samples...)
	s.samples = s.samples[:0]
	s.silenceSamples = 0
	s.speaking = false
	if len(pcm) < s.minSpeechSamples {
		return
	}
	if s.onUtterance != nil {
		wav := EncodeWAV(pcm, s.sampleRate)
		go s.onUtterance(wav)
	}
}

func EncodeWAV(pcm []int16, sampleRate int) []byte {
	dataLen := len(pcm) * 2
	buf := make([]byte, 44+dataLen)
	copy(buf[0:4], "RIFF")
	binary.LittleEndian.PutUint32(buf[4:8], uint32(36+dataLen))
	copy(buf[8:12], "WAVE")
	copy(buf[12:16], "fmt ")
	binary.LittleEndian.PutUint32(buf[16:20], 16)
	binary.LittleEndian.PutUint16(buf[20:22], 1)
	binary.LittleEndian.PutUint16(buf[22:24], 1)
	binary.LittleEndian.PutUint32(buf[24:28], uint32(sampleRate))
	binary.LittleEndian.PutUint32(buf[28:32], uint32(sampleRate*2))
	binary.LittleEndian.PutUint16(buf[32:34], 2)
	binary.LittleEndian.PutUint16(buf[34:36], 16)
	copy(buf[36:40], "data")
	binary.LittleEndian.PutUint32(buf[40:44], uint32(dataLen))
	for i, sample := range pcm {
		binary.LittleEndian.PutUint16(buf[44+i*2:], uint16(sample))
	}

	return buf
}

func WAVSamples(wav []byte) ([]int16, int, bool) {
	if len(wav) < 44 || string(wav[0:4]) != "RIFF" || string(wav[8:12]) != "WAVE" {
		return nil, 0, false
	}
	sampleRate := int(binary.LittleEndian.Uint32(wav[24:28]))
	dataLen := int(binary.LittleEndian.Uint32(wav[40:44]))
	if dataLen < 0 || 44+dataLen > len(wav) {
		return nil, 0, false
	}
	pcm := make([]int16, dataLen/2)
	for i := range pcm {
		pcm[i] = int16(binary.LittleEndian.Uint16(wav[44+i*2:]))
	}

	return pcm, sampleRate, true
}

func DecodePCM16LE(data []byte) []int16 {
	samples := make([]int16, len(data)/2)
	for i := range samples {
		samples[i] = int16(binary.LittleEndian.Uint16(data[i*2:]))
	}

	return samples
}

func PCMRMS(samples []int16) float64 {
	if len(samples) == 0 {
		return 0
	}
	var sum float64
	for _, sample := range samples {
		value := float64(sample)
		sum += value * value
	}

	return math.Sqrt(sum / float64(len(samples)))
}
