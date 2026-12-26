package cleanup

import (
	"errors"
	"testing"
)

type disk struct {
	openErr, writeErr, closeErr error
	closed                      int
	lines                       []string
}

func (d *disk) Open() (File, error) {
	if d.openErr != nil {
		return nil, d.openErr
	}
	return d, nil
}
func (d *disk) Write(l string) error {
	if d.writeErr != nil {
		return d.writeErr
	}
	d.lines = append(d.lines, l)
	return nil
}
func (d *disk) Close() error { d.closed++; return d.closeErr }

var errDisk = errors.New("disk error")

func TestSave(t *testing.T) {
	d := &disk{}
	if err := Save(d, []string{"a", "b"}); err != nil || len(d.lines) != 2 || d.closed != 1 {
		t.Errorf("healthy disk: err = %v, lines = %d, closed %d times, want nil, 2, 1", err, len(d.lines), d.closed)
	}
}

func TestOpenFails(t *testing.T) {
	if err := Save(&disk{openErr: errDisk}, nil); !errors.Is(err, errDisk) {
		t.Errorf("Open failed, but Save returned %v", err)
	}
}

func TestWriteFails(t *testing.T) {
	d := &disk{writeErr: errDisk}
	if err := Save(d, []string{"a"}); !errors.Is(err, errDisk) {
		t.Errorf("Write failed, but Save returned %v", err)
	}
	if d.closed != 1 {
		t.Errorf("file closed %d times, want 1", d.closed)
	}
}

func TestCloseFails(t *testing.T) {
	if err := Save(&disk{closeErr: errDisk}, []string{"a"}); !errors.Is(err, errDisk) {
		t.Errorf("Close failed, but Save returned %v", err)
	}
}
