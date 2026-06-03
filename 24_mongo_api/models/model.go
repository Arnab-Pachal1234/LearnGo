package model

type Netflix struct {
	Movie   string `json:"movie,omitempty"`
	Watched bool   `json:"watched,omitempty"`
}
