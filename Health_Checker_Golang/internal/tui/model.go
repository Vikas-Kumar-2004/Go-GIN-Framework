package tui

import "healtCli/internal/model"

type dashboard struct {
	results  map[string]model.Result
	history  map[string][]float64
	selected string
	stream   chan model.Result
}
