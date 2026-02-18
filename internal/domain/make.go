package domain

type Target struct {
	Name        string
	Description string
	Source      string
	IsPhony     bool
}

type ListOptions struct {
	Dir      string
	Makefile string
	MakeBin  string
}

type RunOptions struct {
	Dir      string
	Makefile string
	MakeBin  string
	Target   string
	DryRun   bool
	OnOutput OutputHandler
}

type OutputStream string

const (
	OutputStreamStdout OutputStream = "stdout"
	OutputStreamStderr OutputStream = "stderr"
)

type OutputHandler func(stream OutputStream, line string)

type RunResult struct {
	ExitCode int
	Output   string
}
