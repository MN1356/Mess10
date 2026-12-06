package client

import (
	"bytes"
	"strings"
	"testing"

	"github.com/rs/zerolog"
	waBinary "go.mau.fi/whatsmeow/binary"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
)

func TestSummarizeWANode(t *testing.T) {
	xml, binHex := summarizeWANode(nil)
	if xml != "" || binHex != nil {
		t.Fatalf("expected empty summary for nil node, got xml=%q binHex=%v", xml, binHex)
	}

	oversized := bytes.Repeat([]byte{0xab}, 600)
	node := &waBinary.Node{
		Tag: "call",
		Content: []waBinary.Node{
			{Tag: "multiway", Content: []byte{0xde, 0xad, 0xbe, 0xef}},
			{Tag: "big", Content: oversized},
		},
	}

	xml, binHex = summarizeWANode(node)
	if !strings.Contains(xml, "<call>") {
		t.Fatalf("expected xml to contain <call>, got %q", xml)
	}
	if binHex["call/multiway"] != "deadbeef" {
		t.Fatalf("expected deadbeef for call/multiway, got %q", binHex["call/multiway"])
	}
	if !strings.HasSuffix(binHex["call/big"], "...(len=600)") {
		t.Fatalf("expected truncated suffix for oversized payload, got %q", binHex["call/big"])
	}
}

func TestLogWACallEvent(t *testing.T) {
	var buf bytes.Buffer
	m := &Manager{
		logger: zerolog.New(&buf),
	}

	fbEvt := &events.FBCallEvent{
		ID:        "call-1",
		From:      types.NewJID("10001", "fb"),
		Chat:      types.NewJID("20002", "fb"),
		CallType:  "audio",
		EventType: "offer",
		Data: &waBinary.Node{
			Tag: "call",
			Content: []waBinary.Node{
				{Tag: "multiway", Content: []byte{0xde, 0xad, 0xbe, 0xef}},
			},
		},
	}
	if !m.logWACallEvent(fbEvt) {
		t.Fatal("expected FBCallEvent to be handled")
	}

	offerEvt := &events.CallOffer{
		BasicCallMeta: types.BasicCallMeta{
			CallID: "offer-1",
			From:   types.NewJID("10001", "fb"),
		},
		CallRemoteMeta: types.CallRemoteMeta{
			RemotePlatform: "android",
			RemoteVersion:  "589",
		},
	}
	if !m.logWACallEvent(offerEvt) {
		t.Fatal("expected CallOffer to be handled")
	}

	if m.logWACallEvent(&events.Receipt{}) {
		t.Fatal("expected Receipt not to be handled by call probe")
	}

	out := buf.String()
	for _, want := range []string{"WA call probe: FBCallEvent", "deadbeef", "WA call probe: CallOffer"} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected log output to contain %q, got:\n%s", want, out)
		}
	}
}

func TestWACallProbeLogger(t *testing.T) {
	var buf bytes.Buffer
	logger := newWACallProbeLogger(zerolog.New(&buf).Level(zerolog.InfoLevel))

	multiwayNode := &waBinary.Node{
		Tag: "notification",
		Attrs: waBinary.Attrs{
			"type": "fb:multiway",
			"id":   "n1",
		},
		Content: []waBinary.Node{
			{Tag: "multiway", Content: []byte{0xde, 0xad, 0xbe, 0xef}},
		},
	}

	recvLogger := logger.Sub("Recv")
	recvLogger.Debugf("%s", multiwayNode)
	recvLogger.Debugf("%s", &waBinary.Node{Tag: "presence"})
	logger.Debugf("Unhandled notification with type %s", "fb:multiway")

	out := buf.String()
	if !strings.Contains(out, "WA call probe: raw Recv node") {
		t.Fatalf("expected raw Recv node log, got:\n%s", out)
	}
	if !strings.Contains(out, "deadbeef") {
		t.Fatalf("expected deadbeef hex dump, got:\n%s", out)
	}
	if strings.Contains(out, "<presence") {
		t.Fatalf("did not expect presence node to be logged, got:\n%s", out)
	}
	if !strings.Contains(out, "WA call probe: Unhandled notification with type fb:multiway") {
		t.Fatalf("expected unhandled notification log, got:\n%s", out)
	}
}
