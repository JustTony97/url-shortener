package main

import (
	"github.com/JustTony97/url-shortener.git/internal/analyzer/exitcheck"
	"golang.org/x/tools/go/analysis/singlechecker"
)

func main() {
	singlechecker.Main(exitcheck.ExitCheckAnalyzer)
}
