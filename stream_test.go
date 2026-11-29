package gostream

import (
	"testing"
	"time"

	"github.com/edaniels/golog"
	"github.com/pion/mediadevices/pkg/prop"
	"go.viam.com/test"

	"github.com/edaniels/gostream/codec"
)

// fakeAudioEncoderFactory is an AudioEncoderFactory that never creates encoders.
type fakeAudioEncoderFactory struct{}

func (fakeAudioEncoderFactory) New(int, int, time.Duration, golog.Logger) (codec.AudioEncoder, error) {
	return nil, nil
}

func (fakeAudioEncoderFactory) MIMEType() string {
	return "audio/opus"
}

func TestInputAudioChunksReleasesLockOnLatencyMismatch(t *testing.T) {
	stream, err := NewStream(StreamConfig{AudioEncoderFactory: fakeAudioEncoderFactory{}})
	test.That(t, err, test.ShouldBeNil)

	_, err = stream.InputAudioChunks(prop.Audio{Latency: time.Millisecond})
	test.That(t, err, test.ShouldBeNil)

	_, err = stream.InputAudioChunks(prop.Audio{Latency: 2 * time.Millisecond})
	test.That(t, err, test.ShouldNotBeNil)

	readyDone := make(chan struct{})
	go func() {
		stream.StreamingReady()
		close(readyDone)
	}()
	select {
	case <-readyDone:
	case <-time.After(5 * time.Second):
		t.Log("StreamingReady blocked on a lock left held by InputAudioChunks")
		t.FailNow()
	}
}
