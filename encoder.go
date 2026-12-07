package escpos

import (
	"errors"
	"io"
)

// Bytes encodes the document into a raw ESC/POS byte sequence.
func (d *Document) Bytes() []byte {
	var result []byte

	for _, command := range d.commands {
		result = append(result, command...)
	}

	return result
}

// WriteTo writes the encoded ESC/POS commands directly to w,
// implementing io.WriterTo without allocating an intermediate byte slice.
func (d *Document) WriteTo(w io.Writer) (int64, error) {
	if w == nil {
		return 0, errors.New("escpos: nil writer")
	}

	var total int64
	for _, cmd := range d.commands {
		n, err := w.Write(cmd)
		total += int64(n)
		if err != nil {
			return total, err
		}
	}

	return total, nil
}