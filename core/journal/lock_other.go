//go:build !unix

package journal

import "os"

// Locks says this system has a file lock that ends with its program.
const Locks = false

func lockFile(path string, wait bool) (*os.File, error) { return nil, ErrNoLocks }

func unlock(file *os.File) {}

func probe(path string) bool { return false }
