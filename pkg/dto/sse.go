package dto

import (
	"encoding/json"
	"fmt"
	"io"
)

type SSE struct {
	Event string
	Data  any
	ID    string
	Retry int
}

func (s SSE) Write(w io.Writer) error {
	if s.Data == nil {
		return nil
	}
	dataRaw, err := json.Marshal(s.Data)
	if err != nil {
		return err
	}

	if s.Event != "" {
		if _, err := fmt.Fprintf(w, "event: %s\n", s.Event); err != nil {
			return err
		}
	}

	if s.ID != "" {
		if _, err := fmt.Fprintf(w, "id: %s\n", s.ID); err != nil {
			return err
		}
	}

	if s.Retry > 0 {
		if _, err := fmt.Fprintf(w, "retry: %d\n", s.Retry); err != nil {
			return err
		}
	}

	if _, err := fmt.Fprintf(w, "data: %s\n", dataRaw); err != nil {
		return err
	}

	if _, err := fmt.Fprint(w, "\n"); err != nil {
		return err
	}
	return nil
}
