package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"messenger-bb10/backend/internal/client"
)

type fakeService struct {
	mu       sync.Mutex
	status   client.Status
	threads  []client.Thread
	messages map[int64][]client.Message
	events   []client.Event
	seq      uint64
	notify   chan struct{}
}

func newFakeService() *fakeService {
	return &fakeService{
		status:   client.Status{OK: true},
		messages: make(map[int64][]client.Message),
		notify:   make(chan struct{}),
	}
}

func (f *fakeService) Status() client.Status {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.status
}

func (f *fakeService) Login(_ context.Context, xs, cUser, datr string) (*client.Status, error) {
	if xs == "" || cUser == "" || datr == "" {
		return nil, client.ErrBadInput
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.status = client.Status{OK: true, LoggedIn: true, Connected: true, E2EEConnected: true, UserID: cUser, Name: "Alice"}
	f.threads = []client.Thread{
		{ID: 42, Name: "Bob", Snippet: "hi", LastActivityMs: 1000},
		{ID: 999, Name: "Secret", Snippet: "e2ee", LastActivityMs: 900, Encrypted: true},
	}
	f.messages[42] = []client.Message{{ID: "m1", ThreadID: 42, SenderID: 99, SenderName: "Bob", Text: "hi", TimestampMs: 1000}}
	f.messages[999] = []client.Message{}
	st := f.status
	return &st, nil
}

func (f *fakeService) LoginRaw(ctx context.Context, raw string) (*client.Status, error) {
	parsed := client.ParseCookieBundle(raw)
	return f.Login(ctx, parsed["xs"], parsed["c_user"], parsed["datr"])
}

func (f *fakeService) StartNativeLogin(_ context.Context, _ string) (*client.NativeLoginStep, error) {
	return &client.NativeLoginStep{
		Type:         "user_input",
		StepID:       "credentials",
		Instructions: "Enter your Facebook credentials",
		Fields: []client.NativeLoginField{
			{ID: "username", Name: "Email or phone", Type: "username"},
			{ID: "password", Name: "Password", Type: "password"},
		},
	}, nil
}

func (f *fakeService) SubmitNativeLogin(_ context.Context, inputs map[string]string, _ string) (*client.NativeLoginStep, error) {
	if inputs["code"] == "123456" {
		f.mu.Lock()
		f.status = client.Status{OK: true, LoggedIn: true, Connected: true, UserID: "1", Name: "Alice"}
		st := f.status
		f.mu.Unlock()
		return &client.NativeLoginStep{Completed: true, Type: "complete", Status: &st}, nil
	}
	return &client.NativeLoginStep{
		Type:         "user_input",
		StepID:       "2fa",
		Instructions: "Enter 2FA code",
		CanCancel:    true,
		Fields: []client.NativeLoginField{
			{ID: "code", Name: "6-digit code", Type: "2fa_code"},
		},
	}, nil
}

func (f *fakeService) CancelNativeLogin(_ context.Context) (*client.NativeLoginStep, error) {
	return &client.NativeLoginStep{Type: "user_input", StepID: "credentials"}, nil
}

func (f *fakeService) Logout() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.status = client.Status{OK: true}
	f.threads = nil
	f.messages = make(map[int64][]client.Message)
	return nil
}

func (f *fakeService) Threads() ([]client.Thread, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.status.LoggedIn {
		return nil, client.ErrNotLoggedIn
	}
	return f.threads, nil
}

func (f *fakeService) LoadMoreThreads(_ context.Context) ([]client.Thread, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.status.LoggedIn {
		return nil, client.ErrNotLoggedIn
	}
	f.threads = append(f.threads, client.Thread{ID: 43, Name: "Older", LastActivityMs: 500})
	return f.threads, nil
}

func (f *fakeService) Messages(_ context.Context, threadID int64) ([]client.Message, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.status.LoggedIn {
		return nil, false, client.ErrNotLoggedIn
	}
	msgs, ok := f.messages[threadID]
	if !ok {
		return nil, false, client.ErrThreadNotFound
	}
	return msgs, true, nil
}

func (f *fakeService) LoadHistory(_ context.Context, threadID int64) ([]client.Message, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.status.LoggedIn {
		return nil, false, client.ErrNotLoggedIn
	}
	older := client.Message{ID: "m0", ThreadID: threadID, SenderID: 99, SenderName: "Bob", Text: "older", TimestampMs: 500}
	f.messages[threadID] = append([]client.Message{older}, f.messages[threadID]...)
	return f.messages[threadID], false, nil
}

func (f *fakeService) Send(_ context.Context, threadID int64, text, replyToID string) (*client.Message, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.status.LoggedIn {
		return nil, client.ErrNotLoggedIn
	}
	if text == "" {
		return nil, client.ErrBadInput
	}
	msg := client.Message{ID: "m2", ThreadID: threadID, SenderID: 1, SenderName: "Alice", Text: text, ReplyToID: replyToID, TimestampMs: 2000, IsSelf: true}
	f.messages[threadID] = append(f.messages[threadID], msg)
	return &msg, nil
}

func (f *fakeService) SendMediaWithOptions(_ context.Context, threadID int64, filePath string, isVoice bool, _ int) (*client.Message, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.status.LoggedIn {
		return nil, client.ErrNotLoggedIn
	}
	if filePath == "" {
		return nil, client.ErrBadInput
	}
	msg := client.Message{ID: "m-media", ThreadID: threadID, SenderID: 1, SenderName: "Alice", TimestampMs: 2500, IsSelf: true}
	if isVoice {
		msg.Kind = "file"
		msg.FileName = "voice_note.ogg"
		msg.FileMime = "audio/ogg"
	} else {
		msg.ImagePath = filePath
	}
	f.messages[threadID] = append(f.messages[threadID], msg)
	return &msg, nil
}

func (f *fakeService) MarkRead(_ context.Context, threadID int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.status.LoggedIn {
		return client.ErrNotLoggedIn
	}
	for i := range f.threads {
		if f.threads[i].ID == threadID {
			f.threads[i].UnreadCount = 0
			return nil
		}
	}
	return client.ErrThreadNotFound
}

func (f *fakeService) React(_ context.Context, threadID int64, messageID, emoji string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.status.LoggedIn {
		return client.ErrNotLoggedIn
	}
	if messageID == "" {
		return client.ErrBadInput
	}
	msgs, ok := f.messages[threadID]
	if !ok {
		return client.ErrThreadNotFound
	}
	for i := range msgs {
		if msgs[i].ID == messageID {
			if msgs[i].Reactions == nil {
				msgs[i].Reactions = make(map[string]string)
			}
			if emoji == "" || msgs[i].Reactions["1"] == emoji {
				delete(msgs[i].Reactions, "1")
			} else {
				msgs[i].Reactions["1"] = emoji
			}
			return nil
		}
	}
	return client.ErrBadInput
}

func (f *fakeService) VotePoll(_ context.Context, threadID, pollID int64, _ []int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.status.LoggedIn {
		return client.ErrNotLoggedIn
	}
	if pollID <= 0 {
		return client.ErrBadInput
	}
	if _, ok := f.messages[threadID]; !ok {
		return client.ErrThreadNotFound
	}
	return nil
}

func (f *fakeService) EditMessage(_ context.Context, threadID int64, messageID, newText string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.status.LoggedIn {
		return client.ErrNotLoggedIn
	}
	if messageID == "" || strings.TrimSpace(newText) == "" {
		return client.ErrBadInput
	}
	if _, ok := f.messages[threadID]; !ok {
		return client.ErrThreadNotFound
	}
	return nil
}

func (f *fakeService) ForwardMessage(_ context.Context, fromThreadID int64, messageID string, toThreadID int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.status.LoggedIn {
		return client.ErrNotLoggedIn
	}
	if messageID == "" || toThreadID <= 0 {
		return client.ErrBadInput
	}
	if _, ok := f.messages[fromThreadID]; !ok {
		return client.ErrThreadNotFound
	}
	return nil
}

func (f *fakeService) SearchContacts(_ context.Context, query string) ([]client.ContactView, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.status.LoggedIn {
		return nil, client.ErrNotLoggedIn
	}
	return []client.ContactView{{ID: 77, Name: "Alice " + strings.TrimSpace(query)}}, nil
}

func (f *fakeService) Unsend(_ context.Context, threadID int64, messageID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.status.LoggedIn {
		return client.ErrNotLoggedIn
	}
	if messageID == "" {
		return client.ErrBadInput
	}
	msgs, ok := f.messages[threadID]
	if !ok {
		return client.ErrThreadNotFound
	}
	for i := range msgs {
		if msgs[i].ID == messageID {
			msgs[i].Text = "Message unsent"
			msgs[i].Kind = "unsent"
			return nil
		}
	}
	return client.ErrBadInput
}

func (f *fakeService) SetTyping(_ context.Context, threadID int64, _ bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.status.LoggedIn {
		return client.ErrNotLoggedIn
	}
	if _, ok := f.messages[threadID]; !ok {
		return client.ErrThreadNotFound
	}
	return nil
}

func (f *fakeService) ReconnectE2EE() {}
func (f *fakeService) RestoreHistoryPIN(_ context.Context, pin string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.status.LoggedIn {
		return client.ErrNotLoggedIn
	}
	if len(pin) != 6 {
		return client.ErrBadInput
	}
	f.status.HistoryEnrolled = true
	f.status.HistoryStatus = "enrolled"
	return nil
}
func (f *fakeService) StartCall(_ context.Context, threadID int64, callType string) (*client.CallEvent, error) {
	if callType != "video" {
		callType = "voice"
	}
	return &client.CallEvent{State: "calling", Direction: "outgoing", CallType: callType, CallerID: "42"}, nil
}
func (f *fakeService) AcceptCall(_ context.Context) (*client.CallEvent, error) {
	return &client.CallEvent{State: "connected", CallType: "voice"}, nil
}
func (f *fakeService) HangupCall(_ context.Context) error { return nil }
func (f *fakeService) SetCallMediaState(_ context.Context, _, _ *bool) error {
	return nil
}
func (f *fakeService) StreamCallAudioRx(_ context.Context, _ io.Writer, _ func()) error {
	return nil
}
func (f *fakeService) StreamCallVideoRx(_ context.Context, _ io.Writer, _ func()) error {
	return nil
}
func (f *fakeService) WriteCallAudioTx(_ context.Context, _ io.Reader) error {
	return nil
}
func (f *fakeService) WriteCallVideoTx(_ context.Context, _ io.Reader) error {
	return nil
}
func (f *fakeService) Logs() string { return "ok-logs" }

func (f *fakeService) pushEvent(ev client.Event) {
	f.mu.Lock()
	f.seq++
	ev.Seq = f.seq
	f.events = append(f.events, ev)
	close(f.notify)
	f.notify = make(chan struct{})
	f.mu.Unlock()
}

func (f *fakeService) WaitEvents(ctx context.Context, sinceSeq uint64, timeout time.Duration) (uint64, []client.Event) {
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	for {
		f.mu.Lock()
		cur := f.seq
		if cur > sinceSeq {
			var out []client.Event
			for _, e := range f.events {
				if e.Seq > sinceSeq {
					out = append(out, e)
				}
			}
			f.mu.Unlock()
			return cur, out
		}
		ch := f.notify
		f.mu.Unlock()

		select {
		case <-ch:
		case <-timer.C:
			return cur, []client.Event{}
		case <-ctx.Done():
			return cur, []client.Event{}
		}
	}
}

func TestAPIFlowAndLongPoll(t *testing.T) {
	svc := newFakeService()
	srv := httptest.NewServer(NewHandler(svc))
	defer srv.Close()

	res, err := http.Get(srv.URL + "/threads")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 before login, got %d", res.StatusCode)
	}

	res, err = http.Post(srv.URL+"/login", "application/json", bytes.NewBufferString(`{"xs":"x","c_user":"123","datr":"d"}`))
	if err != nil {
		t.Fatal(err)
	}
	var st client.Status
	_ = json.NewDecoder(res.Body).Decode(&st)
	res.Body.Close()
	if res.StatusCode != http.StatusOK || !st.LoggedIn || !st.E2EEConnected {
		t.Fatalf("login failed: code=%d st=%+v", res.StatusCode, st)
	}

	// Raw cookie bundle login also succeeds
	res, err = http.Post(srv.URL+"/login", "application/json", bytes.NewBufferString(`{"raw":"[{"+"\"name\":\"xs\",\"value\":\"x\"},{\"name\":\"c_user\",\"value\":\"123\"},{\"name\":\"datr\",\"value\":\"d\"}]"}`))
	if err == nil {
		res.Body.Close()
	}
	res, err = http.Post(srv.URL+"/login", "application/json", bytes.NewBufferString(`{"raw":"xs=x; c_user=123; datr=d; fr=extra"}`))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("raw login failed: code=%d", res.StatusCode)
	}

	// Messages + history backfill
	res, err = http.Get(srv.URL + "/threads/42/messages")
	if err != nil {
		t.Fatal(err)
	}
	var msgResp struct {
		Messages []client.Message `json:"messages"`
		HasMore  bool             `json:"has_more"`
	}
	_ = json.NewDecoder(res.Body).Decode(&msgResp)
	res.Body.Close()
	if len(msgResp.Messages) != 1 || !msgResp.HasMore {
		t.Fatalf("unexpected messages: %+v", msgResp)
	}

	res, err = http.Post(srv.URL+"/threads/42/history", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = json.NewDecoder(res.Body).Decode(&msgResp)
	res.Body.Close()
	if len(msgResp.Messages) != 2 || msgResp.Messages[0].Text != "older" || msgResp.HasMore {
		t.Fatalf("unexpected history response: %+v", msgResp)
	}

	// Load more threads
	res, err = http.Post(srv.URL+"/threads/more", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	var thResp struct {
		Threads []client.Thread `json:"threads"`
	}
	_ = json.NewDecoder(res.Body).Decode(&thResp)
	res.Body.Close()
	if len(thResp.Threads) != 3 {
		t.Fatalf("expected 3 threads after load more, got %d", len(thResp.Threads))
	}

	// Send on standard and E2EE thread
	res, err = http.Post(srv.URL+"/threads/42/send", "application/json", bytes.NewBufferString(`{"text":"hello"}`))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on send, got %d", res.StatusCode)
	}

	res, err = http.Post(srv.URL+"/threads/999/send", "application/json", bytes.NewBufferString(`{"text":"secret"}`))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on E2EE send, got %d", res.StatusCode)
	}

	// Mark read & React endpoints
	res, err = http.Post(srv.URL+"/threads/42/read", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on mark read, got %d", res.StatusCode)
	}
	res, err = http.Post(srv.URL+"/threads/42/react", "application/json", bytes.NewBufferString(`{"message_id":"m1","emoji":"❤️"}`))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on react, got %d", res.StatusCode)
	}
	res, err = http.Post(srv.URL+"/threads/42/poll/vote", "application/json", bytes.NewBufferString(`{"poll_id":"778899","selected_options":["101","102"]}`))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on poll vote, got %d", res.StatusCode)
	}
	res, err = http.Post(srv.URL+"/threads/42/typing", "application/json", bytes.NewBufferString(`{"typing":true}`))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on typing, got %d", res.StatusCode)
	}
	res, err = http.Post(srv.URL+"/threads/42/unsend", "application/json", bytes.NewBufferString(`{"message_id":"m2"}`))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on unsend, got %d", res.StatusCode)
	}
	res, err = http.Post(srv.URL+"/threads/42/edit", "application/json", bytes.NewBufferString(`{"message_id":"m1","text":"edited"}`))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on edit, got %d", res.StatusCode)
	}
	res, err = http.Post(srv.URL+"/threads/42/forward", "application/json", bytes.NewBufferString(`{"message_id":"m1","target_thread_id":"99"}`))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on forward, got %d", res.StatusCode)
	}
	res, err = http.Get(srv.URL + "/contacts?q=bob")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on contacts, got %d", res.StatusCode)
	}
	res, err = http.Post(srv.URL+"/threads/42/send-media", "application/json", bytes.NewBufferString(`{"path":"/tmp/photo.jpg"}`))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on send-media, got %d", res.StatusCode)
	}

	// E2EE PIN unlock (invalid then valid)
	res, err = http.Post(srv.URL+"/e2ee/pin", "application/json", bytes.NewBufferString(`{"pin":"12"}`))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 on short PIN, got %d", res.StatusCode)
	}
	res, err = http.Post(srv.URL+"/e2ee/pin", "application/json", bytes.NewBufferString(`{"pin":"123456"}`))
	if err != nil {
		t.Fatal(err)
	}
	var pinSt client.Status
	_ = json.NewDecoder(res.Body).Decode(&pinSt)
	res.Body.Close()
	if res.StatusCode != http.StatusOK || !pinSt.HistoryEnrolled {
		t.Fatalf("PIN unlock failed: code=%d st=%+v", res.StatusCode, pinSt)
	}

	// Outgoing call start
	res, err = http.Post(srv.URL+"/call/start", "application/json", bytes.NewBufferString(`{"thread_id":"42"}`))
	if err != nil {
		t.Fatal(err)
	}
	var callResp client.CallEvent
	_ = json.NewDecoder(res.Body).Decode(&callResp)
	res.Body.Close()
	if res.StatusCode != http.StatusOK || callResp.State != "calling" || callResp.Direction != "outgoing" {
		t.Fatalf("unexpected start call response: code=%d call=%+v", res.StatusCode, callResp)
	}

	// Long-poll wakeup
	go func() {
		time.Sleep(40 * time.Millisecond)
		svc.pushEvent(client.Event{Type: "message", ThreadID: 42, Message: &client.Message{ID: "m3", Text: "live"}})
	}()
	res, err = http.Get(srv.URL + "/events?since=0&timeout=2")
	if err != nil {
		t.Fatal(err)
	}
	var evtResp struct {
		Seq    uint64         `json:"seq"`
		Events []client.Event `json:"events"`
	}
	_ = json.NewDecoder(res.Body).Decode(&evtResp)
	res.Body.Close()
	if evtResp.Seq != 1 || len(evtResp.Events) != 1 || evtResp.Events[0].Message.Text != "live" {
		t.Fatalf("unexpected long-poll response: %+v", evtResp)
	}

	res, err = http.Post(srv.URL+"/logout", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on logout, got %d", res.StatusCode)
	}

	// Native MessengerLite login multi-step flow
	res, err = http.Post(srv.URL+"/login/native/start", "application/json", bytes.NewBufferString(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	var startStep client.NativeLoginStep
	_ = json.NewDecoder(res.Body).Decode(&startStep)
	res.Body.Close()
	if res.StatusCode != http.StatusOK || len(startStep.Fields) != 2 {
		t.Fatalf("unexpected native start step: code=%d step=%+v", res.StatusCode, startStep)
	}
	res, err = http.Post(srv.URL+"/login/native/step", "application/json", bytes.NewBufferString(`{"inputs":{"username":"a","password":"b"}}`))
	if err != nil {
		t.Fatal(err)
	}
	var mfaStep client.NativeLoginStep
	_ = json.NewDecoder(res.Body).Decode(&mfaStep)
	res.Body.Close()
	if res.StatusCode != http.StatusOK || mfaStep.StepID != "2fa" || !mfaStep.CanCancel {
		t.Fatalf("unexpected native MFA step: code=%d step=%+v", res.StatusCode, mfaStep)
	}
	res, err = http.Post(srv.URL+"/login/native/step", "application/json", bytes.NewBufferString(`{"inputs":{"code":"123456"}}`))
	if err != nil {
		t.Fatal(err)
	}
	var doneStep client.NativeLoginStep
	_ = json.NewDecoder(res.Body).Decode(&doneStep)
	res.Body.Close()
	if res.StatusCode != http.StatusOK || !doneStep.Completed || doneStep.Status == nil || !doneStep.Status.LoggedIn {
		t.Fatalf("unexpected native complete step: code=%d step=%+v", res.StatusCode, doneStep)
	}
}

func TestAPIAuthTokenMiddleware(t *testing.T) {
	svc := newFakeService()
	srv := httptest.NewServer(NewHandlerWithToken(svc, "secret-test-token"))
	defer srv.Close()

	res, err := http.Get(srv.URL + "/health")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", res.StatusCode)
	}

	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/threads", nil)
	req.Header.Set("X-MessengerX-Token", "wrong-token")
	res, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 with wrong token, got %d", res.StatusCode)
	}

	req2, _ := http.NewRequest(http.MethodGet, srv.URL+"/health", nil)
	req2.Header.Set("X-MessengerX-Token", "secret-test-token")
	res, err = http.DefaultClient.Do(req2)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 with valid token, got %d", res.StatusCode)
	}
}
