// cleanup: Bug hunt: swallowed errors (one possible solution)

package cleanup

import "errors"

type Store interface {
	Open() (File, error)
}

type File interface {
	Write(line string) error
	Close() error
}

// Save writes all lines to a new file and closes it.
func Save(s Store, lines []string) (err error) {
	f, err := s.Open()
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, f.Close()) }()

	for _, line := range lines {
		if err := f.Write(line); err != nil {
			return err
		}
	}
	return nil
}
