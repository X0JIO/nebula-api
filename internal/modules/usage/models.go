package usage

import "time"

type Totals struct {
	Upload    int64     `json:"upload"`
	Download  int64     `json:"download"`
	SampledAt time.Time `json:"sampled_at"`
}

func (t Totals) Traffic() int64 {
	return t.Upload + t.Download
}

type Daily struct {
	Date     time.Time `json:"date"`
	Upload   int64     `json:"upload"`
	Download int64     `json:"download"`
}
