// cleanup: Bug hunt: swallowed errors
//
// Save says "all good" even when the disk is full. Data is getting lost!
//
// YOUR TASK: find the three places where an error is swallowed. Close must
// always be called exactly once after a successful Open.
//
// Check it:  go run . check cleanup
// Stuck?     go run . hint cleanup

package cleanup

type Store interface {
	Open() (File, error)
}

type File interface {
	Write(line string) error
	Close() error
}

// Save writes all lines to a new file and closes it.
func Save(s Store, lines []string) error {
	f, err := s.Open()
	if err != nil {
		return nil
	}
	defer f.Close()

	for _, line := range lines {
		if err := f.Write(line); err != nil {
			break
		}
	}
	return err
}
