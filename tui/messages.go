package tui

import "pmc/internal/executor"

type requestDoneMsg struct {
	method string
	url    string
	result executor.ResultType
	err    error
}
