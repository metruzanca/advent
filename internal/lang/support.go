package lang

import (
	"github.com/metruzanca/advent/internal/fsutil"
	"github.com/metruzanca/advent/internal/paths"
)

// EnsureSupportGitignore makes the generated .advent directory invisible to
// git without touching the user's root .gitignore.
func EnsureSupportGitignore(p paths.Paths) (bool, error) {
	return fsutil.WriteIfMissing(p.SupportGitignore(), []byte("*\n"), 0o644)
}

var ErrOldLayout = &OldLayoutError{}

type OldLayoutError struct{}

func (e *OldLayoutError) Error() string {
	return "this project uses the old visible-runtime layout; migration is not supported, please recreate the project"
}

func IsOldLayout(err error) bool {
	_, ok := err.(*OldLayoutError)
	return ok
}
