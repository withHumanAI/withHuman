package jsonrpc

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestProcessClosedInputHelper(t *testing.T) {
	if os.Getenv("WITHHUMAN_TEST_CLOSED_INPUT") != "1" {
		return
	}
	scanner := NewScanner(os.Stdin)
	if !scanner.Scan() {
		os.Exit(2)
	}
	var request Message
	if json.Unmarshal(scanner.Bytes(), &request) != nil {
		os.Exit(2)
	}
	// A response sent after closing stdin lets the parent know its next
	// write will fail, while stdout and the process remain alive.
	_ = os.Stdin.Close()
	_ = NewLineWriter(os.Stdout).WriteJSON(map[string]any{"id": request.ID, "result": map[string]any{}})
	time.Sleep(30 * time.Second)
	os.Exit(0)
}

func TestProcessReportsClosedInput(t *testing.T) {
	for _, method := range []string{"call", "notify"} {
		t.Run(method, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestProcessClosedInputHelper$")
			cmd.Env = append(os.Environ(), "WITHHUMAN_TEST_CLOSED_INPUT=1")
			process, err := StartProcess(cmd)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(process.Close)
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if _, err := process.Call(ctx, "initialize", nil); err != nil {
				t.Fatalf("initialize: %v", err)
			}
			ctx, cancelWrite := context.WithTimeout(context.Background(), time.Second)
			defer cancelWrite()
			if method == "call" {
				_, err = process.Call(ctx, "tools/list", nil)
			} else {
				err = process.Notify(ctx, "notifications/initialized", nil)
			}
			var pipeError *os.PathError
			if !errors.As(err, &pipeError) {
				t.Fatalf("%s error = %v, want the pipe write error", method, err)
			}
		})
	}
}
