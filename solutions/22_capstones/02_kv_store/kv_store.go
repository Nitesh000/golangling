// kv_store: A database that survives crashes (one possible solution)

package kvstore

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"os"
	"sync"
)

type record struct {
	Key   string `json:"k"`
	Value string `json:"v,omitempty"`
	Del   bool   `json:"del,omitempty"`
}

type Store struct {
	path string

	mu   sync.RWMutex // guards all below
	log  *os.File
	data map[string]string
}

func Open(path string) (*Store, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	s := &Store{path: path, log: f, data: map[string]string{}}
	if err := s.replay(); err != nil {
		f.Close()
		return nil, err
	}
	return s, nil
}

// replay restores data from the log and cuts off an incomplete record.
func (s *Store) replay() error {
	r := bufio.NewReader(s.log)
	var good int64 // everything before this offset is intact
	for {
		line, err := r.ReadBytes('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return err
		}
		var rec record
		if err != nil || json.Unmarshal(line, &rec) != nil {
			break
		}
		s.apply(rec)
		good += int64(len(line))
	}
	if err := s.log.Truncate(good); err != nil {
		return err
	}
	_, err := s.log.Seek(good, io.SeekStart)
	return err
}

func (s *Store) apply(rec record) {
	if rec.Del {
		delete(s.data, rec.Key)
	} else {
		s.data[rec.Key] = rec.Value
	}
}

// write makes a change durable first and visible second.
func (s *Store) write(rec record) error {
	line, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.log.Write(append(line, '\n')); err != nil {
		return err
	}
	if err := s.log.Sync(); err != nil {
		return err
	}
	s.apply(rec)
	return nil
}

func (s *Store) Get(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.data[key]
	return v, ok
}

func (s *Store) Set(key, value string) error { return s.write(record{Key: key, Value: value}) }

// Del removes a key. Removing a missing key is fine.
func (s *Store) Del(key string) error { return s.write(record{Key: key, Del: true}) }

func (s *Store) Compact() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	tmp := s.path + ".tmp"
	if err := s.dump(tmp); err != nil {
		os.Remove(tmp)
		return err
	}
	// Windows can't replace a file that is still open.
	if err := s.log.Close(); err != nil {
		return err
	}
	renameErr := os.Rename(tmp, s.path)
	f, err := os.OpenFile(s.path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return errors.Join(renameErr, err)
	}
	s.log = f
	return renameErr
}

// dump writes the current data to a new file.
func (s *Store) dump(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	w := bufio.NewWriter(f)
	enc := json.NewEncoder(w) // ends every record with a line break
	for k, v := range s.data {
		if err := enc.Encode(record{Key: k, Value: v}); err != nil {
			f.Close()
			return err
		}
	}
	return errors.Join(w.Flush(), f.Sync(), f.Close())
}

func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.log.Close()
}
