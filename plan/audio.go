package plan

type AudioRendition struct {
	SourceIndex int
	SampleRate  int
	Channels    int
	BitrateKbps int
	Language    string
	Title       string
	Default     bool
}
