package runtime

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

// ---------------------------------------------------------------------------
// NtFileStreamClass
// ---------------------------------------------------------------------------

// NtFileStreamClass is the class-level object for FileStream. It responds to
// "open", "create", and "exists" selectors.
type NtFileStreamClass struct{}

// NewFileStreamClass creates a new NtFileStreamClass.
func NewFileStreamClass() *NtFileStreamClass {
	return &NtFileStreamClass{}
}

func (c *NtFileStreamClass) Send(sel string, args []Object) (Object, error) {
	switch sel {
	case "open":
		if len(args) != 1 {
			return nil, fmt.Errorf("FileStream.open expects exactly 1 argument, got %d", len(args))
		}
		path := args[0].String()
		f, err := os.Open(path)
		if err != nil {
			return nil, fmt.Errorf("FileStream.open: %w", err)
		}
		return &NtFileStream{
			file:    f,
			scanner: bufio.NewScanner(f),
		}, nil

	case "create":
		if len(args) != 1 {
			return nil, fmt.Errorf("FileStream.create expects exactly 1 argument, got %d", len(args))
		}
		path := args[0].String()
		f, err := os.Create(path)
		if err != nil {
			return nil, fmt.Errorf("FileStream.create: %w", err)
		}
		return &NtFileStream{
			file:    f,
			scanner: nil,
		}, nil

	case "exists":
		if len(args) != 1 {
			return nil, fmt.Errorf("FileStream.exists expects exactly 1 argument, got %d", len(args))
		}
		path := args[0].String()
		_, err := os.Stat(path)
		if err != nil {
			return NtFalse, nil
		}
		return NtTrue, nil

	case "toString":
		return NewString(c.String()), nil

	default:
		return nil, fmt.Errorf("FileStream class does not understand %q", sel)
	}
}

func (c *NtFileStreamClass) Class() *NtClass { return nil }

func (c *NtFileStreamClass) String() string { return "FileStream" }

// ---------------------------------------------------------------------------
// NtFileStream
// ---------------------------------------------------------------------------

// NtFileStream is an instance wrapping an open *os.File. When opened for
// reading, the scanner field is non-nil and supports line-by-line reads.
type NtFileStream struct {
	file    *os.File
	scanner *bufio.Scanner
}

func (s *NtFileStream) Send(sel string, args []Object) (Object, error) {
	switch sel {
	case "contents":
		buf := make([]byte, 4096)
		var data []byte
		var offset int64
		for {
			n, err := s.file.ReadAt(buf, offset)
			if n > 0 {
				data = append(data, buf[:n]...)
				offset += int64(n)
			}
			if err == nil {
				continue
			}
			if err == io.EOF {
				break
			}
			return nil, fmt.Errorf("FileStream.contents: %w", err)
		}
		return NewString(string(data)), nil

	case "nextLine":
		if s.scanner == nil {
			return nil, fmt.Errorf("FileStream.nextLine: file not opened for reading")
		}
		if s.scanner.Scan() {
			return NewString(s.scanner.Text()), nil
		}
		if err := s.scanner.Err(); err != nil {
			return nil, fmt.Errorf("FileStream.nextLine: %w", err)
		}
		return NtNilValue, nil

	case "write":
		if len(args) != 1 {
			return nil, fmt.Errorf("FileStream.write expects exactly 1 argument, got %d", len(args))
		}
		_, err := s.file.WriteString(args[0].String())
		if err != nil {
			return nil, fmt.Errorf("FileStream.write: %w", err)
		}
		return NtNilValue, nil

	case "writeLine":
		if len(args) != 1 {
			return nil, fmt.Errorf("FileStream.writeLine expects exactly 1 argument, got %d", len(args))
		}
		_, err := s.file.WriteString(args[0].String() + "\n")
		if err != nil {
			return nil, fmt.Errorf("FileStream.writeLine: %w", err)
		}
		return NtNilValue, nil

	case "close":
		err := s.file.Close()
		if err != nil {
			return nil, fmt.Errorf("FileStream.close: %w", err)
		}
		return NtNilValue, nil

	case "toString":
		return NewString(s.String()), nil

	default:
		return nil, fmt.Errorf("FileStream does not understand %q", sel)
	}
}

func (s *NtFileStream) Class() *NtClass { return nil }

func (s *NtFileStream) String() string {
	return fmt.Sprintf("<FileStream: %s>", s.file.Name())
}

// Path returns the file path of this stream.
func (s *NtFileStream) Path() string {
	return s.file.Name()
}

// Mode returns "read" if the stream was opened for reading, "write" otherwise.
func (s *NtFileStream) Mode() string {
	if s.scanner != nil {
		return "read"
	}
	return "write"
}

// Offset returns the current file offset, or -1 if the offset cannot be determined.
func (s *NtFileStream) Offset() int64 {
	off, err := s.file.Seek(0, 1) // io.SeekCurrent
	if err != nil {
		return -1
	}
	return off
}
