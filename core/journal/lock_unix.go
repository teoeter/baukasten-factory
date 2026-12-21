//go:build unix

package journal

import (
	"errors"
	"io/fs"
	"os"
	"syscall"
	"time"
)

// Locks says this system has a file lock that ends with its program.
const Locks = true

// lockFile opens the file and takes its lock. With wait it waits for the
// lock. Without it a lock that is taken gives errHeld.
func lockFile(path string, wait bool) (*os.File, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	how := syscall.LOCK_EX
	if !wait {
		how |= syscall.LOCK_NB
	}
	// A reader that asks whether the lock is held has it for a moment. A
	// few tries tell that moment from a run at work.
	for try := 0; ; try++ {
		err = syscall.Flock(int(file.Fd()), how)
		if err == nil {
			return file, nil
		}
		if errors.Is(err, syscall.EINTR) {
			continue
		}
		if errors.Is(err, syscall.EWOULDBLOCK) && try < 5 {
			time.Sleep(10 * time.Millisecond)
			continue
		}
		file.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, errHeld
		}
		return nil, err
	}
}

func unlock(file *os.File) {
	_ = syscall.Flock(int(file.Fd()), syscall.LOCK_UN)
}

// probe reports whether a program holds the lock. It asks for a shared lock,
// which a holder refuses and a second reader does not, and gives it back at
// once. It creates no file.
func probe(path string) bool {
	file, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) || err != nil {
		return false
	}
	defer file.Close()
	for {
		err = syscall.Flock(int(file.Fd()), syscall.LOCK_SH|syscall.LOCK_NB)
		if errors.Is(err, syscall.EINTR) {
			continue
		}
		break
	}
	if err != nil {
		return errors.Is(err, syscall.EWOULDBLOCK)
	}
	_ = syscall.Flock(int(file.Fd()), syscall.LOCK_UN)
	return false
}
