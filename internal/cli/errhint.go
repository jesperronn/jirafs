package cli

import (
	"fmt"
	"io"
	"regexp"
	"strings"

	"github.com/jirafs/jirafs/internal/color"
)

var backtickCmd = regexp.MustCompile("`([^`]+)`")

// printErrorWithHint prints prefix+err. When the error text has a hint after a
// blank line, the first paragraph is shown in red, followed by an empty line
// and the hint with its backticked commands in bold.
func printErrorWithHint(w io.Writer, prefix string, err error) {
	msg, hint, found := strings.Cut(err.Error(), "\n\n")
	if !found {
		fmt.Fprintf(w, "%s%s\n", prefix, msg)
		return
	}
	hint = backtickCmd.ReplaceAllStringFunc(hint, func(m string) string {
		return color.Bold(w, strings.Trim(m, "`"))
	})
	fmt.Fprintf(w, "%s%s\n\n%s\n", prefix, color.Red(w, msg), hint)
}
