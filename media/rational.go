package media

type Rational struct {
	Num int64
	Den int64
}

func (r Rational) Valid() bool {
	return r.Num > 0 && r.Den > 0
}

func (r Rational) Float64() float64 {
	if !r.Valid() {
		return 0
	}

	return float64(r.Num) / float64(r.Den)
}
