package process

type tailBuffer struct {
	data  []byte
	limit int
}

func (b *tailBuffer) Write(p []byte) (int, error) {
	n := len(p)

	if b.limit <= 0 {
		return n, nil
	}

	if n >= b.limit {
		b.data = append(b.data[:0], p[n-b.limit:]...)
		return n, nil
	}

	if overflow := len(b.data) + n - b.limit; overflow > 0 {
		copy(b.data, b.data[overflow:])
		b.data = b.data[:len(b.data)-overflow]
	}

	b.data = append(b.data, p...)

	return n, nil
}

func (b *tailBuffer) String() string {
	return string(b.data)
}
