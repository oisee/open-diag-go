package main

import (
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

// A capture can hold more than one connection — a GUI that reconnected after
// the trust dialog, a dropped attempt, or a tap started before the GUI. The
// logon PAI is the second client frame of the connection that answered a
// screen, never the second client frame of the file: with the file ordinal the
// template is another hello and the logon answer is shaped from the wrong
// frame, which fails on the status line instead of the screen.
func TestLogonTemplateTakesThePAIOfOneConnection(t *testing.T) {
	hello := []byte("\x00\x01hello")
	pai := []byte("\x00\x02the logon PAI of connection two")
	frames := []struct {
		dir, data string
		conn      int
	}{
		{"C->S", string(hello), 1},
		{"S->C", "\x00\x03logon screen", 1},
		{"C->S", string(hello), 2}, // a second connection starts with its own hello
		{"S->C", "\x00\x04logon screen", 2},
		{"C->S", string(pai), 2},
	}
	path := filepath.Join(t.TempDir(), "capture.jsonl")
	var b []byte
	for _, f := range frames {
		b = append(b, []byte(`{"dir":"`+f.dir+`","conn":`+itoa(f.conn)+`,"hex":"`+hex.EncodeToString([]byte(f.data))+`"}`+"\n")...)
	}
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := logonTemplate(path)
	if err != nil {
		t.Fatalf("logonTemplate: %v", err)
	}
	if string(got) != string(pai) {
		t.Fatalf("logonTemplate picked the wrong frame:\n got %q\nwant %q", got, pai)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var d []byte
	for n > 0 {
		d = append([]byte{byte('0' + n%10)}, d...)
		n /= 10
	}
	return string(d)
}
