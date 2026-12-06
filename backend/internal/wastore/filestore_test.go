package wastore

import (
	"context"
	"testing"

	"go.mau.fi/whatsmeow/types"
	waLog "go.mau.fi/whatsmeow/util/log"
)

func TestFileStoreRoundTripAndSignalStores(t *testing.T) {
	dir := t.TempDir()
	ctx := context.Background()

	fs := New(dir)
	dev, isNew, err := fs.LoadOrCreateDevice(waLog.Noop)
	if err != nil {
		t.Fatalf("LoadOrCreateDevice failed: %v", err)
	}
	if !isNew {
		t.Fatal("expected new device")
	}

	jid := types.JID{User: "100001", Device: 2, Server: types.MessengerServer}
	dev.ID = &jid
	if err := dev.Save(ctx); err != nil {
		t.Fatalf("dev.Save failed: %v", err)
	}

	// Identity store
	var key [32]byte
	key[0] = 0xAA
	trusted, err := dev.Identities.IsTrustedIdentity(ctx, "peer:1", key)
	if err != nil || !trusted {
		t.Fatalf("expected TOFU trusted identity, got trusted=%v err=%v", trusted, err)
	}
	if err := dev.Identities.PutIdentity(ctx, "peer:1", key); err != nil {
		t.Fatalf("PutIdentity failed: %v", err)
	}
	var other [32]byte
	other[0] = 0xBB
	trusted, _ = dev.Identities.IsTrustedIdentity(ctx, "peer:1", other)
	if trusted {
		t.Fatal("expected mismatching identity to be untrusted")
	}

	// Session + SenderKey + PreKey stores
	if err := dev.Sessions.PutSession(ctx, "peer:1", []byte("sessdata")); err != nil {
		t.Fatalf("PutSession failed: %v", err)
	}
	if err := dev.SenderKeys.PutSenderKey(ctx, "grp", "usr", []byte("skey")); err != nil {
		t.Fatalf("PutSenderKey failed: %v", err)
	}
	pks, err := dev.PreKeys.GetOrGenPreKeys(ctx, 3)
	if err != nil || len(pks) != 3 {
		t.Fatalf("GetOrGenPreKeys failed: len=%d err=%v", len(pks), err)
	}
	if err := dev.PreKeys.MarkPreKeysAsUploaded(ctx, pks[1].KeyID); err != nil {
		t.Fatalf("MarkPreKeysAsUploaded failed: %v", err)
	}

	// Reload from disk in fresh instance
	fs2 := New(dir)
	dev2, isNew2, err := fs2.LoadOrCreateDevice(waLog.Noop)
	if err != nil {
		t.Fatalf("reload failed: %v", err)
	}
	if isNew2 || dev2.GetJID() != jid {
		t.Fatalf("unexpected reloaded device: isNew=%v jid=%v", isNew2, dev2.GetJID())
	}
	sess, err := dev2.Sessions.GetSession(ctx, "peer:1")
	if err != nil || string(sess) != "sessdata" {
		t.Fatalf("session reload mismatch: %q err=%v", sess, err)
	}
	sk, err := dev2.SenderKeys.GetSenderKey(ctx, "grp", "usr")
	if err != nil || string(sk) != "skey" {
		t.Fatalf("sender key reload mismatch: %q err=%v", sk, err)
	}
	upCount, err := dev2.PreKeys.UploadedPreKeyCount(ctx)
	if err != nil || upCount != 2 {
		t.Fatalf("expected 2 uploaded prekeys, got %d err=%v", upCount, err)
	}

	if err := dev2.Delete(ctx); err != nil {
		t.Fatalf("dev2.Delete failed: %v", err)
	}
}
