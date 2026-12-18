package exitcheck_test

import (
	"testing"

	"github.com/JustTony97/url-shortener.git/internal/analyzer/exitcheck"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestExitCheckAnalyzer(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), exitcheck.ExitCheckAnalyzer, "./...")
}
