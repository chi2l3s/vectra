package engine

type Result struct {
	Directory string `json:"directory"`

	Manifest string `json:"manifest"`

	Metadata string `json:"metadata"`

	ThumbnailIndex string `json:"thumbnail_index"`

	CleanupWarning string `json:"cleanup_warning,omitempty"`
}
