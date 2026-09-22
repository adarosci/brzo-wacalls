package media

type Codec interface {
	Encode(pcm []float32) ([]byte, error)

	Decode(frame []byte) ([]float32, error)

	FrameSize() int

	SampleRate() int

	Close()
}

type CodecOptions struct {
	Bitrate    int
	Complexity int
	FEC        bool
}

var DefaultCodecOptions = CodecOptions{Bitrate: 6000, Complexity: 5, FEC: false}

const (
	mlowSampleRate = 16000
	mlowFrameSize  = 960
)

// SampleRate and FrameSamples describe the PCM the call manager exchanges with
// its caller: FeedCapturedPCM takes it and OnPeerAudio delivers it.
//
// Exported for embedders that resample into this rate — upstream only ever
// needed them internally, because its own audio leg already ran at 16 kHz.
const (
	SampleRate   = mlowSampleRate
	FrameSamples = mlowFrameSize
)
