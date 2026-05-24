package resp

import (
	"bufio"
	"errors"
	"io"
	"strconv"
	"strings"
)

// ParseCommand reads from the network buffer and extracts command arguments
func ParseCommand(reader *bufio.Reader) ([]string, error) {
	line, err := reader.ReadString('\n')
	if err != nil {
		return nil, err
	}

	// RESP arrays start with '*'
	if !strings.HasPrefix(line, "*") {
		return nil, errors.New("invalid protocol: expected array start '*'")
	}

	// Parse the number of elements in the array
	countStr := strings.TrimSpace(line[1:])
	count, err := strconv.Atoi(countStr)
	if err != nil {
		return nil, errors.New("invalid array length")
	}

	var args []string
	for i := 0; i < count; i++ {
		// Read the bulk string header (e.g., "$3\r\n")
		header, err := reader.ReadString('\n')
		if err != nil {
			return nil, err
		}
		if !strings.HasPrefix(header, "$") {
			return nil, errors.New("invalid protocol: expected bulk string '$'")
		}

		// Read the actual string data length
		lenStr := strings.TrimSpace(header[1:])
		strLen, err := strconv.Atoi(lenStr)
		if err != nil {
			return nil, errors.New("invalid bulk string length")
		}

		// Read the exact number of bytes for the data plus the trailing \r\n
		dataBuf := make([]byte, strLen+2)
		_, err = io.ReadFull(reader, dataBuf)
		if err != nil {
			return nil, err
		}

		// Append clean string without the trailing \r\n
		args = append(args, string(dataBuf[:strLen]))
	}

	return args, nil
}
