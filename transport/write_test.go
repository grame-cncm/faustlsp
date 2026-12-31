package transport

import (
	"bytes"
	"fmt"
	"strings"
	"sync"
	"testing"
)

func TestConcurrentWritesPreserveFrames(t *testing.T) {
	var output bytes.Buffer
	tr := Transport{Writer: &output}
	const workers = 32
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if err := tr.Write([]byte(fmt.Sprintf("%02d", i))); err != nil {
				t.Error(err)
			}
		}()
	}
	close(start)
	wg.Wait()

	frames := strings.Split(output.String(), "Content-Length: 2\r\n\r\n")
	if len(frames) != workers+1 || frames[0] != "" {
		t.Fatalf("invalid frame stream: %q", output.String())
	}
	seen := make(map[string]bool)
	for _, payload := range frames[1:] {
		seen[payload] = true
	}
	for i := range workers {
		if !seen[fmt.Sprintf("%02d", i)] {
			t.Errorf("missing frame %02d", i)
		}
	}
}
