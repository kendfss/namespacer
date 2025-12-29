/*
	 Package namespacer provides functionality to manage file names in a file system by avoiding name collisions.
	 It allows users to configure how new file names are generated and which existing files should be protected from being overwritten.

	 The core of the package is the [NameSpacer] struct, which can be configured with various options such as the format string for new file names,
	 the starting index for generating new names, the file system to check against, and a guard function to determine if an existing file should be protected.

	 For performance/space-critical applications, instantiate [NameSpacer] instances with the [New] function. The exported functions create new instances on each call.

	 Example usage:

		import "github.com/kendfss/namespacer"

		// Create a new NameSpacer with default settings
		ns := namespacer.New()

		// Get a non-colliding file path
		newPath, err := ns.Space("path/to/file")
		if err != nil {
		    // handle error
		}

		// Alternatively, use the {Must,}Space function for a simpler interface
		newPath, err := namespacer.Space("path/to/file")
		// or
		newPath := namespacer.MustSpace("path/to/file")

	 The package includes several guard functions that can be used to customize which files are protected from being overwritten.
	 For example, you can protect files based on their size or whether they exist at all.

		// Protect files that exist and have a size greater than 100 bytes
		guard := namespacer.GuardAnd(namespacer.GuardNotNil, namespacer.GuardSizeBigger(100))
		ns := namespacer.New(namespacer.WithGuard(guard))
		path, err := ns.Space("some/file/path")
		// etc...

	 The package also includes functions to validate the format string used for generating new file names.
*/
package namespacer
