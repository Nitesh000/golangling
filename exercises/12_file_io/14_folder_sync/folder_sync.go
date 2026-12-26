// folder_sync: Checkpoint: your own backup tool
//
// Time to combine everything: walking through folders, copying, comparing, and
// being very careful with other people's data.
//
//	st, err := Sync("photos", "/media/usb/photos")
//	fmt.Printf("%d copied, %d unchanged, %d deleted\n", st.Copied, st.Skipped, st.Deleted)
//
// YOUR TASK: write Sync. Helper functions will keep it readable. Once it works,
// a main function with os.Args turns it into a tool you can really use.
//
// Check it:  go run . check folder_sync
// Stuck?     go run . hint folder_sync

package foldersync

import "errors"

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
	// TODO
	return Stats{}, nil
}
