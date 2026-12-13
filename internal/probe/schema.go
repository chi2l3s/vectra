package probe

type probeDocument struct {
	Format  rawFormat   `json:"format"`
	Streams []rawStream `json:"streams"`
}

type rawFormat struct {
	Name      string `json:"format_name"`
	Duration  string `json:"duration"`
	StartTime string `json:"start_time"`
	Size      string `json:"size"`
	Bitrate   string `json:"bit_rate"`
}

type rawStream struct {
	Index     int    `json:"index"`
	Type      string `json:"codec_type"`
	Codec     string `json:"codec_name"`
	Profile   string `json:"profile"`
	Bitrate   string `json:"bit_rate"`
	Duration  string `json:"duration"`
	StartTime string `json:"start_time"`
	TimeBase  string `json:"time_base"`

	Width          int    `json:"width"`
	Height         int    `json:"height"`
	AverageFPS     string `json:"avg_frame_rate"`
	NominalFPS     string `json:"r_frame_rate"`
	SAR            string `json:"sample_aspect_ratio"`
	PixelFormat    string `json:"pix_fmt"`
	ColorRange     string `json:"color_range"`
	ColorSpace     string `json:"color_space"`
	ColorTransfer  string `json:"color_transfer"`
	ColorPrimaries string `json:"color_primaries"`
	FieldOrder     string `json:"field_order"`

	SampleRate    string `json:"sample_rate"`
	Channels      int    `json:"channels"`
	ChannelLayout string `json:"channel_layout"`
	SampleFormat  string `json:"sample_fmt"`

	Tags struct {
		Language string `json:"language"`
		Title    string `json:"title"`
	} `json:"tags"`

	Disposition struct {
		Default     int `json:"default"`
		Forced      int `json:"forced"`
		AttachedPic int `json:"attached_pic"`
	} `json:"disposition"`

	SideData []struct {
		Type     string   `json:"side_data_type"`
		Rotation *float64 `json:"rotation"`
	} `json:"side_data_list"`
}
