package api

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"messenger-bb10/backend/internal/client"
)

// Service defines the backend operations exposed by the HTTP API.
type Service interface {
	Status() client.Status
	Login(ctx context.Context, xs, cUser, datr string) (*client.Status, error)
	LoginRaw(ctx context.Context, raw string) (*client.Status, error)
	StartNativeLogin(ctx context.Context, platform string) (*client.NativeLoginStep, error)
	SubmitNativeLogin(ctx context.Context, inputs map[string]string, cookiesRaw string) (*client.NativeLoginStep, error)
	CancelNativeLogin(ctx context.Context) (*client.NativeLoginStep, error)
	Logout() error
	Threads() ([]client.Thread, error)
	LoadMoreThreads(ctx context.Context) ([]client.Thread, error)
	Messages(ctx context.Context, threadID int64) ([]client.Message, bool, error)
	LoadHistory(ctx context.Context, threadID int64) ([]client.Message, bool, error)
	Send(ctx context.Context, threadID int64, text, replyToID string) (*client.Message, error)
	SendMediaWithOptions(ctx context.Context, threadID int64, filePath string, isVoice bool, durationMS int) (*client.Message, error)
	MarkRead(ctx context.Context, threadID int64) error
	React(ctx context.Context, threadID int64, messageID, emoji string) error
	EditMessage(ctx context.Context, threadID int64, messageID, newText string) error
	ForwardMessage(ctx context.Context, fromThreadID int64, messageID string, toThreadID int64) error
	SearchContacts(ctx context.Context, query string) ([]client.ContactView, error)
	VotePoll(ctx context.Context, threadID, pollID int64, selectedOptionIDs []int64) error
	Unsend(ctx context.Context, threadID int64, messageID string) error
	SetTyping(ctx context.Context, threadID int64, typing bool) error
	WaitEvents(ctx context.Context, sinceSeq uint64, timeout time.Duration) (uint64, []client.Event)
	ReconnectE2EE()
	RestoreHistoryPIN(ctx context.Context, pin string) error
	StartCall(ctx context.Context, threadID int64, callType string) (*client.CallEvent, error)
	AcceptCall(ctx context.Context) (*client.CallEvent, error)
	HangupCall(ctx context.Context) error
	SetCallMediaState(ctx context.Context, audioEnabled, videoEnabled *bool) error
	StreamCallAudioRx(ctx context.Context, w io.Writer, flush func()) error
	StreamCallVideoRx(ctx context.Context, w io.Writer, flush func()) error
	WriteCallAudioTx(ctx context.Context, r io.Reader) error
	WriteCallVideoTx(ctx context.Context, r io.Reader) error
	Logs() string
}

// NewHandler returns an http.Handler serving all daemon REST and long-poll endpoints without auth.
func NewHandler(svc Service) http.Handler {
	return NewHandlerWithToken(svc, "")
}

// NewHandlerWithToken returns an http.Handler that enforces X-MessengerX-Token when authToken is non-empty.
func NewHandlerWithToken(svc Service, authToken string) http.Handler {
	mux := http.NewServeMux()
	h := &handler{svc: svc}
	mux.HandleFunc("GET /health", h.health)
	mux.HandleFunc("POST /login", h.login)
	mux.HandleFunc("POST /login/native/start", h.nativeLoginStart)
	mux.HandleFunc("POST /login/native/step", h.nativeLoginStep)
	mux.HandleFunc("POST /login/native/cancel", h.nativeLoginCancel)
	mux.HandleFunc("POST /logout", h.logout)
	mux.HandleFunc("GET /threads", h.threads)
	mux.HandleFunc("POST /threads/more", h.moreThreads)
	mux.HandleFunc("GET /threads/{id}/messages", h.messages)
	mux.HandleFunc("POST /threads/{id}/history", h.history)
	mux.HandleFunc("POST /threads/{id}/send", h.send)
	mux.HandleFunc("POST /threads/{id}/send-media", h.sendMedia)
	mux.HandleFunc("POST /threads/{id}/read", h.markRead)
	mux.HandleFunc("POST /threads/{id}/react", h.react)
	mux.HandleFunc("POST /threads/{id}/edit", h.edit)
	mux.HandleFunc("POST /threads/{id}/forward", h.forward)
	mux.HandleFunc("GET /contacts", h.contacts)
	mux.HandleFunc("POST /threads/{id}/poll/vote", h.votePoll)
	mux.HandleFunc("POST /threads/{id}/unsend", h.unsend)
	mux.HandleFunc("POST /threads/{id}/typing", h.typing)
	mux.HandleFunc("POST /e2ee/reconnect", h.reconnectE2EE)
	mux.HandleFunc("POST /e2ee/pin", h.restorePIN)
	mux.HandleFunc("POST /call/start", h.startCall)
	mux.HandleFunc("POST /call/accept", h.acceptCall)
	mux.HandleFunc("POST /call/hangup", h.hangupCall)
	mux.HandleFunc("POST /call/media", h.callMedia)
	mux.HandleFunc("GET /call/audio/rx", h.callAudioRx)
	mux.HandleFunc("GET /call/video/rx", h.callVideoRx)
	mux.HandleFunc("POST /call/audio/tx", h.callAudioTx)
	mux.HandleFunc("POST /call/video/tx", h.callVideoTx)
	mux.HandleFunc("GET /logs", h.logs)
	mux.HandleFunc("GET /events", h.events)
	if authToken == "" {
		return mux
	}
	expected := []byte(authToken)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := r.Header.Get("X-MessengerX-Token")
		if subtle.ConstantTimeCompare([]byte(got), expected) != 1 {
			writeErr(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		mux.ServeHTTP(w, r)
	})
}

type handler struct {
	svc Service
}

func (h *handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, h.svc.Status())
}

type loginRequest struct {
	XS    string `json:"xs"`
	CUser string `json:"c_user"`
	Datr  string `json:"datr"`
	Raw   string `json:"raw"`
}

func (h *handler) login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<18)).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	var (
		st  *client.Status
		err error
	)
	if strings.TrimSpace(req.Raw) != "" {
		st, err = h.svc.LoginRaw(r.Context(), req.Raw)
	} else {
		st, err = h.svc.Login(r.Context(), req.XS, req.CUser, req.Datr)
	}
	if err != nil {
		writeServiceErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

type nativeLoginStartRequest struct {
	Platform string `json:"platform"`
}

func (h *handler) nativeLoginStart(w http.ResponseWriter, r *http.Request) {
	var req nativeLoginStartRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<14)).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	step, err := h.svc.StartNativeLogin(r.Context(), req.Platform)
	if err != nil {
		writeServiceErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, step)
}

type nativeLoginStepRequest struct {
	Inputs     map[string]string `json:"inputs"`
	CookiesRaw string            `json:"cookies_raw"`
}

func (h *handler) nativeLoginStep(w http.ResponseWriter, r *http.Request) {
	var req nativeLoginStepRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<18)).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	step, err := h.svc.SubmitNativeLogin(r.Context(), req.Inputs, req.CookiesRaw)
	if err != nil {
		writeServiceErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, step)
}

func (h *handler) nativeLoginCancel(w http.ResponseWriter, r *http.Request) {
	step, err := h.svc.CancelNativeLogin(r.Context())
	if err != nil {
		writeServiceErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, step)
}

func (h *handler) logout(w http.ResponseWriter, _ *http.Request) {
	if err := h.svc.Logout(); err != nil {
		writeServiceErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *handler) reconnectE2EE(w http.ResponseWriter, _ *http.Request) {
	h.svc.ReconnectE2EE()
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

type pinRequest struct {
	PIN string `json:"pin"`
}

func (h *handler) restorePIN(w http.ResponseWriter, r *http.Request) {
	var req pinRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12)).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if err := h.svc.RestoreHistoryPIN(r.Context(), req.PIN); err != nil {
		writeServiceErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, h.svc.Status())
}

func (h *handler) logs(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"logs": h.svc.Logs()})
}

func (h *handler) threads(w http.ResponseWriter, _ *http.Request) {
	list, err := h.svc.Threads()
	if err != nil {
		writeServiceErr(w, err)
		return
	}
	if list == nil {
		list = []client.Thread{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"threads": list})
}

func (h *handler) moreThreads(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.LoadMoreThreads(r.Context())
	if err != nil {
		writeServiceErr(w, err)
		return
	}
	if list == nil {
		list = []client.Thread{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"threads": list})
}

func (h *handler) messages(w http.ResponseWriter, r *http.Request) {
	threadID, err := parseThreadID(r.PathValue("id"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	msgs, hasMore, err := h.svc.Messages(r.Context(), threadID)
	if err != nil {
		writeServiceErr(w, err)
		return
	}
	if msgs == nil {
		msgs = []client.Message{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"messages": msgs,
		"has_more": hasMore,
	})
}

func (h *handler) history(w http.ResponseWriter, r *http.Request) {
	threadID, err := parseThreadID(r.PathValue("id"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	msgs, hasMore, err := h.svc.LoadHistory(r.Context(), threadID)
	if err != nil {
		writeServiceErr(w, err)
		return
	}
	if msgs == nil {
		msgs = []client.Message{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"messages": msgs,
		"has_more": hasMore,
	})
}

type sendRequest struct {
	Text      string `json:"text"`
	ReplyToID string `json:"reply_to_id"`
}

func (h *handler) send(w http.ResponseWriter, r *http.Request) {
	threadID, err := parseThreadID(r.PathValue("id"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	var req sendRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	msg, err := h.svc.Send(r.Context(), threadID, req.Text, req.ReplyToID)
	if err != nil {
		writeServiceErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, msg)
}

type sendMediaRequest struct {
	Path       string `json:"path"`
	IsVoice    bool   `json:"is_voice"`
	DurationMS int    `json:"duration_ms"`
}

func (h *handler) sendMedia(w http.ResponseWriter, r *http.Request) {
	threadID, err := parseThreadID(r.PathValue("id"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	var req sendMediaRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<14)).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	msg, err := h.svc.SendMediaWithOptions(r.Context(), threadID, req.Path, req.IsVoice, req.DurationMS)
	if err != nil {
		writeServiceErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, msg)
}

func (h *handler) markRead(w http.ResponseWriter, r *http.Request) {
	threadID, err := parseThreadID(r.PathValue("id"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.MarkRead(r.Context(), threadID); err != nil {
		writeServiceErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

type reactRequest struct {
	MessageID string `json:"message_id"`
	Emoji     string `json:"emoji"`
}

func (h *handler) react(w http.ResponseWriter, r *http.Request) {
	threadID, err := parseThreadID(r.PathValue("id"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	var req reactRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12)).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if err := h.svc.React(r.Context(), threadID, req.MessageID, req.Emoji); err != nil {
		writeServiceErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

type votePollRequest struct {
	PollID          string   `json:"poll_id"`
	SelectedOptions []string `json:"selected_options"`
}

func (h *handler) votePoll(w http.ResponseWriter, r *http.Request) {
	threadID, err := parseThreadID(r.PathValue("id"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	var req votePollRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<13)).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	pollID, err := strconv.ParseInt(strings.TrimSpace(req.PollID), 10, 64)
	if err != nil || pollID <= 0 {
		writeErr(w, http.StatusBadRequest, "invalid poll_id")
		return
	}
	optionIDs := make([]int64, 0, len(req.SelectedOptions))
	for _, raw := range req.SelectedOptions {
		oid, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
		if err != nil || oid <= 0 {
			writeErr(w, http.StatusBadRequest, "invalid option id")
			return
		}
		optionIDs = append(optionIDs, oid)
	}
	if err := h.svc.VotePoll(r.Context(), threadID, pollID, optionIDs); err != nil {
		writeServiceErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

type unsendRequest struct {
	MessageID string `json:"message_id"`
}

func (h *handler) unsend(w http.ResponseWriter, r *http.Request) {
	threadID, err := parseThreadID(r.PathValue("id"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	var req unsendRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12)).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if err := h.svc.Unsend(r.Context(), threadID, req.MessageID); err != nil {
		writeServiceErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

type editRequest struct {
	MessageID string `json:"message_id"`
	Text      string `json:"text"`
}

func (h *handler) edit(w http.ResponseWriter, r *http.Request) {
	threadID, err := parseThreadID(r.PathValue("id"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	var req editRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<14)).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if err := h.svc.EditMessage(r.Context(), threadID, req.MessageID, req.Text); err != nil {
		writeServiceErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

type forwardRequest struct {
	MessageID      string `json:"message_id"`
	TargetThreadID string `json:"target_thread_id"`
}

func (h *handler) forward(w http.ResponseWriter, r *http.Request) {
	threadID, err := parseThreadID(r.PathValue("id"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	var req forwardRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12)).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	targetID, err := strconv.ParseInt(strings.TrimSpace(req.TargetThreadID), 10, 64)
	if err != nil || targetID <= 0 {
		writeErr(w, http.StatusBadRequest, "invalid target_thread_id")
		return
	}
	if err := h.svc.ForwardMessage(r.Context(), threadID, req.MessageID, targetID); err != nil {
		writeServiceErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *handler) contacts(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.SearchContacts(r.Context(), r.URL.Query().Get("q"))
	if err != nil {
		writeServiceErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"contacts": items})
}

type typingRequest struct {
	Typing bool `json:"typing"`
}

func (h *handler) typing(w http.ResponseWriter, r *http.Request) {
	threadID, err := parseThreadID(r.PathValue("id"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	var req typingRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12)).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if err := h.svc.SetTyping(r.Context(), threadID, req.Typing); err != nil {
		writeServiceErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *handler) startCall(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ThreadID json.RawMessage `json:"thread_id"`
		CallType string          `json:"call_type"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12)).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	rawID := strings.Trim(strings.TrimSpace(string(req.ThreadID)), `"`)
	threadID, err := parseThreadID(rawID)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	call, err := h.svc.StartCall(r.Context(), threadID, req.CallType)
	if err != nil {
		writeServiceErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, call)
}

func (h *handler) acceptCall(w http.ResponseWriter, r *http.Request) {
	call, err := h.svc.AcceptCall(r.Context())
	if err != nil {
		writeServiceErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, call)
}

func (h *handler) hangupCall(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.HangupCall(r.Context()); err != nil {
		writeServiceErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *handler) callMedia(w http.ResponseWriter, r *http.Request) {
	var req struct {
		AudioEnabled *bool `json:"audio_enabled"`
		VideoEnabled *bool `json:"video_enabled"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if err := h.svc.SetCallMediaState(r.Context(), req.AudioEnabled, req.VideoEnabled); err != nil {
		writeServiceErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *handler) callAudioRx(w http.ResponseWriter, r *http.Request) {
	var flush func()
	if f, ok := w.(http.Flusher); ok {
		flush = f.Flush
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	if err := h.svc.StreamCallAudioRx(r.Context(), w, flush); err != nil {
		writeServiceErr(w, err)
	}
}

func (h *handler) callVideoRx(w http.ResponseWriter, r *http.Request) {
	var flush func()
	if f, ok := w.(http.Flusher); ok {
		flush = f.Flush
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	if err := h.svc.StreamCallVideoRx(r.Context(), w, flush); err != nil {
		writeServiceErr(w, err)
	}
}

func (h *handler) callAudioTx(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.WriteCallAudioTx(r.Context(), r.Body); err != nil {
		writeServiceErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *handler) callVideoTx(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.WriteCallVideoTx(r.Context(), r.Body); err != nil {
		writeServiceErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *handler) events(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var since uint64
	if raw := q.Get("since"); raw != "" {
		v, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid since parameter")
			return
		}
		since = v
	}
	timeoutSec := 25
	if raw := q.Get("timeout"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid timeout parameter")
			return
		}
		if v < 1 {
			v = 1
		} else if v > 60 {
			v = 60
		}
		timeoutSec = v
	}
	seq, evts := h.svc.WaitEvents(r.Context(), since, time.Duration(timeoutSec)*time.Second)
	if evts == nil {
		evts = []client.Event{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"seq":    seq,
		"events": evts,
	})
}

func parseThreadID(raw string) (int64, error) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("invalid thread id")
	}
	return id, nil
}

func writeServiceErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, client.ErrBadInput):
		writeErr(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, client.ErrNotLoggedIn):
		writeErr(w, http.StatusUnauthorized, err.Error())
	case errors.Is(err, client.ErrThreadNotFound):
		writeErr(w, http.StatusNotFound, err.Error())
	case errors.Is(err, client.ErrNotConnected):
		writeErr(w, http.StatusServiceUnavailable, err.Error())
	default:
		writeErr(w, http.StatusBadGateway, err.Error())
	}
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
