package runner

import (
	"bytes"
	"fmt"
	"io"
	"strings"

	"github.com/metruzanca/advent/internal/lang"
	"github.com/metruzanca/advent/internal/ui"
)

// answerStream forwards a solution's stdout as it is produced while holding
// back the most recent non-empty line. That line is the part's answer, so it is
// dropped when the stream closes and the runner prints it in the usual
// "part N: answer" form instead. Holding it back is what keeps program logs
// visible without duplicating the answer.
type answerStream struct {
	dst     io.Writer
	prefix  string
	partial []byte
	pending []byte
}

func newAnswerStream(u *ui.UI, dst io.Writer) *answerStream {
	if dst == nil {
		dst = io.Discard
	}
	return &answerStream{dst: dst, prefix: logPrefix(u)}
}

func (s *answerStream) Write(p []byte) (int, error) {
	s.partial = append(s.partial, p...)
	for {
		i := bytes.IndexByte(s.partial, '\n')
		if i < 0 {
			break
		}
		line := string(s.partial[:i])
		s.partial = s.partial[i+1:]
		if err := s.emit(line); err != nil {
			return len(p), err
		}
	}
	return len(p), nil
}

// Close drops the final line, which is the answer, after flushing any log line
// that was still waiting behind it.
func (s *answerStream) Close() error {
	if len(bytes.TrimSpace(s.partial)) > 0 && s.pending != nil {
		return s.writeLine(string(s.pending))
	}
	s.pending = nil
	s.partial = nil
	return nil
}

// Flush forwards every line, including the one held back as the answer. A part
// that failed has no answer, so its last line is worth showing.
func (s *answerStream) Flush() error {
	if s.pending != nil {
		if err := s.writeLine(string(s.pending)); err != nil {
			return err
		}
		s.pending = nil
	}
	if partial := strings.TrimSuffix(string(s.partial), "\r"); strings.TrimSpace(partial) != "" {
		s.partial = nil
		return s.writeLine(partial)
	}
	s.partial = nil
	return nil
}

func (s *answerStream) emit(line string) error {
	line = strings.TrimSuffix(line, "\r")
	if line == "" {
		return nil
	}
	if s.pending != nil {
		if err := s.writeLine(string(s.pending)); err != nil {
			return err
		}
	}
	s.pending = []byte(line)
	return nil
}

func (s *answerStream) writeLine(line string) error {
	_, err := fmt.Fprintf(s.dst, "%s%s\n", s.prefix, line)
	return err
}

// stderrStream forwards a solution's stderr as it is produced, dropping
// ADVENT_TIMING markers so they never reach the screen. The markers are still
// parsed from the captured stream for --time. A "todo" placeholder diagnostic
// is swallowed so the runner can show a pending part instead of a crash.
type stderrStream struct {
	dst       io.Writer
	prefix    string
	partial   []byte
	wrote     bool
	todo      bool
	suppress  bool
	buffering bool
	buffer    []string
}

// tracebackStart begins Python's exception output. The useful "not
// implemented" line is last, so the block has to be held back until it is
// classified.
const tracebackStart = "Traceback (most recent call last):"

func newStderrStream(u *ui.UI, dst io.Writer) *stderrStream {
	if dst == nil {
		dst = io.Discard
	}
	return &stderrStream{dst: dst, prefix: logPrefix(u)}
}

func (s *stderrStream) Write(p []byte) (int, error) {
	s.partial = append(s.partial, p...)
	for {
		i := bytes.IndexByte(s.partial, '\n')
		if i < 0 {
			break
		}
		line := string(s.partial[:i])
		s.partial = s.partial[i+1:]
		if err := s.emit(line); err != nil {
			return len(p), err
		}
	}
	return len(p), nil
}

// Close flushes a final line that arrived without a newline, then releases a
// buffered traceback that turned out not to be a todo.
func (s *stderrStream) Close() error {
	if len(s.partial) > 0 {
		line := string(s.partial)
		s.partial = nil
		if err := s.emit(line); err != nil {
			return err
		}
	}
	if len(s.buffer) > 0 && !s.suppress {
		if err := s.writeLines(s.buffer); err != nil {
			return err
		}
	}
	s.buffer = nil
	return nil
}

// Wrote reports whether any line was shown to the user.
func (s *stderrStream) Wrote() bool { return s.wrote }

// Todo reports whether the stream recognized a not-implemented placeholder.
func (s *stderrStream) Todo() bool { return s.todo }

func (s *stderrStream) emit(line string) error {
	line = strings.TrimSuffix(line, "\r")
	if strings.TrimSpace(line) == "" || lang.IsTimingMarker(line) {
		return nil
	}
	if s.suppress {
		return nil
	}
	if lang.IsTodoOutput(line) {
		s.todo = true
		s.suppress = true
		s.buffer = nil
		return nil
	}
	if s.buffering {
		s.buffer = append(s.buffer, line)
		return nil
	}
	if strings.HasPrefix(strings.TrimSpace(line), tracebackStart) {
		s.buffering = true
		s.buffer = append(s.buffer, line)
		return nil
	}
	return s.writeLines([]string{line})
}

func (s *stderrStream) writeLines(lines []string) error {
	for _, line := range lines {
		if _, err := fmt.Fprintf(s.dst, "%s%s\n", s.prefix, line); err != nil {
			return err
		}
		s.wrote = true
	}
	return nil
}

// logPrefix marks forwarded program output so it cannot be confused with the
// runner's own lines.
func logPrefix(u *ui.UI) string {
	if u == nil {
		return "  │ "
	}
	return "  " + u.StyleOut(ui.Dim, "│") + " "
}
