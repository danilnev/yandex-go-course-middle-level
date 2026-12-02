package main

import (
	"context"
	"io"
	"os"
)

func readJSON(ctx context.Context, path string, result chan<- []byte) {
	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()

	data := make([]byte, 0)
	buf := make([]byte, 4096)

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		n, err := file.Read(buf)
		data = append(data, buf[:n]...)

		if err == io.EOF {
			break
		}
		if err != nil {
			return
		}
	}

	select {
	case result <- data:
	case <-ctx.Done():
		return
	}
}
