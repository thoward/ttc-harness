// Package hujson turns HuJSON (JSON with comments and trailing commas) into plain JSON.
package hujson

import (
	"bytes"
	"fmt"
)

// Standardize removes // and /* */ comments and trailing commas, leaving string contents untouched.
func Standardize(in []byte) ([]byte, error) {
	var out bytes.Buffer
	n := len(in)
	for i := 0; i < n; {
		c := in[i]
		switch {
		case c == '"':
			j := i + 1
			for j < n && in[j] != '"' {
				if in[j] == '\\' {
					j++
				}
				j++
			}
			if j >= n {
				return nil, fmt.Errorf("unterminated string at byte %d", i)
			}
			out.Write(in[i : j+1])
			i = j + 1
		case c == '/' && i+1 < n && in[i+1] == '/':
			for i < n && in[i] != '\n' {
				i++
			}
		case c == '/' && i+1 < n && in[i+1] == '*':
			end := bytes.Index(in[i+2:], []byte("*/"))
			if end < 0 {
				return nil, fmt.Errorf("unterminated comment at byte %d", i)
			}
			i += end + 4
		case c == ',':
			if next := nextSignificant(in, i+1); next == '}' || next == ']' {
				i++ // trailing comma
				continue
			}
			out.WriteByte(c)
			i++
		default:
			out.WriteByte(c)
			i++
		}
	}
	return out.Bytes(), nil
}

// nextSignificant returns the next byte after i that isn't whitespace or inside a comment.
func nextSignificant(in []byte, i int) byte {
	for i < len(in) {
		switch {
		case in[i] == ' ' || in[i] == '\t' || in[i] == '\n' || in[i] == '\r':
			i++
		case in[i] == '/' && i+1 < len(in) && in[i+1] == '/':
			for i < len(in) && in[i] != '\n' {
				i++
			}
		case in[i] == '/' && i+1 < len(in) && in[i+1] == '*':
			end := bytes.Index(in[i+2:], []byte("*/"))
			if end < 0 {
				return 0
			}
			i += end + 4
		default:
			return in[i]
		}
	}
	return 0
}
