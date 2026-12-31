package voice

import (
	"testing"
	"time"
)

func TestSegmenterEmitsUtteranceAfterSilence(t *testing.T) {
	started := make(chan struct{}, 1)
	utterances := make(chan []byte, 1)
	segmenter := NewSegmenter(SegmenterOptions{
		SampleRate:    1000,
		Threshold:     500,
		SilenceSecond: 0.02,
		MinSeconds:    0.001,
		OnSpeechStart: func() {
			select {
			case started <- struct{}{}:
			default:
			}
		},
		OnUtterance: func(wav []byte) {
			utterances <- wav
		},
	})

	for i := 0; i < 3; i++ {
		_ = segmenter.WriteSample([]int16{0, 0})
	}
	_ = segmenter.WriteSample([]int16{1000, 1000, 1000, 1000, 1000})
	for i := 0; i < 5; i++ {
		_ = segmenter.WriteSample([]int16{0, 0, 0, 0})
	}

	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("expected speech start callback")
	}
	var wav []byte
	select {
	case wav = <-utterances:
	case <-time.After(time.Second):
		t.Fatal("expected an utterance")
	}
	samples, sampleRate, ok := WAVSamples(wav)
	if !ok {
		t.Fatal("invalid WAV utterance")
	}
	if sampleRate != 1000 {
		t.Fatalf("sample rate = %d, want 1000", sampleRate)
	}
	if len(samples) < 5 {
		t.Fatalf("samples = %d, want at least 5", len(samples))
	}
}

func TestSegmenterIgnoresSilence(t *testing.T) {
	called := false
	segmenter := NewSegmenter(SegmenterOptions{
		SampleRate: 1000,
		OnUtterance: func([]byte) {
			called = true
		},
	})
	for i := 0; i < 20; i++ {
		_ = segmenter.WriteSample([]int16{0, 0, 0})
	}
	_ = segmenter.Close()
	if called {
		t.Fatal("silence should not emit an utterance")
	}
}
