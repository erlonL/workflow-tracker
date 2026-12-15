package decisions

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

// lockWait is how long a writer waits for another one before it gives up.
const lockWait = 30 * time.Second

// lockedUpdate is the one writer of a shared file. It takes an exclusive lock
// on path+".lock", hands update the current content (nil if the file does not
// exist) and replaces the file with what update returns, through a uniquely
// named temporary file and a rename. A nil result leaves the file alone.
func lockedUpdate(path string, mode os.FileMode, update func(old []byte) ([]byte, error)) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	lock, err := os.OpenFile(path+".lock", os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	defer lock.Close()
	deadline := time.Now().Add(lockWait)
	for {
		err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			break
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) {
			return err
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("%s is locked by another process", filepath.Base(path))
		}
		time.Sleep(20 * time.Millisecond)
	}
	old, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	b, err := update(old)
	if err != nil || b == nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// encode is the one JSON encoder of the published files and of the entry hash.
func encode(v any) []byte {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	enc.Encode(v) // the values are plain structs; they always encode
	return buf.Bytes()
}

// Hash is the SHA-256 of an entry as encode writes it, without the accepted
// time, which is set at approval. The updates count.
func Hash(d Decision) string {
	d.Accepted = time.Time{}
	if d.Updates == nil {
		d.Updates = []Update{}
	}
	sum := sha256.Sum256(encode(d))
	return hex.EncodeToString(sum[:])
}

// Confirm asks the author to approve an action, showing summary. It returns
// an error if there is nobody to ask.
type Confirm func(summary string) (bool, error)

// TerminalConfirm asks on out and reads the answer from in, which must be a
// terminal. This is the approval gate: a pipe, a file or /dev/null cannot
// approve, so an agent that only runs commands cannot publish an entry.
func TerminalConfirm(in *os.File, out io.Writer) Confirm {
	return func(summary string) (bool, error) {
		if !isTerminal(in) {
			return false, errors.New("approval needs a terminal")
		}
		fmt.Fprintf(out, "%s\n\nType yes to approve: ", strings.TrimSpace(summary))
		line, err := bufio.NewReader(in).ReadString('\n')
		if err != nil && line == "" {
			return false, err
		}
		return strings.TrimSpace(line) == "yes", nil
	}
}

func isTerminal(f *os.File) bool {
	var t syscall.Termios
	_, _, e := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), syscall.TCGETS, uintptr(unsafe.Pointer(&t)))
	return e == 0
}
