package model

type Member struct {
	ID       string      `json:"id"`
	Parent   *Member     `json:"-"`
	Children []*Member   `json:"children"`
}
