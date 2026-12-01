package googleauth

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"strings"
)

// RunCLI prints the sign-in link and reads a pasted address or code.
func RunCLI(ctx context.Context, s *Session, in io.Reader, out io.Writer) error {
	link, err := s.AuthorizationURL()
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "Open this link, approve access, then paste the browser address or the code:\n%s\n\nPaste: ", link)
	line, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && !strings.Contains(err.Error(), "EOF") && line == "" {
		return err
	}
	if err := s.Complete(ctx, line); err != nil {
		return err
	}
	fmt.Fprintln(out, "Signed in.")
	return nil
}
