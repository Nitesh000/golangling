// folder_sync: Checkpoint: your own backup tool (one possible solution)

package foldersync

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// ErrNested means that the backup would be inside the folder it backs up.
var ErrNested = errors.New("the destination is inside the source")

type Stats struct{ Copied, Skipped, Deleted int }

// Sync makes dst a copy of src, with all subfolders. dst is created if needed.
//
//   - A file is copied if it is new, or if its size or modification time
//     differs. Copies get the modification time of the original.
//   - Files in dst that are no longer in src are deleted. Empty folders may
//     stay.
//   - After an error nothing is deleted.
//   - If dst is src or a folder inside it, Sync does nothing and returns
//     ErrNested.
func Sync(src, dst string) (Stats, error) {
	var st Stats
	nested, err := inside(src, dst)
	if err != nil {
		return st, err
	}
	if nested {
		return st, ErrNested
	}

	err = filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if !d.Type().IsRegular() {
			return nil // links, devices and the like
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if old, err := os.Stat(target); err == nil && old.Size() == info.Size() && old.ModTime().Equal(info.ModTime()) {
			st.Skipped++
			return nil
		}
		if err := copyFile(p, target, info); err != nil {
			return err
		}
		st.Copied++
		return nil
	})
	if err != nil {
		return st, err // don't delete anything based on half the truth
	}

	err = filepath.WalkDir(dst, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dst, p)
		if err != nil {
			return err
		}
		_, err = os.Lstat(filepath.Join(src, rel))
		if !errors.Is(err, fs.ErrNotExist) {
			return err // nil if the original still exists
		}
		if err := os.Remove(p); err != nil {
			return err
		}
		st.Deleted++
		return nil
	})
	return st, err
}

func inside(parent, child string) (bool, error) {
	p, err := filepath.Abs(parent)
	if err != nil {
		return false, err
	}
	c, err := filepath.Abs(child)
	if err != nil {
		return false, err
	}
	rel, err := filepath.Rel(p, c)
	// On Windows there is no relative path from one drive to another.
	return err == nil && filepath.IsLocal(rel), nil
}

func copyFile(from, to string, info fs.FileInfo) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(to)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Chtimes(to, info.ModTime(), info.ModTime())
}
