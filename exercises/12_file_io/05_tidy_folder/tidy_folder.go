// tidy_folder: Tidy up the downloads folder
//
// Everybody has a folder like this: photos, invoices and songs, all in one big
// heap. Let's write the program that cleans it up.
//
//	entries, err := os.ReadDir(dir)           // what is in it?
//	path := filepath.Join(dir, "jpg", "a.jpg") // build paths, never glue strings
//
// YOUR TASK: write Tidy.
//
// Check it:  go run . check tidy_folder
// Stuck?     go run . hint tidy_folder

package tidyfolder

// Tidy moves every file in dir into a subfolder named after its extension, in
// lower case: Cat.JPG goes to jpg/Cat.JPG. Files without an extension go to
// "other". It returns how many files it moved.
//
//   - Subfolders stay as they are, and so do hidden files like .env.
//   - Nothing is ever overwritten: when jpg/cat.jpg is taken, the file becomes
//     jpg/cat-1.jpg, then jpg/cat-2.jpg, and so on.
func Tidy(dir string) (int, error) {
	// TODO
	return 0, nil
}
