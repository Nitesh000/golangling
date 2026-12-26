// kv_store: A database that survives crashes
//
// Capstone 2: the heart of a real database. Postgres, Redis and etcd all write
// changes to a log before they apply them.
//
// YOUR TASK: build a key-value store.
//
//	Open     opens or creates the store and restores all data. If the program
//	         crashed while writing, the half-written last record is dropped.
//	Set/Del  return only after the change was handed to the disk (File.Sync).
//	Get      reads from memory.
//	Compact  rewrites the log so that it only contains current data.
//
// Keys and values may contain anything, including line breaks. All methods may
// be called from many goroutines.
//
// Check it:  go run . check kv_store
// Stuck?     go run . hint kv_store

package kvstore

type Store struct {
	// TODO
}

func Open(path string) (*Store, error) {
	// TODO
	return &Store{}, nil
}

func (s *Store) Get(key string) (string, bool) {
	// TODO
	return "", false
}

func (s *Store) Set(key, value string) error {
	// TODO
	return nil
}

// Del removes a key. Removing a missing key is fine.
func (s *Store) Del(key string) error {
	// TODO
	return nil
}

func (s *Store) Compact() error {
	// TODO
	return nil
}

func (s *Store) Close() error {
	// TODO
	return nil
}
