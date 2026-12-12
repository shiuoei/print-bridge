package ipc

import (
	"bytes"
	"context"
	"encoding/binary"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/shiuoei/print-bridge/internal/command"
)

// framePrefix builds the 4-byte big-endian length prefix the transport uses, so
// malformed-frame tests can write exactly the bytes they mean.
func framePrefix(n uint32) []byte {
	b := make([]byte, 4)
	binary.BigEndian.PutUint32(b, n)
	return b
}

// TestFrameRoundTrip covers the only path the CLI has to the live agent: a
// length-prefixed JSON envelope must survive one write/read pair unchanged.
func TestFrameRoundTrip(t *testing.T) {
	want := command.Request{
		ProtocolVersion: 1,
		RequestID:       "req-1",
		Command:         "status",
		Name:            "Printer",
		Limit:           20,
	}
	var buf bytes.Buffer
	if err := writeFrame(&buf, want); err != nil {
		t.Fatalf("writeFrame: %v", err)
	}
	var got command.Request
	if err := readFrame(&buf, &got); err != nil {
		t.Fatalf("readFrame: %v", err)
	}
	if got.ProtocolVersion != want.ProtocolVersion || got.RequestID != want.RequestID ||
		got.Command != want.Command || got.Name != want.Name || got.Limit != want.Limit {
		t.Fatalf("round trip changed the request: got %+v, want %+v", got, want)
	}
}

// TestReadFrameRejectsInvalidLength is the guard against an unbounded allocation
// from a corrupt or hostile local client: a zero or oversized length must fail
// before any payload is read.
func TestReadFrameRejectsInvalidLength(t *testing.T) {
	tests := []struct {
		name  string
		input []byte
	}{
		{"zero length", framePrefix(0)},
		{"above max frame", framePrefix(maxFrame + 1)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var v command.Request
			if err := readFrame(bytes.NewReader(tc.input), &v); err == nil {
				t.Fatal("readFrame accepted an invalid length")
			}
		})
	}
}

// TestReadFrameRejectsTruncatedOrInvalidPayload keeps framing failures typed as
// errors rather than decoding a partial frame.
func TestReadFrameRejectsTruncatedOrInvalidPayload(t *testing.T) {
	truncated := append(framePrefix(10), []byte("{")...)
	var v command.Request
	if err := readFrame(bytes.NewReader(truncated), &v); err == nil {
		t.Fatal("readFrame accepted a truncated payload")
	}

	invalidJSON := append(framePrefix(1), []byte("{")...)
	if err := readFrame(bytes.NewReader(invalidJSON), &v); err == nil {
		t.Fatal("readFrame accepted invalid JSON")
	}
}

// TestWriteFrameRejectsOversizeAndUnencodable keeps the writer inside the frame
// limit and reports marshaling failures instead of sending a half frame.
func TestWriteFrameRejectsOversizeAndUnencodable(t *testing.T) {
	var buf bytes.Buffer
	oversize := struct {
		Payload string `json:"payload"`
	}{Payload: strings.Repeat("x", maxFrame+1)}
	if err := writeFrame(&buf, oversize); err == nil {
		t.Fatal("writeFrame accepted a payload above maxFrame")
	}

	if err := writeFrame(&buf, make(chan int)); err == nil {
		t.Fatal("writeFrame accepted a value that cannot be marshaled")
	}
}

// TestHandleServesStatusRequest exercises the request/response path over an
// in-memory connection, without touching the platform listener (the Windows
// named pipe is process-global and must not be opened by unit tests).
func TestHandleServesStatusRequest(t *testing.T) {
	server, client := net.Pipe()
	defer server.Close()
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	go handle(ctx, server, command.Service{})

	if err := client.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if err := writeFrame(client, command.Request{ProtocolVersion: 1, RequestID: "req-1", Command: "status"}); err != nil {
		t.Fatalf("writeFrame: %v", err)
	}
	var resp command.Response
	if err := readFrame(client, &resp); err != nil {
		t.Fatalf("readFrame: %v", err)
	}
	if resp.ProtocolVersion != 1 || resp.RequestID != "req-1" || resp.Status != "running" {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

// TestHandleRejectsUnsupportedProtocolVersion proves a version mismatch is
// answered with an error envelope that still echoes the request id, so the CLI
// can report the real cause instead of a transport failure.
func TestHandleRejectsUnsupportedProtocolVersion(t *testing.T) {
	server, client := net.Pipe()
	defer server.Close()
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	go handle(ctx, server, command.Service{})

	if err := client.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if err := writeFrame(client, command.Request{ProtocolVersion: 2, RequestID: "req-2", Command: "status"}); err != nil {
		t.Fatalf("writeFrame: %v", err)
	}
	var resp command.Response
	if err := readFrame(client, &resp); err != nil {
		t.Fatalf("readFrame: %v", err)
	}
	if resp.RequestID != "req-2" || resp.Error != "unsupported protocol version" {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

// TestHandleClosesOnMalformedFrame covers the silent branch: a client that sends
// an invalid frame gets no response envelope, and the connection is closed so it
// cannot hang forever waiting for one.
func TestHandleClosesOnMalformedFrame(t *testing.T) {
	server, client := net.Pipe()
	defer server.Close()
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	go handle(ctx, server, command.Service{})

	if err := client.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Write(framePrefix(0)); err != nil {
		t.Fatalf("write malformed frame: %v", err)
	}
	var resp command.Response
	if err := readFrame(client, &resp); err == nil {
		t.Fatal("a malformed frame must not produce a response")
	}
}
