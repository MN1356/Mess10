package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"go.mau.fi/mautrix-meta/pkg/messagix"
	"go.mau.fi/mautrix-meta/pkg/messagix/cookies"
	"go.mau.fi/mautrix-meta/pkg/messagix/dgw"
	"go.mau.fi/mautrix-meta/pkg/messagix/httpclient"
	"go.mau.fi/mautrix-meta/pkg/messagix/methods"
	"go.mau.fi/mautrix-meta/pkg/messagix/securehistory"
	"go.mau.fi/mautrix-meta/pkg/messagix/socket"
	"go.mau.fi/mautrix-meta/pkg/messagix/table"
	"go.mau.fi/mautrix-meta/pkg/messagix/types"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/armadilloutil"
	"go.mau.fi/whatsmeow/proto/waArmadilloApplication"
	"go.mau.fi/whatsmeow/proto/waArmadilloBackupMessage"
	"go.mau.fi/whatsmeow/proto/waArmadilloXMA"
	"go.mau.fi/whatsmeow/proto/waCommon"
	"go.mau.fi/whatsmeow/proto/waConsumerApplication"
	"go.mau.fi/whatsmeow/proto/waMediaTransport"
	"go.mau.fi/whatsmeow/proto/waMsgApplication"
	waTypes "go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
	"google.golang.org/protobuf/proto"

	"messenger-bb10/backend/internal/logbuf"
	"messenger-bb10/backend/internal/store"
	"messenger-bb10/backend/internal/wastore"
)

var (
	ErrBadInput       = errors.New("invalid input")
	ErrNotLoggedIn    = errors.New("not logged in")
	ErrNotConnected   = errors.New("not connected to Meta socket")
	ErrThreadNotFound = errors.New("thread not found")
)

const (
	maxBufferedEvents  = 512
	maxMessagesPerChat = 500
	connectWaitTimeout = 15 * time.Second
	fetchMessagesWait  = 8 * time.Second
	// MetaAIMessengerID is Meta AI's official Messenger Lightspeed user/thread ID.
	MetaAIMessengerID int64 = 156025504001094
)

func cleanAIMarkdown(s string) string {
	lines := strings.Split(strings.ReplaceAll(s, "**", ""), "\n")
	for i, line := range lines {
		trimmed := strings.TrimLeft(line, " ")
		indent := line[:len(line)-len(trimmed)]
		for strings.HasPrefix(trimmed, "#") {
			rest := strings.TrimLeft(trimmed, "#")
			if strings.HasPrefix(rest, " ") {
				trimmed = strings.TrimSpace(rest)
				break
			}
			break
		}
		if strings.HasPrefix(trimmed, "* ") {
			trimmed = "• " + trimmed[2:]
		} else if strings.HasPrefix(trimmed, "- ") {
			trimmed = "• " + trimmed[2:]
		}
		lines[i] = indent + trimmed
	}
	return strings.Join(lines, "\n")
}

// Status represents daemon and Meta connection state.
type Status struct {
	OK              bool   `json:"ok"`
	LoggedIn        bool   `json:"logged_in"`
	Connected       bool   `json:"connected"`
	E2EEConnected   bool   `json:"e2ee_connected"`
	E2EEStatus      string `json:"e2ee_status,omitempty"`
	HistoryEnrolled bool   `json:"history_enrolled"`
	HistoryStatus   string `json:"history_status,omitempty"`
	UserID          string `json:"user_id"`
	Name            string `json:"name"`
	Email           string `json:"email,omitempty"`
	AvatarPath      string `json:"avatar_path,omitempty"`
	LastError       string `json:"last_error,omitempty"`
}

// ContactView represents a contact or user search result.
type ContactView struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	AvatarPath string `json:"avatar_path,omitempty"`
}

// Thread represents a Messenger conversation summary.
type Thread struct {
	ID             int64  `json:"id"`
	Name           string `json:"name"`
	Snippet        string `json:"snippet"`
	LastActivityMs int64  `json:"last_activity_ms"`
	UnreadCount    int64  `json:"unread_count"`
	ThreadType      int64  `json:"thread_type"`
	ParentThreadKey int64  `json:"parent_thread_key,omitempty"`
	Encrypted       bool   `json:"encrypted"`
	Online         bool   `json:"online,omitempty"`
	LastActiveMs   int64  `json:"last_active_ms,omitempty"`
	AvatarPath     string `json:"avatar_path,omitempty"`
}

// PollOptionView describes a single poll choice for API consumers.
type PollOptionView struct {
	ID       int64  `json:"id"`
	Text     string `json:"text"`
	Votes    int    `json:"votes"`
	Selected bool   `json:"selected,omitempty"`
}

// Message represents a single Messenger message.
type Message struct {
	ID            string            `json:"id"`
	ThreadID      int64             `json:"thread_id"`
	SenderID      int64             `json:"sender_id"`
	SenderName    string            `json:"sender_name"`
	Text          string            `json:"text"`
	Kind          string            `json:"kind,omitempty"`
	CallType      string            `json:"call_type,omitempty"`
	CallMissed    bool              `json:"call_missed,omitempty"`
	PollID        int64             `json:"poll_id,omitempty"`
	PollQuestion  string            `json:"poll_question,omitempty"`
	PollOptions   []PollOptionView  `json:"poll_options,omitempty"`
	FileName      string            `json:"file_name,omitempty"`
	FileSize      int64             `json:"file_size,omitempty"`
	FileMime      string            `json:"file_mime,omitempty"`
	FilePath      string            `json:"file_path,omitempty"`
	ImagePath     string            `json:"image_path,omitempty"`
	LinkURL       string            `json:"link_url,omitempty"`
	LinkTitle     string            `json:"link_title,omitempty"`
	LinkDesc      string            `json:"link_desc,omitempty"`
	LinkImagePath string            `json:"link_image_path,omitempty"`
	Suggestions   []string          `json:"suggestions,omitempty"`
	ReplyToID     string            `json:"reply_to_id,omitempty"`
	ReplyToSender string            `json:"reply_to_sender,omitempty"`
	ReplyToText   string            `json:"reply_to_text,omitempty"`
	Reactions     map[string]string `json:"reactions,omitempty"`
	TimestampMs   int64             `json:"timestamp_ms"`
	IsSelf        bool              `json:"is_self"`
}

func cloneMessage(msg *Message) Message {
	cp := *msg
	cp.Reactions = maps.Clone(msg.Reactions)
	cp.PollOptions = slices.Clone(msg.PollOptions)
	cp.Suggestions = slices.Clone(msg.Suggestions)
	return cp
}

// TypingEvent represents an incoming typing indicator update.
type TypingEvent struct {
	ThreadID   int64  `json:"thread_id"`
	SenderID   int64  `json:"sender_id"`
	SenderName string `json:"sender_name,omitempty"`
	IsTyping   bool   `json:"is_typing"`
}

// Event represents an incremental update delivered via long-poll.
type Event struct {
	Seq      uint64       `json:"seq"`
	Type     string       `json:"type"`
	ThreadID int64        `json:"thread_id,omitempty"`
	Thread   *Thread      `json:"thread,omitempty"`
	Message  *Message     `json:"message,omitempty"`
	Typing   *TypingEvent `json:"typing,omitempty"`
	Status   *Status      `json:"status,omitempty"`
	Call     *CallEvent   `json:"call,omitempty"`
}

type msgRange struct {
	MinTimestampMs int64
	MinMessageID   string
	HasMoreBefore  bool
}

type persistedCache struct {
	Contacts map[int64]string     `json:"contacts,omitempty"`
	Threads  map[int64]*Thread    `json:"threads,omitempty"`
	Messages map[int64][]*Message `json:"messages,omitempty"`
}

// Manager owns the messagix client, whatsmeow E2EE client, local cache, and event stream.
type Manager struct {
	store   *store.Store
	waStore *wastore.FileStore
	logger  zerolog.Logger
	logs    *logbuf.RingWriter

	mu             sync.RWMutex
	cli            *messagix.Client
	e2eeCli        *whatsmeow.Client
	e2eeMu         sync.Mutex
	rtcMu          sync.Mutex
	rtcCancel      context.CancelFunc
	rtcSock        *dgw.Socket
	rtcStream      *dgw.PersistentStream
	rtcSessionID   string
	rtcJoinWaiters map[string]chan *RTCMessage
	activeCall     *activeCallState
	recentCallDurations map[int64]recentCallDuration
	connCancel     context.CancelFunc
	loggedIn       bool
	connected      bool
	e2eeConnected  bool
	e2eeStatus     string
	e2eeResetTried bool
	platform          types.Platform
	nativeSession     *types.NativeSession
	loginDevice       *types.MessengerLoginDevice
	nativeLoginMu     sync.Mutex
	nativeLoginCli    *messagix.Client
	nativeLoginPlat   types.Platform
	nativeLoginCtx    context.Context
	nativeLoginCancel context.CancelCauseFunc
	historyDevice      *securehistory.Device
	historyStatus      string
	pinRestoreMu       sync.Mutex
	pinRestoreInFlight bool
	userID             int64
	userName           string
	userEmail          string
	userAvatarPath     string
	userAvatarURL      string
	pendingLoginEmail  string
	lastError          string

	contacts              map[int64]string
	contactFetchTried     map[int64]bool
	communityMembersTried map[int64]bool
	contactOnline         map[int64]bool
	contactLastActive  map[int64]int64
	presenceSubscribed map[int64]bool
	contactAvatars     map[int64][]string
	threads            map[int64]*Thread
	threadAvatarURL    map[int64]string
	threadParticipants map[int64][]int64
	threadCustomPic    map[int64]bool
	avatarLookupsTried   map[int64]bool
	avatarInFlight       map[string]bool
	avatarSem            chan struct{}
	avatarBackfillMu     sync.Mutex
	linkPreviewMu        sync.Mutex
	linkPreviewCache     map[string]*linkPreviewData
	linkPreviewInFlight  map[string]bool
	linkPreviewWaiters   map[string][]linkPreviewTarget
	linkPreviewSem       chan struct{}
	snippetBackfillMu    sync.Mutex
	snippetBackfillTried map[int64]bool
	persistMu            sync.Mutex
	persistStateMu     sync.Mutex
	lastSavedCookies   map[string]string
	messages           map[int64][]*Message
	msgSeen        map[int64]map[string]struct{}
	ranges         map[int64]*msgRange
	waThreadMap    map[int64]int64
	historyTried   map[int64]bool
	e2eeCursors    map[int64]int64
	e2eeHasMore    map[int64]bool
	historyWaiters map[int64][]chan struct{}
	polls          map[int64]*pollState
	pollFetchTried map[int64]bool

	events []Event
	seq    uint64
	notify chan struct{}
}

// NewManager creates a Manager backed by st.
func NewManager(st *store.Store, logger zerolog.Logger, logs *logbuf.RingWriter) *Manager {
	messagix.MaxConnectBackoff = 6 * time.Second
	return &Manager{
		store:          st,
		waStore:        wastore.New(st.Dir()),
		logger:         logger,
		logs:           logs,
		contacts:              make(map[int64]string),
		contactFetchTried:     make(map[int64]bool),
		communityMembersTried: make(map[int64]bool),
		contactOnline:         make(map[int64]bool),
		contactLastActive:  make(map[int64]int64),
		presenceSubscribed: make(map[int64]bool),
		contactAvatars:     make(map[int64][]string),
		threads:            make(map[int64]*Thread),
		threadAvatarURL:    make(map[int64]string),
		threadParticipants: make(map[int64][]int64),
		threadCustomPic:    make(map[int64]bool),
		avatarLookupsTried:   make(map[int64]bool),
		avatarInFlight:       make(map[string]bool),
		avatarSem:            make(chan struct{}, 4),
		linkPreviewCache:     make(map[string]*linkPreviewData),
		linkPreviewInFlight:  make(map[string]bool),
		linkPreviewWaiters:   make(map[string][]linkPreviewTarget),
		linkPreviewSem:       make(chan struct{}, linkPreviewConcurrency),
		snippetBackfillTried: make(map[int64]bool),
		lastSavedCookies:   make(map[string]string),
		messages:           make(map[int64][]*Message),
		msgSeen:        make(map[int64]map[string]struct{}),
		ranges:         make(map[int64]*msgRange),
		waThreadMap:    make(map[int64]int64),
		historyTried:   make(map[int64]bool),
		e2eeCursors:    make(map[int64]int64),
		e2eeHasMore:    make(map[int64]bool),
		historyWaiters: make(map[int64][]chan struct{}),
		polls:          make(map[int64]*pollState),
		pollFetchTried: make(map[int64]bool),
		notify:         make(chan struct{}),
	}
}

// LoadSavedSync loads cached messages and saved cookies synchronously before HTTP starts serving.
func (m *Manager) LoadSavedSync() (*store.State, error) {
	m.loadCacheIntoMemory()
	st, err := m.store.Load()
	if err != nil {
		return nil, err
	}
	if st == nil || len(st.Cookies) == 0 {
		return nil, nil
	}
	var hd *securehistory.Device
	if len(st.HistoryDevice) > 0 {
		var parsed securehistory.Device
		if uErr := json.Unmarshal(st.HistoryDevice, &parsed); uErr == nil && parsed.ID != "" {
			hd = &parsed
		}
	}
	var ns *types.NativeSession
	if len(st.NativeSession) > 0 {
		var parsed types.NativeSession
		if uErr := json.Unmarshal(st.NativeSession, &parsed); uErr == nil && parsed.AccessToken != "" {
			ns = &parsed
		}
	}
	var ld *types.MessengerLoginDevice
	if len(st.LoginDevice) > 0 {
		var parsed types.MessengerLoginDevice
		if uErr := json.Unmarshal(st.LoginDevice, &parsed); uErr == nil && parsed.DeviceID != uuid.Nil {
			ld = &parsed
		}
	}
	plat := types.PlatformFromString(st.Platform)
	if !plat.IsValid() {
		plat = types.Facebook
	}
	m.mu.Lock()
	m.loggedIn = true
	m.connected = false
	m.platform = plat
	m.nativeSession = ns
	m.loginDevice = ld
	m.userID = st.UserID
	m.userName = st.UserName
	m.userEmail = st.UserEmail
	m.historyDevice = hd
	m.lastSavedCookies = maps.Clone(st.Cookies)
	if hd != nil {
		m.historyStatus = "enrolled"
	}
	m.mu.Unlock()
	return st, nil
}

// ConnectSaved establishes the Meta session using previously loaded state.
func (m *Manager) ConnectSaved(ctx context.Context, st *store.State) error {
	if st == nil || len(st.Cookies) == 0 {
		return nil
	}
	plat := types.PlatformFromString(st.Platform)
	if !plat.IsValid() {
		plat = types.Facebook
	}
	m.mu.RLock()
	ns := cloneNativeSession(m.nativeSession)
	ld := cloneLoginDevice(m.loginDevice)
	m.mu.RUnlock()
	if plat.IsMessengerLite() && ns == nil {
		plat = types.Facebook
	}
	err := m.loginWithSession(ctx, plat, st.Cookies, ns, ld, false)
	if err != nil {
		invalid := errors.Is(err, httpclient.ErrTokenInvalidated) ||
			errors.Is(err, httpclient.ErrTokenInvalidatedRedirect) ||
			errors.Is(err, httpclient.ErrUserIDIsZero) ||
			errors.Is(err, httpclient.ErrCheckpointRequired) ||
			errors.Is(err, httpclient.ErrChallengeRequired) ||
			errors.Is(err, httpclient.ErrConsentRequired) ||
			errors.Is(err, httpclient.ErrAccountSuspended)
		m.mu.Lock()
		if invalid {
			m.loggedIn = false
		}
		userID := m.userID
		userName := m.userName
		histDev := m.historyDevice
		curPlat := m.platform
		curLD := cloneLoginDevice(m.loginDevice)
		m.lastError = err.Error()
		m.mu.Unlock()
		if errors.Is(err, httpclient.ErrTokenInvalidated) || errors.Is(err, httpclient.ErrTokenInvalidatedRedirect) {
			_ = m.persistStateFull(nil, curPlat, nil, curLD, userID, userName, histDev)
		}
		m.publishStatusLockedOut()
	} else {
		go m.syncCookiesIfChanged()
	}
	return err
}

func (m *Manager) loadCacheIntoMemory() {
	var pc persistedCache
	ok, err := m.store.LoadCache(&pc)
	if err != nil || !ok {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for k, v := range pc.Contacts {
		m.contacts[k] = v
	}
	for k, th := range pc.Threads {
		if th != nil {
			m.threads[k] = th
		}
	}
	for tid, list := range pc.Messages {
		seen := make(map[string]struct{}, len(list))
		clean := make([]*Message, 0, len(list))
		for _, msg := range list {
			if msg != nil && msg.ID != "" {
				if _, dup := seen[msg.ID]; !dup {
					seen[msg.ID] = struct{}{}
					clean = append(clean, msg)
				}
			}
		}
		m.messages[tid] = clean
		m.msgSeen[tid] = seen
	}
}

func (m *Manager) persistCacheSnapshot() {
	m.persistMu.Lock()
	defer m.persistMu.Unlock()

	m.mu.RLock()
	if !m.loggedIn {
		m.mu.RUnlock()
		return
	}
	pc := persistedCache{
		Contacts: make(map[int64]string, len(m.contacts)),
		Threads:  make(map[int64]*Thread, len(m.threads)),
		Messages: make(map[int64][]*Message, len(m.messages)),
	}
	for k, v := range m.contacts {
		pc.Contacts[k] = v
	}
	for k, th := range m.threads {
		cp := *th
		pc.Threads[k] = &cp
	}
	for tid, list := range m.messages {
		cpList := make([]*Message, len(list))
		for i, msg := range list {
			cp := cloneMessage(msg)
			cpList[i] = &cp
		}
		pc.Messages[tid] = cpList
	}
	m.mu.RUnlock()

	if err := m.store.SaveCache(&pc); err != nil {
		m.logger.Warn().Err(err).Msg("Failed to persist message cache")
	}
	m.syncCookiesIfChanged()
}

// ParseCookieBundle extracts cookies from Cookie-Editor JSON, HTTP Cookie header, or cookies.txt text.
func ParseCookieBundle(raw string) map[string]string {
	out := make(map[string]string)
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return out
	}

	// 1. Cookie-Editor / browser JSON array: [{"name":"xs","value":"..."}, ...]
	if strings.HasPrefix(trimmed, "[") {
		var entries []struct {
			Name  string `json:"name"`
			Value string `json:"value"`
		}
		if err := json.Unmarshal([]byte(trimmed), &entries); err == nil {
			for _, e := range entries {
				k := strings.TrimSpace(e.Name)
				v := strings.TrimSpace(e.Value)
				if k != "" && v != "" {
					out[k] = v
				}
			}
			if len(out) > 0 {
				return out
			}
		}
	}

	// 2. JSON object: {"xs":"...", "c_user":"...", "datr":"..."}
	if strings.HasPrefix(trimmed, "{") {
		var kv map[string]any
		if err := json.Unmarshal([]byte(trimmed), &kv); err == nil {
			for k, rawVal := range kv {
				if s, ok := rawVal.(string); ok {
					k = strings.TrimSpace(k)
					s = strings.TrimSpace(s)
					if k != "" && s != "" {
						out[k] = s
					}
				}
			}
			if len(out) > 0 {
				return out
			}
		}
	}

	// 3. Netscape cookies.txt or line-separated key=value / key\tvalue
	if strings.ContainsAny(trimmed, "\r\n") && !strings.Contains(trimmed, ";") {
		for _, line := range strings.Split(trimmed, "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			if fields := strings.Split(line, "\t"); len(fields) >= 7 {
				k := strings.TrimSpace(fields[5])
				v := strings.TrimSpace(fields[6])
				if k != "" && v != "" {
					out[k] = v
				}
				continue
			} else if len(fields) == 2 {
				k := strings.TrimSpace(fields[0])
				v := strings.TrimSpace(fields[1])
				if k != "" && v != "" {
					out[k] = v
				}
				continue
			}
			if k, v, ok := strings.Cut(line, "="); ok {
				k = strings.TrimSpace(k)
				v = strings.TrimSpace(v)
				if k != "" && v != "" {
					out[k] = v
				}
			}
		}
		if len(out) > 0 {
			return out
		}
	}

	// 4. HTTP Cookie header / document.cookie: "xs=...; c_user=...; datr=..."
	header := trimmed
	if len(header) >= 7 && strings.EqualFold(header[:7], "cookie:") {
		header = strings.TrimSpace(header[7:])
	}
	for _, part := range strings.Split(header, ";") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if k, v, ok := strings.Cut(part, "="); ok {
			k = strings.TrimSpace(k)
			v = strings.TrimSpace(v)
			if k != "" && v != "" {
				out[k] = v
			}
		}
	}
	return out
}

// LoginRaw authenticates using a raw cookie export (JSON array/object, Cookie header, or cookies.txt).
func (m *Manager) LoginRaw(ctx context.Context, raw string) (*Status, error) {
	parsed := ParseCookieBundle(raw)
	if parsed[string(cookies.FBCookieXS)] == "" ||
		parsed[string(cookies.FBCookieCUser)] == "" ||
		parsed[string(cookies.MetaCookieDatr)] == "" {
		return nil, fmt.Errorf("%w: could not find xs, c_user, and datr in pasted cookies", ErrBadInput)
	}
	if !m.tryExchangeCookiesForNative(ctx, nil, parsed) {
		if err := m.loginWithCookieMap(ctx, parsed, true); err != nil {
			return nil, err
		}
	}
	st := m.Status()
	return &st, nil
}

// Login authenticates with Facebook using xs, c_user, and datr cookies.
func (m *Manager) Login(ctx context.Context, xs, cUser, datr string) (*Status, error) {
	xs = strings.TrimSpace(xs)
	cUser = strings.TrimSpace(cUser)
	datr = strings.TrimSpace(datr)
	if xs == "" || cUser == "" || datr == "" {
		return nil, fmt.Errorf("%w: xs, c_user, and datr are required", ErrBadInput)
	}
	parsed := map[string]string{
		string(cookies.FBCookieXS):     xs,
		string(cookies.FBCookieCUser):  cUser,
		string(cookies.MetaCookieDatr): datr,
	}
	if !m.tryExchangeCookiesForNative(ctx, nil, parsed) {
		if err := m.loginWithCookieMap(ctx, parsed, true); err != nil {
			return nil, err
		}
	}
	st := m.Status()
	return &st, nil
}

func (m *Manager) loginWithCookieMap(ctx context.Context, rawCookies map[string]string, resetCache bool) error {
	return m.loginWithSession(ctx, types.Facebook, rawCookies, nil, m.loadKnownLoginDevice(), resetCache)
}

func (m *Manager) loginWithSession(
	ctx context.Context,
	plat types.Platform,
	rawCookies map[string]string,
	nativeSession *types.NativeSession,
	loginDevice *types.MessengerLoginDevice,
	resetCache bool,
) error {
	if !plat.IsValid() {
		plat = types.Facebook
	}
	if plat.IsMessengerLite() && nativeSession == nil {
		plat = types.Facebook
	}
	c := &cookies.Cookies{Platform: plat}
	cookieMap := make(map[cookies.MetaCookieName]string, len(rawCookies))
	for k, v := range rawCookies {
		if strings.TrimSpace(v) != "" {
			cookieMap[cookies.MetaCookieName(k)] = strings.TrimSpace(v)
		}
	}
	c.UpdateValues(cookieMap)
	if missing := c.GetMissingCookieNames(); len(missing) > 0 {
		return fmt.Errorf("%w: missing required cookies %v", ErrBadInput, missing)
	}

	m.disconnectCurrent()

	cli := messagix.NewClient(c, m.logger.With().Str("component", "messagix").Logger(), &messagix.Config{})
	cli.SetEventHandler(m.handleEvent)
	if loginDevice != nil && loginDevice.USDID != "" && cli.GetHTTP() != nil {
		cli.GetHTTP().USDID = loginDevice.USDID
	}
	if cli.MessengerLite != nil {
		if loginDevice != nil {
			cli.MessengerLite.SetLoginDevice(loginDevice)
		}
		if nativeSession != nil {
			cli.MessengerLite.SetNativeSession(nativeSession)
		}
	}

	user, initialTable, err := cli.LoadMessagesPage(ctx)
	if err != nil {
		m.mu.Lock()
		m.lastError = err.Error()
		m.mu.Unlock()
		return fmt.Errorf("load messages page: %w", err)
	}

	userID := user.GetFBID()
	userName := user.GetName()

	persisted := make(map[string]string)
	for k, v := range cli.GetCookies().GetAll() {
		persisted[string(k)] = v
	}

	m.mu.Lock()
	if resetCache && m.userID != 0 && m.userID != userID {
		m.historyDevice = nil
		m.historyStatus = ""
		m.userAvatarPath = ""
		m.userAvatarURL = ""
		m.userEmail = ""
	}
	if m.pendingLoginEmail != "" {
		m.userEmail = m.pendingLoginEmail
		m.pendingLoginEmail = ""
	}
	histDev := m.historyDevice
	m.mu.Unlock()

	if err := m.persistStateFull(persisted, plat, nativeSession, loginDevice, userID, userName, histDev); err != nil {
		m.logger.Warn().Err(err).Msg("Failed to persist session state")
	}

	connCtx, cancel := context.WithCancel(context.Background())

	m.mu.Lock()
	m.cli = cli
	m.connCancel = cancel
	m.loggedIn = true
	m.connected = false
	m.e2eeConnected = false
	m.e2eeResetTried = false
	m.platform = plat
	m.nativeSession = cloneNativeSession(nativeSession)
	if loginDevice != nil {
		m.loginDevice = cloneLoginDevice(loginDevice)
	}
	m.userID = userID
	m.userName = userName
	m.lastError = ""
	if resetCache {
		m.contacts = make(map[int64]string)
		m.contactOnline = make(map[int64]bool)
		m.contactLastActive = make(map[int64]int64)
		m.presenceSubscribed = make(map[int64]bool)
		m.contactAvatars = make(map[int64][]string)
		m.threads = make(map[int64]*Thread)
		m.threadAvatarURL = make(map[int64]string)
		m.threadParticipants = make(map[int64][]int64)
		m.threadCustomPic = make(map[int64]bool)
		m.avatarLookupsTried = make(map[int64]bool)
		m.avatarInFlight = make(map[string]bool)
		m.messages = make(map[int64][]*Message)
		m.msgSeen = make(map[int64]map[string]struct{})
		m.ranges = make(map[int64]*msgRange)
		m.waThreadMap = make(map[int64]int64)
		m.historyTried = make(map[int64]bool)
		m.e2eeCursors = make(map[int64]int64)
		m.e2eeHasMore = make(map[int64]bool)
	}
	if initialTable != nil {
		m.ingestTableLocked(initialTable, true)
	}
	m.mu.Unlock()

	m.publishStatusLockedOut()
	go m.persistCacheSnapshot()
	go m.connectE2EE()
	go m.connectRPSignaling()

	if err := cli.Connect(connCtx); err != nil {
		cancel()
		m.mu.Lock()
		m.lastError = err.Error()
		m.mu.Unlock()
		return fmt.Errorf("connect socket: %w", err)
	}

	m.publishStatusLockedOut()
	return nil
}

// Logout disconnects both clients and clears saved credentials, E2EE device, and cache.
func (m *Manager) Logout() error {
	m.disconnectCurrent()
	m.mu.Lock()
	m.loggedIn = false
	m.connected = false
	m.e2eeConnected = false
	m.platform = types.Unset
	m.nativeSession = nil
	m.historyDevice = nil
	m.historyStatus = ""
	m.userID = 0
	m.userName = ""
	m.userEmail = ""
	m.userAvatarPath = ""
	m.userAvatarURL = ""
	m.pendingLoginEmail = ""
	m.lastError = ""
	m.contacts = make(map[int64]string)
	m.contactFetchTried = make(map[int64]bool)
	m.communityMembersTried = make(map[int64]bool)
	m.contactOnline = make(map[int64]bool)
	m.contactLastActive = make(map[int64]int64)
	m.presenceSubscribed = make(map[int64]bool)
	m.contactAvatars = make(map[int64][]string)
	m.threads = make(map[int64]*Thread)
	m.threadAvatarURL = make(map[int64]string)
	m.threadParticipants = make(map[int64][]int64)
	m.threadCustomPic = make(map[int64]bool)
	m.avatarLookupsTried = make(map[int64]bool)
	m.avatarInFlight = make(map[string]bool)
	m.snippetBackfillTried = make(map[int64]bool)
	m.lastSavedCookies = make(map[string]string)
	m.messages = make(map[int64][]*Message)
	m.msgSeen = make(map[int64]map[string]struct{})
	m.ranges = make(map[int64]*msgRange)
	m.waThreadMap = make(map[int64]int64)
	m.historyTried = make(map[int64]bool)
	m.e2eeCursors = make(map[int64]int64)
	m.e2eeHasMore = make(map[int64]bool)
	m.mu.Unlock()
	m.publishStatusLockedOut()
	_ = os.RemoveAll(m.mediaDir())
	_ = m.waStore.Clear()
	return m.store.Clear()
}

// Close shuts down active connections cleanly while preserving persisted state.
func (m *Manager) Close() {
	m.persistCacheSnapshot()
	m.syncCookiesIfChanged()
	m.mu.Lock()
	nativeCancel := m.nativeLoginCancel
	m.nativeLoginCtx = nil
	m.nativeLoginCancel = nil
	m.mu.Unlock()
	if nativeCancel != nil {
		nativeCancel(errors.New("daemon shutting down"))
	}
	m.disconnectCurrent()
}

func (m *Manager) disconnectCurrent() {
	m.mu.Lock()
	cli := m.cli
	e2ee := m.e2eeCli
	rtcCancel := m.rtcCancel
	rtcSock := m.rtcSock
	activeCall := m.activeCall
	cancel := m.connCancel
	m.cli = nil
	m.e2eeCli = nil
	m.rtcCancel = nil
	m.rtcSock = nil
	m.rtcStream = nil
	m.rtcSessionID = ""
	m.rtcJoinWaiters = nil
	m.activeCall = nil
	m.connCancel = nil
	m.connected = false
	m.e2eeConnected = false
	m.e2eeStatus = ""
	m.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	if activeCall != nil && activeCall.pc != nil {
		_ = activeCall.pc.Close()
	}
	if rtcCancel != nil {
		rtcCancel()
	}
	if rtcSock != nil {
		rtcSock.Disconnect()
	}
	if e2ee != nil {
		e2ee.Disconnect()
	}
	if cli != nil {
		cli.Disconnect()
	}
}

// Status returns a snapshot of the daemon status.
func (m *Manager) Status() Status {
	m.mu.RLock()
	defer m.mu.RUnlock()
	uid := ""
	if m.userID != 0 {
		uid = strconv.FormatInt(m.userID, 10)
	}
	return Status{
		OK:              true,
		LoggedIn:        m.loggedIn,
		Connected:       m.connected,
		E2EEConnected:   m.e2eeConnected,
		E2EEStatus:      m.e2eeStatus,
		HistoryEnrolled: m.historyDevice != nil && m.historyDevice.ID != "",
		HistoryStatus:   m.historyStatus,
		UserID:          uid,
		Name:            m.userName,
		Email:           m.userEmail,
		AvatarPath:      m.userAvatarPath,
		LastError:       m.lastError,
	}
}

// ForceReconnect wakes any sleeping reconnect backoff and restarts disconnected sockets.
func (m *Manager) ForceReconnect() {
	m.mu.RLock()
	loggedIn := m.loggedIn
	connected := m.connected
	e2eeConnected := m.e2eeConnected
	cli := m.cli
	rtcSock := m.rtcSock
	m.mu.RUnlock()

	if !loggedIn || connected {
		return
	}
	if cli != nil {
		cli.ForceReconnect()
	}
	if rtcSock != nil {
		rtcSock.ForceReconnect()
	}
	if !e2eeConnected {
		go m.ReconnectE2EE()
	}
}

// Threads returns cached threads sorted by LastActivityMs descending.
func (m *Manager) Threads() ([]Thread, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if !m.loggedIn {
		return nil, ErrNotLoggedIn
	}
	if !m.connected {
		go m.ForceReconnect()
	}
	return m.sortedThreadsLocked(), nil
}

func (m *Manager) sortedThreadsLocked() []Thread {
	out := make([]Thread, 0, len(m.threads))
	for _, th := range m.threads {
		cp := *th
		if strings.TrimSpace(cp.Snippet) == "" {
			cp.Snippet = m.latestMessageSnippetLocked(th.ID)
		}
		out = append(out, cp)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].LastActivityMs != out[j].LastActivityMs {
			return out[i].LastActivityMs > out[j].LastActivityMs
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// LoadMoreThreads fetches an older page of inbox threads from Meta.
func (m *Manager) LoadMoreThreads(ctx context.Context) ([]Thread, error) {
	m.mu.RLock()
	if !m.loggedIn || m.cli == nil {
		m.mu.RUnlock()
		return nil, ErrNotLoggedIn
	}
	cli := m.cli
	m.mu.RUnlock()

	_, tbl, err := cli.FetchMoreThreads(ctx, 1)
	if err != nil {
		return nil, fmt.Errorf("fetch more threads: %w", err)
	}
	if tbl != nil {
		m.mu.Lock()
		m.ingestTableLocked(tbl, false)
		m.mu.Unlock()
		go m.persistCacheSnapshot()
		go m.backfillMissingAvatars(false)
		go m.backfillMissingSnippets()
	}
	return m.Threads()
}

func hasMediaPlaceholders(msgs []*Message) bool {
	for _, msg := range msgs {
		if msg != nil && isMediaPlaceholder(msg.Text) {
			return true
		}
	}
	return false
}

// Messages returns cached messages for threadID, fetching an initial page if empty.
func (m *Manager) Messages(ctx context.Context, threadID int64) ([]Message, bool, error) {
	m.mu.RLock()
	if !m.loggedIn {
		m.mu.RUnlock()
		return nil, false, ErrNotLoggedIn
	}
	th, exists := m.threads[threadID]
	cached := m.messages[threadID]
	tried := m.historyTried[threadID]
	connected := m.connected
	rng := m.ranges[threadID]
	histDev := m.historyDevice
	e2eeMore, e2eeSeen := m.e2eeHasMore[threadID]
	m.mu.RUnlock()

	if !exists && len(cached) == 0 {
		m.mu.RLock()
		contactName := m.contacts[threadID]
		m.mu.RUnlock()
		tt := table.ONE_TO_ONE
		if threadID == MetaAIMessengerID {
			if contactName == "" {
				contactName = "Meta AI"
			}
			tt = table.AI_BOT
		}
		if contactName == "" {
			return nil, false, ErrThreadNotFound
		}
		m.mu.Lock()
		if m.threads[threadID] == nil {
			m.upsertThreadLocked(threadID, contactName, "", 0, 0, false, tt, nil, false)
			th = m.threads[threadID]
		}
		m.mu.Unlock()
	}
	m.subscribePresenceForThread(threadID)
	m.resolveUnknownSenders(threadID)
	m.enrichThreadLinkPreviews(threadID)

	isEncrypted := th != nil && th.Encrypted
	if !tried && connected {
		if isEncrypted && histDev != nil && histDev.ID != "" {
			if len(cached) == 0 || hasMediaPlaceholders(cached) {
				return m.loadEncryptedHistory(ctx, threadID, th, len(cached) > 0)
			}
		} else if !isEncrypted && len(cached) == 0 {
			return m.LoadHistory(ctx, threadID)
		}
	}

	hasMore := false
	if isEncrypted {
		if histDev != nil && histDev.ID != "" {
			hasMore = !e2eeSeen || e2eeMore
		}
	} else if rng == nil || rng.HasMoreBefore {
		hasMore = true
	}
	return m.copyMessages(threadID), hasMore, nil
}

// LoadHistory fetches an older page of messages for threadID from Meta.
func (m *Manager) LoadHistory(ctx context.Context, threadID int64) ([]Message, bool, error) {
	m.mu.RLock()
	if !m.loggedIn || m.cli == nil {
		m.mu.RUnlock()
		return nil, false, ErrNotLoggedIn
	}
	th := m.threads[threadID]
	if th != nil && th.Encrypted {
		m.mu.RUnlock()
		return m.loadEncryptedHistory(ctx, threadID, th, false)
	}
	cli := m.cli
	connected := m.connected
	rng := m.ranges[threadID]
	var refTS int64
	var refID string
	if rng != nil {
		refTS = rng.MinTimestampMs
		refID = rng.MinMessageID
	} else if msgs := m.messages[threadID]; len(msgs) > 0 {
		refTS = msgs[0].TimestampMs
		refID = msgs[0].ID
	} else {
		refTS = time.Now().UnixMilli()
	}
	m.historyTried[threadID] = true
	m.mu.RUnlock()

	if !connected {
		return m.copyMessages(threadID), false, ErrNotConnected
	}

	waitCh := m.registerHistoryWaiter(threadID)

	fetchCtx, cancel := context.WithTimeout(ctx, fetchMessagesWait)
	defer cancel()
	tbl, err := cli.ExecuteTasks(fetchCtx, &socket.FetchMessagesTask{
		ThreadKey:            threadID,
		Direction:            0,
		ReferenceTimestampMs: refTS,
		ReferenceMessageId:   refID,
		SyncGroup:            1,
		Cursor:               cli.GetCursor(1),
	})
	if err != nil {
		m.logger.Debug().Err(err).Int64("thread_id", threadID).Msg("FetchMessagesTask failed")
		return m.copyMessages(threadID), false, err
	}

	gotData := false
	if tbl != nil && (len(tbl.LSUpsertMessage) > 0 || len(tbl.LSInsertMessage) > 0 || len(tbl.LSInsertNewMessageRange) > 0 || len(tbl.LSUpdateExistingMessageRange) > 0) {
		m.mu.Lock()
		m.ingestTableLocked(tbl, false)
		m.mu.Unlock()
		gotData = true
	}

	if !gotData {
		timer := time.NewTimer(5 * time.Second)
		select {
		case <-waitCh:
		case <-timer.C:
		case <-ctx.Done():
		}
		timer.Stop()
	}

	go m.persistCacheSnapshot()

	m.mu.RLock()
	hasMore := false
	if r := m.ranges[threadID]; r != nil {
		hasMore = r.HasMoreBefore
	}
	m.mu.RUnlock()

	m.resolveUnknownSenders(threadID)
	return m.copyMessages(threadID), hasMore, nil
}

func (m *Manager) persistState(cookiesMap map[string]string, userID int64, userName string, dev *securehistory.Device) error {
	m.mu.RLock()
	plat := m.platform
	ns := cloneNativeSession(m.nativeSession)
	ld := cloneLoginDevice(m.loginDevice)
	m.mu.RUnlock()
	return m.persistStateFull(cookiesMap, plat, ns, ld, userID, userName, dev)
}

func (m *Manager) persistStateFull(
	cookiesMap map[string]string,
	plat types.Platform,
	ns *types.NativeSession,
	ld *types.MessengerLoginDevice,
	userID int64,
	userName string,
	dev *securehistory.Device,
) error {
	m.persistStateMu.Lock()
	defer m.persistStateMu.Unlock()

	var rawDev, rawNS, rawLD json.RawMessage
	if dev != nil && dev.ID != "" {
		b, err := json.Marshal(dev)
		if err != nil {
			return fmt.Errorf("marshal history device: %w", err)
		}
		rawDev = b
	}
	if ns != nil && ns.AccessToken != "" {
		if b, err := json.Marshal(ns); err == nil {
			rawNS = b
		}
	}
	if ld != nil && ld.DeviceID != uuid.Nil {
		if b, err := json.Marshal(ld); err == nil {
			rawLD = b
		}
	}
	var platStr string
	if plat.IsValid() {
		platStr = plat.String()
	}
	m.mu.RLock()
	userEmail := m.userEmail
	m.mu.RUnlock()
	if err := m.store.Save(&store.State{
		Cookies:       cookiesMap,
		Platform:      platStr,
		NativeSession: rawNS,
		LoginDevice:   rawLD,
		UserID:        userID,
		UserName:      userName,
		UserEmail:     userEmail,
		HistoryDevice: rawDev,
	}); err != nil {
		return err
	}
	m.mu.Lock()
	m.lastSavedCookies = maps.Clone(cookiesMap)
	m.mu.Unlock()
	return nil
}

func (m *Manager) syncCookiesIfChanged() {
	m.mu.RLock()
	if !m.loggedIn || m.cli == nil {
		m.mu.RUnlock()
		return
	}
	cur := make(map[string]string)
	for k, v := range m.cli.GetCookies().GetAll() {
		if v != "" {
			cur[string(k)] = v
		}
	}
	same := maps.Equal(cur, m.lastSavedCookies)
	m.mu.RUnlock()
	if same || len(cur) == 0 {
		return
	}
	if err := m.persistManagerState(); err != nil {
		m.logger.Warn().Err(err).Msg("Failed to persist rotated cookies")
	}
}

func (m *Manager) persistManagerState() error {
	m.mu.RLock()
	cli := m.cli
	plat := m.platform
	ns := cloneNativeSession(m.nativeSession)
	ld := cloneLoginDevice(m.loginDevice)
	userID := m.userID
	userName := m.userName
	dev := m.historyDevice
	m.mu.RUnlock()

	persisted := make(map[string]string)
	if cli != nil {
		for k, v := range cli.GetCookies().GetAll() {
			persisted[string(k)] = v
		}
	}
	if len(persisted) == 0 {
		if existing, err := m.store.Load(); err == nil && existing != nil {
			persisted = existing.Cookies
		}
	}
	if len(persisted) == 0 {
		return nil
	}
	return m.persistStateFull(persisted, plat, ns, ld, userID, userName, dev)
}

// RestoreHistoryPIN unlocks Meta's Labyrinth/Vesta encrypted history backup using the 6-digit PIN.
func (m *Manager) RestoreHistoryPIN(ctx context.Context, pin string) error {
	pin = strings.TrimSpace(pin)
	if len(pin) != 6 {
		return fmt.Errorf("%w: PIN must be 6 digits", ErrBadInput)
	}
	for i := 0; i < 6; i++ {
		if pin[i] < '0' || pin[i] > '9' {
			return fmt.Errorf("%w: PIN must be 6 digits", ErrBadInput)
		}
	}

	m.pinRestoreMu.Lock()
	if m.pinRestoreInFlight {
		m.pinRestoreMu.Unlock()
		return fmt.Errorf("%w: PIN unlock already in progress", ErrBadInput)
	}
	m.pinRestoreInFlight = true
	m.pinRestoreMu.Unlock()
	defer func() {
		m.pinRestoreMu.Lock()
		m.pinRestoreInFlight = false
		m.pinRestoreMu.Unlock()
	}()

	m.mu.RLock()
	loggedIn := m.loggedIn
	cli := m.cli
	e2ee := m.e2eeCli
	e2eeReady := m.e2eeConnected
	alreadyEnrolled := m.historyDevice != nil && m.historyDevice.ID != ""
	userID := m.userID
	m.mu.RUnlock()

	if !loggedIn || cli == nil {
		return ErrNotLoggedIn
	}
	if alreadyEnrolled {
		return fmt.Errorf("%w: E2EE history is already unlocked", ErrBadInput)
	}
	if e2ee == nil || !e2eeReady || e2ee.Store == nil || e2ee.Store.IdentityKey == nil {
		deadline := time.Now().Add(12 * time.Second)
		for time.Now().Before(deadline) {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(250 * time.Millisecond):
			}
			m.mu.RLock()
			loggedIn = m.loggedIn
			cli = m.cli
			e2ee = m.e2eeCli
			e2eeReady = m.e2eeConnected
			alreadyEnrolled = m.historyDevice != nil && m.historyDevice.ID != ""
			userID = m.userID
			m.mu.RUnlock()
			if !loggedIn || cli == nil {
				return ErrNotLoggedIn
			}
			if alreadyEnrolled {
				return fmt.Errorf("%w: E2EE history is already unlocked", ErrBadInput)
			}
			if e2ee != nil && e2eeReady && e2ee.Store != nil && e2ee.Store.IdentityKey != nil {
				break
			}
		}
	}
	if e2ee == nil || !e2eeReady || e2ee.Store == nil || e2ee.Store.IdentityKey == nil {
		return fmt.Errorf("%w: wait until E2EE is connected first", ErrNotConnected)
	}

	failStep := func(step string, err error) error {
		m.logger.Warn().Err(err).Str("step", step).Msg("PIN history restore failed")
		return formatPINRestoreError(step, err)
	}

	sh := cli.GetSecureHistoryClient()
	backup, err := sh.GetBackup(ctx)
	if err != nil {
		return failStep("fetch backup info", err)
	}

	recovery, err := sh.RecoverPIN(ctx, backup, []byte(pin))
	if err != nil {
		return failStep("verify PIN", err)
	}

	virtual, err := sh.GetVirtualDevice(ctx, backup, userID, recovery.Code)
	if err != nil {
		return failStep("fetch virtual backup device", err)
	}
	epochs, err := virtual.DeriveEpochs()
	if err != nil {
		return failStep("derive backup epochs", err)
	}
	enrollment, err := virtual.PrepareDevice(backup.ID, sh.RegistrationID, e2ee.Store.IdentityKey, epochs)
	if err != nil {
		return failStep("prepare history device", err)
	}
	device, err := sh.AddDevice(ctx, enrollment)
	if err != nil {
		return failStep("enroll history device", err)
	}

	m.mu.Lock()
	m.historyDevice = device
	m.historyStatus = "enrolled"
	m.historyTried = make(map[int64]bool)
	m.e2eeCursors = make(map[int64]int64)
	m.e2eeHasMore = make(map[int64]bool)
	m.mu.Unlock()

	if err := m.persistManagerState(); err != nil {
		m.logger.Warn().Err(err).Msg("Failed to persist enrolled history device")
	}
	m.logger.Info().Str("history_device_id", device.ID).Msg("Enrolled Messenger encrypted history device")
	m.publishStatusLockedOut()
	go m.backfillMissingSnippets()
	return nil
}

func formatPINRestoreError(step string, err error) error {
	switch {
	case errors.Is(err, httpclient.ErrCheckpointRequired),
		errors.Is(err, httpclient.ErrChallengeRequired),
		errors.Is(err, httpclient.ErrAccountSuspended),
		errors.Is(err, httpclient.ErrConsentRequired):
		return errors.New("Facebook requested a security check — stop retrying PIN and verify your account on facebook.com first")
	case errors.Is(err, httpclient.ErrTokenInvalidated):
		return errors.New("Facebook session expired or blocked — verify on facebook.com and log in again")
	case errors.Is(err, httpclient.ErrRateLimited):
		return errors.New("Too many requests — wait a few minutes before trying PIN again")
	case errors.Is(err, securehistory.ErrNoPINBackup):
		return errors.New("no encrypted backup found on this account")
	case errors.Is(err, securehistory.ErrRecoveryUnavailable):
		return errors.New("PIN recovery unavailable for this session")
	}
	var recErr *securehistory.RecoveryError
	if errors.As(err, &recErr) && recErr.AttemptsRemaining != nil {
		if *recErr.AttemptsRemaining <= 0 {
			return errors.New("PIN backup locked (0 attempts remaining) — reset PIN in Facebook/Messenger settings")
		}
		return fmt.Errorf("wrong PIN (%d attempts remaining) — avoid repeated retries", *recErr.AttemptsRemaining)
	}
	return fmt.Errorf("%s: %w", step, err)
}

func isInvalidHistoryDeviceErr(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "archive device is not enrolled") ||
		strings.Contains(msg, "archive is no longer available") ||
		strings.Contains(msg, "belongs to a different backup") ||
		strings.Contains(msg, "archive server rejected")
}

func (m *Manager) loadEncryptedHistory(ctx context.Context, threadID int64, th *Thread, refreshLatest bool) ([]Message, bool, error) {
	m.mu.RLock()
	cli := m.cli
	e2ee := m.e2eeCli
	dev := m.historyDevice
	userID := m.userID
	var cursorTS int64
	if refreshLatest {
		cursorTS = time.Now().Add(time.Minute).UnixMilli()
	} else {
		cursorTS = m.e2eeCursors[threadID]
		if cursorTS <= 0 {
			if msgs := m.messages[threadID]; len(msgs) > 0 && msgs[0].TimestampMs > 0 {
				cursorTS = msgs[0].TimestampMs
			} else {
				cursorTS = time.Now().Add(time.Minute).UnixMilli()
			}
		}
	}
	m.historyTried[threadID] = true
	m.mu.RUnlock()

	if dev == nil || dev.ID == "" {
		return m.copyMessages(threadID), false, errors.New("unlock E2EE history with your 6-digit PIN first")
	}

	chatID := strconv.FormatInt(threadID, 10)
	isGroup := th != nil && th.ThreadType == int64(table.ENCRYPTED_OVER_WA_GROUP)

	fetchCtx, cancel := context.WithTimeout(ctx, fetchMessagesWait*2)
	defer cancel()
	page, err := cli.GetSecureHistoryClient().FetchMessages(fetchCtx, dev, chatID, true, cursorTS, 25)
	if err != nil {
		m.logger.Warn().Err(err).Int64("thread_id", threadID).Msg("Fetch E2EE archive failed")
		if isInvalidHistoryDeviceErr(err) {
			m.mu.Lock()
			m.historyDevice = nil
			m.historyStatus = "pin_required"
			m.mu.Unlock()
			go func() {
				if pErr := m.persistManagerState(); pErr != nil {
					m.logger.Warn().Err(pErr).Msg("Failed to persist reset history state")
				}
			}()
			m.publishStatusLockedOut()
		}
		return m.copyMessages(threadID), false, err
	}

	if page.Epochs != nil && len(page.Epochs.Edges) > 0 {
		updatedDev, epErr := dev.WithEpochs(page.Epochs)
		if epErr != nil {
			m.logger.Warn().Err(epErr).Int64("thread_id", threadID).Msg("Failed to update E2EE history epochs")
		} else {
			dev = updatedDev
			m.mu.Lock()
			m.historyDevice = dev
			m.mu.Unlock()
			go func() {
				if err := m.persistManagerState(); err != nil {
					m.logger.Warn().Err(err).Msg("Failed to persist updated history epochs")
				}
			}()
			go m.backfillMissingSnippets()
		}
	}

	decrypted := page.Decrypt(ctx, dev, chatID, userID, isGroup)
	m.logger.Info().Int64("thread_id", threadID).Int("raw_count", len(page.Messages)).Int("decrypted_count", len(decrypted)).Msg("Fetched E2EE archive page")

	hasMore := page.Range != nil && page.Range.HasMoreBefore != nil && *page.Range.HasMoreBefore
	nextTS := int64(0)
	if page.Range != nil {
		nextTS = page.Range.Before
	}
	if hasMore && (nextTS <= 0 || nextTS >= cursorTS) {
		hasMore = false
	}

	// Decode & download archived E2EE media outside m.mu using up to 4 workers.
	decodedMsgs := make([]*Message, len(decrypted))
	sem := make(chan struct{}, 4)
	var wg sync.WaitGroup
	for idx, dm := range decrypted {
		if dm == nil {
			continue
		}
		wg.Add(1)
		go func(i int, item *securehistory.DecryptedMessage) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			decodedMsgs[i] = m.decodeArchiveItem(ctx, cli, e2ee, threadID, userID, item)
		}(idx, dm)
	}
	wg.Wait()

	m.mu.Lock()
	for _, msg := range decodedMsgs {
		if msg != nil {
			msg.SenderName = m.resolveSenderNameLocked(msg.SenderID, msg.IsSelf, msg.SenderName)
			m.upsertMessageLocked(msg, false)
		}
	}
	if nextTS > 0 && (!refreshLatest || m.e2eeCursors[threadID] == 0) {
		m.e2eeCursors[threadID] = nextTS
	}
	if !refreshLatest || !m.e2eeHasMore[threadID] {
		m.e2eeHasMore[threadID] = hasMore
	}
	curMore := m.e2eeHasMore[threadID]
	m.mu.Unlock()

	go m.persistCacheSnapshot()
	return m.copyMessages(threadID), curMore, nil
}

func (m *Manager) decodeArchiveItem(
	ctx context.Context,
	cli *messagix.Client,
	e2ee *whatsmeow.Client,
	threadID, userID int64,
	dm *securehistory.DecryptedMessage,
) *Message {
	if dm == nil || dm.Message == nil || dm.Message.Message == nil {
		return nil
	}
	payload, ok := dm.Message.Message.GetPayload().(*waArmadilloBackupMessage.BackupMessage_EncryptedTransportMessage)
	if !ok {
		return nil
	}
	var app waMsgApplication.MessageApplication
	if err := proto.Unmarshal(payload.EncryptedTransportMessage, &app); err != nil {
		return nil
	}
	decoded, err := whatsmeow.DecodeFBApplication(&app)
	if err != nil {
		return nil
	}
	if ca := decoded.GetConsumerApplication().GetPayload().GetContent(); ca != nil && (ca.GetReactionMessage() != nil || ca.GetEditMessage() != nil) {
		return nil
	}
	meta := dm.Message.Message.GetMetadata()
	msgID := meta.GetMessageID()
	if msgID == "" {
		msgID = dm.ID
	}
	if msgID == "" {
		return nil
	}
	var archivePaths map[string]string
	if len(dm.Attachments) > 0 {
		archivePaths = make(map[string]string, len(dm.Attachments)+1)
		for _, att := range dm.Attachments {
			if att.URL == "" {
				continue
			}
			if att.ObjectID != "" {
				archivePaths[att.ObjectID] = att.URL
			}
			if len(dm.Attachments) == 1 {
				archivePaths["_single"] = att.URL
			}
		}
	}
	wa := m.extractWAContent(ctx, cli, e2ee, &decoded, archivePaths, msgID)
	text := wa.text
	if wa.isEmpty() {
		if len(dm.Attachments) > 0 {
			text = "[E2EE attachment]"
		} else {
			return nil
		}
	}
	senderID, _ := strconv.ParseInt(meta.GetSenderID(), 10, 64)
	ts := dm.Message.TimestampMS
	if ts <= 0 {
		ts = meta.GetTimestampMS()
	}
	reactions, editedText := extractArchiveSupplementals(dm, msgID)
	if editedText != "" {
		if (threadID == MetaAIMessengerID || senderID == MetaAIMessengerID) && senderID != userID {
			editedText = cleanAIMarkdown(editedText)
		}
		text = editedText
	}
	return &Message{
		ID:            msgID,
		ThreadID:      threadID,
		SenderID:      senderID,
		Text:          text,
		Kind:          wa.kind,
		CallType:      wa.callType,
		CallMissed:    wa.callMissed,
		FileName:      wa.fileName,
		FileSize:      wa.fileSize,
		FileMime:      wa.fileMime,
		FilePath:      wa.filePath,
		ImagePath:     wa.imagePath,
		LinkURL:       wa.linkURL,
		LinkTitle:     wa.linkTitle,
		LinkDesc:      wa.linkDesc,
		LinkImagePath: wa.linkImgPath,
		Reactions:     reactions,
		TimestampMs:   ts,
		IsSelf:        senderID != 0 && senderID == userID,
	}
}

func extractArchiveSupplementals(dm *securehistory.DecryptedMessage, parentMsgID string) (map[string]string, string) {
	if dm == nil || len(dm.Supplementals) == 0 {
		return nil, ""
	}
	type latestReact struct {
		ts    int64
		emoji string
	}
	byActor := make(map[string]latestReact)
	var latestEditText string
	var latestEditTS int64
	for _, sup := range dm.Supplementals {
		if sup == nil || sup.Message == nil {
			continue
		}
		payload, ok := sup.Message.GetPayload().(*waArmadilloBackupMessage.BackupMessage_EncryptedTransportMessage)
		if !ok {
			continue
		}
		var app waMsgApplication.MessageApplication
		if err := proto.Unmarshal(payload.EncryptedTransportMessage, &app); err != nil {
			continue
		}
		decoded, err := whatsmeow.DecodeFBApplication(&app)
		if err != nil {
			continue
		}
		content := decoded.GetConsumerApplication().GetPayload().GetContent()
		if content == nil {
			continue
		}
		meta := sup.Message.GetMetadata()
		ts := meta.GetTimestampMS()
		if ts == 0 {
			ts = sup.TimestampMS
		}
		if reaction := content.GetReactionMessage(); reaction != nil {
			if target := reaction.GetKey().GetID(); target != "" && target != parentMsgID {
				continue
			}
			actor := meta.GetSenderID()
			if actor == "" {
				continue
			}
			prev, exists := byActor[actor]
			emoji := reaction.GetText()
			if !exists || ts > prev.ts || (ts == prev.ts && emoji == "") {
				byActor[actor] = latestReact{ts: ts, emoji: emoji}
			}
			continue
		}
		if edit := content.GetEditMessage(); edit != nil {
			if target := edit.GetKey().GetID(); target != "" && target != parentMsgID {
				continue
			}
			edText := strings.TrimSpace(edit.GetMessage().GetText())
			if edText == "" {
				continue
			}
			if latestEditText == "" || ts >= latestEditTS {
				latestEditText = edText
				latestEditTS = ts
			}
		}
	}
	var out map[string]string
	if len(byActor) > 0 {
		out = make(map[string]string)
		for actor, r := range byActor {
			if r.emoji != "" {
				out[actor] = r.emoji
			}
		}
		if len(out) == 0 {
			out = nil
		}
	}
	return out, latestEditText
}

func (m *Manager) registerHistoryWaiter(threadID int64) chan struct{} {
	ch := make(chan struct{}, 1)
	m.mu.Lock()
	m.historyWaiters[threadID] = append(m.historyWaiters[threadID], ch)
	m.mu.Unlock()
	return ch
}

func (m *Manager) signalHistoryWaitersLocked(threadID int64) {
	waiters := m.historyWaiters[threadID]
	if len(waiters) == 0 {
		return
	}
	for _, ch := range waiters {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
	delete(m.historyWaiters, threadID)
}

func (m *Manager) copyMessages(threadID int64) []Message {
	m.mu.RLock()
	defer m.mu.RUnlock()
	msgs := m.messages[threadID]
	out := make([]Message, len(msgs))
	for i, msg := range msgs {
		out[i] = cloneMessage(msg)
	}
	return out
}

// Send sends a plain text message to either a standard or E2EE thread, with optional reply_to_id.
func (m *Manager) Send(ctx context.Context, threadID int64, text, replyToID string) (*Message, error) {
	text = strings.TrimSpace(text)
	replyToID = strings.TrimSpace(replyToID)
	if text == "" {
		return nil, fmt.Errorf("%w: text is required", ErrBadInput)
	}

	m.mu.RLock()
	if !m.loggedIn || m.cli == nil {
		m.mu.RUnlock()
		return nil, ErrNotLoggedIn
	}
	th := m.threads[threadID]
	isEncrypted := th != nil && th.Encrypted
	cli := m.cli
	userID := m.userID
	userName := m.userName
	var replySender, replyText string
	if replyToID != "" {
		for _, prev := range m.messages[threadID] {
			if prev != nil && prev.ID == replyToID {
				replySender = prev.SenderName
				replyText = messageSnippet(prev)
				break
			}
		}
		if replyText == "" {
			replyText = "[message]"
		}
	}
	m.mu.RUnlock()

	if isEncrypted {
		return m.sendE2EE(ctx, th, userID, userName, text, replyToID, replySender, replyText)
	}

	if err := cli.WaitUntilCanSendMessages(ctx, connectWaitTimeout); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrNotConnected, err)
	}

	otid := methods.GenerateEpochID()
	task := &socket.SendMessageTask{
		ThreadId:         threadID,
		Otid:             otid,
		Source:           table.MESSENGER_INBOX_IN_THREAD,
		InitiatingSource: table.FACEBOOK_INBOX,
		SendType:         table.TEXT,
		SyncGroup:        1,
		Text:             text,
	}
	if replyToID != "" {
		task.ReplyMetaData = &socket.ReplyMetaData{
			ReplyMessageId:  replyToID,
			ReplySourceType: 1,
		}
	}
	resp, err := cli.ExecuteTasks(ctx, task)
	if err != nil {
		return nil, fmt.Errorf("send message: %w", err)
	}

	otidStr := strconv.FormatInt(otid, 10)
	msgID := ""
	if resp != nil {
		for _, rep := range resp.LSReplaceOptimsiticMessage {
			if rep.OfflineThreadingId == otidStr {
				msgID = rep.MessageId
				break
			}
		}
		if msgID == "" {
			for _, failed := range resp.LSMarkOptimisticMessageFailed {
				return nil, fmt.Errorf("message rejected: %s", failed.Message)
			}
			for _, failed := range resp.LSHandleFailedTask {
				return nil, fmt.Errorf("task failed: %s", failed.Message)
			}
		}
	}
	if msgID == "" {
		msgID = "local." + otidStr
	}

	ts := time.Now().UnixMilli()
	if parsedTS, parseErr := methods.ParseMessageID(msgID); parseErr == nil && parsedTS > 0 {
		ts = parsedTS
	}

	msg := &Message{
		ID:            msgID,
		ThreadID:      threadID,
		SenderID:      userID,
		SenderName:    userName,
		Text:          text,
		ReplyToID:     replyToID,
		ReplyToSender: replySender,
		ReplyToText:   replyText,
		TimestampMs:   ts,
		IsSelf:        true,
	}

	m.mu.Lock()
	if m.threads[threadID] == nil && threadID > 0 {
		m.upsertThreadLocked(threadID, m.contacts[threadID], text, ts, 0, false, table.ONE_TO_ONE, nil, false)
	}
	m.upsertMessageLocked(msg, false)
	if resp != nil {
		m.ingestTableLocked(resp, false)
	}
	m.mu.Unlock()
	go m.persistCacheSnapshot()

	out := *msg
	return &out, nil
}

// SendMedia uploads a local photo or file and sends it to a standard or E2EE thread.
func (m *Manager) SendMedia(ctx context.Context, threadID int64, filePath string) (*Message, error) {
	return m.SendMediaWithOptions(ctx, threadID, filePath, false, 0)
}

// SendMediaWithOptions uploads a local photo, file, or voice note to a standard or E2EE thread.
func (m *Manager) SendMediaWithOptions(ctx context.Context, threadID int64, filePath string, isVoice bool, durationMS int) (*Message, error) {
	return m.sendMediaInternal(ctx, threadID, filePath, isVoice, durationMS, false)
}

func (m *Manager) sendMediaInternal(ctx context.Context, threadID int64, filePath string, isVoice bool, durationMS int, allowInternal bool) (*Message, error) {
	if threadID <= 0 {
		return nil, fmt.Errorf("%w: invalid thread id", ErrBadInput)
	}
	if !allowInternal {
		blockedDir := ""
		if m.store != nil {
			blockedDir = m.store.Dir()
		}
		if isBlockedOutgoingPath(filePath, blockedDir) {
			return nil, fmt.Errorf("%w: access to internal path is denied", ErrBadInput)
		}
	}
	media, err := readOutgoingMedia(filePath)
	if err != nil {
		return nil, err
	}
	if isVoice {
		media.isVoice = true
		media.durationMS = durationMS
		if !strings.HasPrefix(media.mimeType, "audio/") {
			media.mimeType = "audio/ogg"
		}
		media.fileName = "voice_note.ogg"
	}

	m.mu.RLock()
	if !m.loggedIn || m.cli == nil {
		m.mu.RUnlock()
		return nil, ErrNotLoggedIn
	}
	th := m.threads[threadID]
	isEncrypted := th != nil && th.Encrypted
	threadType := int64(0)
	if th != nil {
		threadType = th.ThreadType
	}
	cli := m.cli
	e2ee := m.e2eeCli
	e2eeReady := m.e2eeConnected
	nativeSession := m.nativeSession
	userID := m.userID
	userName := m.userName
	m.mu.RUnlock()

	var msgID string
	if isEncrypted {
		if e2ee == nil || !e2eeReady || !e2ee.IsConnected() {
			var waitErr error
			e2ee, waitErr = m.waitForE2EE(ctx, 8*time.Second)
			if waitErr != nil {
				return nil, waitErr
			}
		}
		mediaType := whatsmeow.MediaDocument
		if media.isImage {
			mediaType = whatsmeow.MediaImage
		} else if media.isVideo {
			mediaType = whatsmeow.MediaVideo
		} else if media.isVoice || strings.HasPrefix(media.mimeType, "audio/") {
			mediaType = whatsmeow.MediaAudio
		}
		up, upErr := e2ee.Upload(ctx, media.data, mediaType)
		if upErr != nil {
			return nil, fmt.Errorf("upload E2EE media: %w", upErr)
		}
		content, wrapErr := wrapOutgoingE2EEMedia(media, up)
		if wrapErr != nil {
			return nil, fmt.Errorf("wrap E2EE media: %w", wrapErr)
		}
		server := waTypes.MessengerServer
		if threadType == int64(table.ENCRYPTED_OVER_WA_GROUP) {
			server = waTypes.GroupServer
		}
		chatJID := waTypes.JID{
			User:   strconv.FormatInt(threadID, 10),
			Server: server,
		}
		msgID = strconv.FormatInt(methods.GenerateEpochID(), 10)
		waMsg := &waConsumerApplication.ConsumerApplication{
			Payload: &waConsumerApplication.ConsumerApplication_Payload{
				Payload: &waConsumerApplication.ConsumerApplication_Payload_Content{
					Content: &waConsumerApplication.ConsumerApplication_Content{
						Content: content,
					},
				},
			},
		}
		if _, err := m.sendFBMessageWithRetry(ctx, chatJID, waMsg, &waMsgApplication.MessageApplication_Metadata{}, whatsmeow.SendRequestExtra{
			ID: msgID,
		}); err != nil {
			return nil, fmt.Errorf("send E2EE media: %w", err)
		}
	} else {
		if err := cli.WaitUntilCanSendMessages(ctx, connectWaitTimeout); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrNotConnected, err)
		}
		var fbid int64
		if nativeSession != nil && nativeSession.AccessToken != "" {
			fbid, err = cli.GetHTTP().SendRUploadRequest(ctx, nativeSession, &httpclient.RUploadMedia{
				Filename:    media.fileName,
				MimeType:    media.mimeType,
				MediaData:   media.data,
				IsVoiceClip: media.isVoice,
				DurationMS:  media.durationMS,
			})
			if err != nil {
				return nil, fmt.Errorf("rupload media: %w", err)
			}
		} else {
			resp, upErr := cli.GetHTTP().SendMercuryUploadRequest(ctx, threadID, &httpclient.MercuryUploadMedia{
				Filename:    media.fileName,
				MimeType:    media.mimeType,
				MediaData:   media.data,
				IsVoiceClip: media.isVoice,
			})
			if upErr != nil {
				return nil, fmt.Errorf("mercury upload: %w", upErr)
			}
			if resp != nil && resp.Payload.RealMetadata != nil {
				fbid = resp.Payload.RealMetadata.GetFbId()
			}
		}
		if fbid == 0 {
			return nil, fmt.Errorf("upload succeeded without attachment fbid")
		}
		otid := methods.GenerateEpochID()
		resp, sendErr := cli.ExecuteTasks(ctx, &socket.SendMessageTask{
			ThreadId:         threadID,
			Otid:             otid,
			Source:           table.MESSENGER_INBOX_IN_THREAD,
			InitiatingSource: table.FACEBOOK_INBOX,
			SendType:         table.MEDIA,
			AttachmentFBIds:  []int64{fbid},
			SyncGroup:        1,
		})
		if sendErr != nil {
			return nil, fmt.Errorf("send media: %w", sendErr)
		}
		otidStr := strconv.FormatInt(otid, 10)
		if resp != nil {
			for _, rep := range resp.LSReplaceOptimsiticMessage {
				if rep.OfflineThreadingId == otidStr {
					msgID = rep.MessageId
					break
				}
			}
		}
		if msgID == "" {
			msgID = "local." + otidStr
		}
	}

	ts := time.Now().UnixMilli()
	msg := &Message{
		ID:          msgID,
		ThreadID:    threadID,
		SenderID:    userID,
		SenderName:  userName,
		TimestampMs: ts,
		IsSelf:      true,
	}
	dir := m.mediaDir()
	if media.isImage {
		if saved, err := saveMediaBytes(dir, "sent-"+msgID, media.mimeType, media.data); err == nil {
			msg.ImagePath = saved
		}
	} else {
		msg.Kind = "file"
		msg.FileName = media.fileName
		msg.FileSize = int64(len(media.data))
		msg.FileMime = media.mimeType
		if saved, err := saveFileBytes(dir, "sent-file-"+msgID, media.fileName, media.mimeType, media.data); err == nil {
			msg.FilePath = saved
		}
	}

	m.mu.Lock()
	m.upsertMessageLocked(msg, false)
	m.mu.Unlock()
	go m.persistCacheSnapshot()

	out := *msg
	return &out, nil
}

// MarkRead clears local unread state and syncs read receipt to Meta.
func (m *Manager) MarkRead(ctx context.Context, threadID int64) error {
	if threadID <= 0 {
		return fmt.Errorf("%w: invalid thread id", ErrBadInput)
	}
	m.mu.Lock()
	if !m.loggedIn {
		m.mu.Unlock()
		return ErrNotLoggedIn
	}
	th, ok := m.threads[threadID]
	if !ok {
		m.mu.Unlock()
		return ErrThreadNotFound
	}
	watermark := th.LastActivityMs
	for _, msg := range m.messages[threadID] {
		if msg != nil && msg.TimestampMs > watermark {
			watermark = msg.TimestampMs
		}
	}
	if watermark <= 0 {
		watermark = time.Now().UnixMilli()
	}
	if th.UnreadCount != 0 {
		th.UnreadCount = 0
		cp := *th
		m.pushEventLocked(Event{Type: "thread_update", ThreadID: th.ID, Thread: &cp})
	}
	isEncrypted := th.Encrypted
	cli := m.cli
	connected := m.connected
	m.mu.Unlock()

	go m.persistCacheSnapshot()

	if connected && cli != nil {
		sg := int64(1)
		if isEncrypted {
			sg = 95
		}
		if _, err := cli.ExecuteTasks(ctx, &socket.ThreadMarkReadTask{
			ThreadId:            threadID,
			LastReadWatermarkTs: watermark,
			SyncGroup:           sg,
		}); err != nil {
			m.logger.Warn().Err(err).Int64("thread_id", threadID).Msg("MarkRead task failed")
			return fmt.Errorf("mark read: %w", err)
		}
	}
	return nil
}

// React toggles or sets a reaction emoji on a message and syncs to Meta.
func (m *Manager) React(ctx context.Context, threadID int64, messageID, emoji string) error {
	messageID = strings.TrimSpace(messageID)
	emoji = strings.TrimSpace(emoji)
	if threadID <= 0 || messageID == "" {
		return fmt.Errorf("%w: thread_id and message_id are required", ErrBadInput)
	}

	m.mu.Lock()
	if !m.loggedIn {
		m.mu.Unlock()
		return ErrNotLoggedIn
	}
	th, ok := m.threads[threadID]
	if !ok {
		m.mu.Unlock()
		return ErrThreadNotFound
	}
	var targetMsg *Message
	for _, msg := range m.messages[threadID] {
		if msg != nil && msg.ID == messageID {
			targetMsg = msg
			break
		}
	}
	actorID := m.userID
	actorStr := strconv.FormatInt(actorID, 10)
	if actorID == 0 {
		actorStr = "self"
	}
	applied := emoji
	if targetMsg != nil && applied != "" && targetMsg.Reactions[actorStr] == applied {
		applied = ""
	}
	targetIsSelf := targetMsg != nil && targetMsg.IsSelf
	targetSenderID := int64(0)
	if targetMsg != nil {
		targetSenderID = targetMsg.SenderID
	}
	m.applyReactionLocked(threadID, messageID, actorStr, applied, true)
	isEncrypted := th.Encrypted
	threadType := th.ThreadType
	cli := m.cli
	connected := m.connected
	m.mu.Unlock()

	go m.persistCacheSnapshot()

	if !connected {
		return nil
	}
	if isEncrypted {
		server := waTypes.MessengerServer
		if threadType == int64(table.ENCRYPTED_OVER_WA_GROUP) {
			server = waTypes.GroupServer
		}
		chatJID := waTypes.JID{
			User:   strconv.FormatInt(threadID, 10),
			Server: server,
		}
		key := &waCommon.MessageKey{
			RemoteJID: proto.String(chatJID.String()),
			FromMe:    proto.Bool(targetIsSelf),
			ID:        proto.String(messageID),
		}
		if server == waTypes.GroupServer && !targetIsSelf && targetSenderID > 0 {
			part := waTypes.JID{User: strconv.FormatInt(targetSenderID, 10), Server: waTypes.MessengerServer}.String()
			key.Participant = proto.String(part)
		}
		nowMs := time.Now().UnixMilli()
		waMsg := &waConsumerApplication.ConsumerApplication{
			Payload: &waConsumerApplication.ConsumerApplication_Payload{
				Payload: &waConsumerApplication.ConsumerApplication_Payload_Content{
					Content: &waConsumerApplication.ConsumerApplication_Content{
						Content: &waConsumerApplication.ConsumerApplication_Content_ReactionMessage{
							ReactionMessage: &waConsumerApplication.ConsumerApplication_ReactionMessage{
								Key:               key,
								Text:              proto.String(applied),
								SenderTimestampMS: proto.Int64(nowMs),
							},
						},
					},
				},
			},
		}
		reactID := strconv.FormatInt(methods.GenerateEpochID()&^(0x1f<<17), 10)
		if _, err := m.sendFBMessageWithRetry(ctx, chatJID, waMsg, nil, whatsmeow.SendRequestExtra{
			ID: reactID,
		}); err != nil {
			m.logger.Warn().Err(err).Int64("thread_id", threadID).Str("message_id", messageID).Msg("Send E2EE reaction failed")
			return fmt.Errorf("send E2EE reaction: %w", err)
		}
		m.logger.Info().Int64("thread_id", threadID).Str("message_id", messageID).Str("emoji", applied).Bool("e2ee", true).Msg("Sent reaction")
		return nil
	}

	if cli == nil {
		return nil
	}
	if err := cli.WaitUntilCanSendMessages(ctx, connectWaitTimeout); err != nil {
		return fmt.Errorf("%w: %v", ErrNotConnected, err)
	}
	task := &socket.SendReactionTask{
		ThreadKey:       threadID,
		TimestampMs:     time.Now().UnixMilli(),
		MessageID:       messageID,
		ActorID:         actorID,
		Reaction:        applied,
		SyncGroup:       1,
		SendAttribution: table.MESSENGER_INBOX_IN_THREAD,
	}
	if _, err := cli.ExecuteTasks(ctx, task); err != nil {
		m.logger.Warn().Err(err).Int64("thread_id", threadID).Str("message_id", messageID).Msg("Send reaction task failed")
		return fmt.Errorf("send reaction: %w", err)
	}
	m.logger.Info().Int64("thread_id", threadID).Str("message_id", messageID).Str("emoji", applied).Bool("e2ee", false).Msg("Sent reaction")
	return nil
}

// Unsend revokes/unsends a previously sent message and updates local state immediately.
func (m *Manager) Unsend(ctx context.Context, threadID int64, messageID string) error {
	messageID = strings.TrimSpace(messageID)
	if threadID <= 0 || messageID == "" {
		return fmt.Errorf("%w: thread_id and message_id are required", ErrBadInput)
	}
	m.mu.Lock()
	if !m.loggedIn {
		m.mu.Unlock()
		return ErrNotLoggedIn
	}
	th, ok := m.threads[threadID]
	if !ok {
		m.mu.Unlock()
		return ErrThreadNotFound
	}
	for _, msg := range m.messages[threadID] {
		if msg != nil && msg.ID == messageID {
			msg.Text = "Message unsent"
			msg.Kind = "unsent"
			msg.CallType = ""
			msg.CallMissed = false
			msg.FileName = ""
			msg.FileSize = 0
			msg.FileMime = ""
			msg.FilePath = ""
			msg.ImagePath = ""
			msg.LinkURL = ""
			msg.LinkTitle = ""
			msg.LinkDesc = ""
			msg.LinkImagePath = ""
			msg.ReplyToID = ""
			msg.ReplyToSender = ""
			msg.ReplyToText = ""
			msg.Reactions = nil
			cp := cloneMessage(msg)
			m.pushEventLocked(Event{Type: "message", ThreadID: threadID, Message: &cp})
			break
		}
	}
	isEncrypted := th.Encrypted
	threadType := th.ThreadType
	cli := m.cli
	connected := m.connected
	m.mu.Unlock()

	go m.persistCacheSnapshot()

	if !connected {
		return nil
	}
	if isEncrypted {
		server := waTypes.MessengerServer
		if threadType == int64(table.ENCRYPTED_OVER_WA_GROUP) {
			server = waTypes.GroupServer
		}
		chatJID := waTypes.JID{
			User:   strconv.FormatInt(threadID, 10),
			Server: server,
		}
		waMsg := &waConsumerApplication.ConsumerApplication{
			Payload: &waConsumerApplication.ConsumerApplication_Payload{
				Payload: &waConsumerApplication.ConsumerApplication_Payload_ApplicationData{
					ApplicationData: &waConsumerApplication.ConsumerApplication_ApplicationData{
						ApplicationContent: &waConsumerApplication.ConsumerApplication_ApplicationData_Revoke{
							Revoke: &waConsumerApplication.ConsumerApplication_RevokeMessage{
								Key: &waCommon.MessageKey{
									RemoteJID: proto.String(chatJID.String()),
									FromMe:    proto.Bool(true),
									ID:        proto.String(messageID),
								},
							},
						},
					},
				},
			},
		}
		revokeID := strconv.FormatInt(methods.GenerateEpochID(), 10)
		if _, err := m.sendFBMessageWithRetry(ctx, chatJID, waMsg, &waMsgApplication.MessageApplication_Metadata{}, whatsmeow.SendRequestExtra{
			ID: revokeID,
		}); err != nil {
			m.logger.Warn().Err(err).Int64("thread_id", threadID).Str("message_id", messageID).Msg("Send E2EE unsend failed")
			return fmt.Errorf("unsend E2EE: %w", err)
		}
		return nil
	}
	if cli == nil {
		return nil
	}
	if _, err := cli.ExecuteTasks(ctx, &socket.DeleteMessageTask{MessageId: messageID}); err != nil {
		m.logger.Warn().Err(err).Int64("thread_id", threadID).Str("message_id", messageID).Msg("Unsend task failed")
		return fmt.Errorf("unsend: %w", err)
	}
	return nil
}

// EditMessage edits a previously sent self text message.
func (m *Manager) EditMessage(ctx context.Context, threadID int64, messageID, newText string) error {
	messageID = strings.TrimSpace(messageID)
	newText = strings.TrimSpace(newText)
	if threadID <= 0 || messageID == "" || newText == "" {
		return fmt.Errorf("%w: thread_id, message_id, and text are required", ErrBadInput)
	}
	m.mu.Lock()
	if !m.loggedIn {
		m.mu.Unlock()
		return ErrNotLoggedIn
	}
	th, ok := m.threads[threadID]
	if !ok {
		m.mu.Unlock()
		return ErrThreadNotFound
	}
	var target *Message
	for _, msg := range m.messages[threadID] {
		if msg != nil && msg.ID == messageID {
			target = msg
			break
		}
	}
	if target == nil {
		m.mu.Unlock()
		return fmt.Errorf("%w: message not found", ErrBadInput)
	}
	if !target.IsSelf || target.Kind == "unsent" {
		m.mu.Unlock()
		return fmt.Errorf("%w: only active self messages can be edited", ErrBadInput)
	}
	oldText := target.Text
	target.Text = newText
	m.refreshThreadSnippetFromMsgLocked(target, true)
	cp := cloneMessage(target)
	m.pushEventLocked(Event{Type: "message", ThreadID: threadID, Message: &cp})
	isEncrypted := th.Encrypted
	threadType := th.ThreadType
	cli := m.cli
	connected := m.connected
	m.mu.Unlock()

	if !connected {
		go m.persistCacheSnapshot()
		return nil
	}

	var sendErr error
	if isEncrypted {
		server := waTypes.MessengerServer
		if threadType == int64(table.ENCRYPTED_OVER_WA_GROUP) {
			server = waTypes.GroupServer
		}
		chatJID := waTypes.JID{
			User:   strconv.FormatInt(threadID, 10),
			Server: server,
		}
		waMsg := &waConsumerApplication.ConsumerApplication{
			Payload: &waConsumerApplication.ConsumerApplication_Payload{
				Payload: &waConsumerApplication.ConsumerApplication_Payload_Content{
					Content: &waConsumerApplication.ConsumerApplication_Content{
						Content: &waConsumerApplication.ConsumerApplication_Content_EditMessage{
							EditMessage: &waConsumerApplication.ConsumerApplication_EditMessage{
								Key: &waCommon.MessageKey{
									RemoteJID: proto.String(chatJID.String()),
									FromMe:    proto.Bool(true),
									ID:        proto.String(messageID),
								},
								Message:     &waCommon.MessageText{Text: proto.String(newText)},
								TimestampMS: proto.Int64(time.Now().UnixMilli()),
							},
						},
					},
				},
			},
		}
		editID := strconv.FormatInt(methods.GenerateEpochID(), 10)
		_, sendErr = m.sendFBMessageWithRetry(ctx, chatJID, waMsg, &waMsgApplication.MessageApplication_Metadata{}, whatsmeow.SendRequestExtra{ID: editID})
	} else if cli != nil {
		_, sendErr = cli.ExecuteTasks(ctx, &socket.EditMessageTask{
			MessageID: messageID,
			Text:      newText,
		})
	}
	if sendErr != nil {
		m.mu.Lock()
		if target.Text == newText {
			target.Text = oldText
			m.refreshThreadSnippetFromMsgLocked(target, true)
			rev := cloneMessage(target)
			m.pushEventLocked(Event{Type: "message", ThreadID: threadID, Message: &rev})
		}
		m.mu.Unlock()
		return fmt.Errorf("edit message: %w", sendErr)
	}
	go m.persistCacheSnapshot()
	return nil
}

// ForwardMessage forwards a message (text and/or cached media) to targetThreadID.
func (m *Manager) ForwardMessage(ctx context.Context, fromThreadID int64, messageID string, toThreadID int64) error {
	messageID = strings.TrimSpace(messageID)
	if fromThreadID <= 0 || toThreadID <= 0 || messageID == "" {
		return fmt.Errorf("%w: valid source, target, and message_id are required", ErrBadInput)
	}
	m.mu.RLock()
	if !m.loggedIn {
		m.mu.RUnlock()
		return ErrNotLoggedIn
	}
	var src *Message
	for _, msg := range m.messages[fromThreadID] {
		if msg != nil && msg.ID == messageID {
			cp := cloneMessage(msg)
			src = &cp
			break
		}
	}
	m.mu.RUnlock()
	if src == nil || src.Kind == "unsent" {
		return fmt.Errorf("%w: message cannot be forwarded", ErrBadInput)
	}
	mediaPath := src.ImagePath
	if mediaPath == "" {
		mediaPath = src.FilePath
	}
	if mediaPath != "" {
		if _, err := m.sendMediaInternal(ctx, toThreadID, mediaPath, false, 0, true); err != nil {
			return err
		}
	}
	text := strings.TrimSpace(src.Text)
	if text == "" || isMediaPlaceholder(text) {
		if mediaPath != "" {
			return nil
		}
		text = firstNonEmpty(src.LinkURL, src.LinkTitle, src.FileName)
	}
	if text == "" {
		return fmt.Errorf("%w: nothing to forward", ErrBadInput)
	}
	_, err := m.Send(ctx, toThreadID, text, "")
	return err
}

// SearchContacts searches local contacts/threads and live Messenger search when connected.
func (m *Manager) SearchContacts(ctx context.Context, query string) ([]ContactView, error) {
	q := strings.ToLower(strings.TrimSpace(query))
	m.mu.RLock()
	if !m.loggedIn {
		m.mu.RUnlock()
		return nil, ErrNotLoggedIn
	}
	cli := m.cli
	connected := m.connected
	userID := m.userID
	byID := make(map[int64]ContactView)
	addContact := func(id int64, name, avatar string) {
		name = strings.TrimSpace(name)
		if id <= 0 || id == userID || name == "" {
			return
		}
		if q != "" && !strings.Contains(strings.ToLower(name), q) && !strings.Contains(strconv.FormatInt(id, 10), q) {
			return
		}
		if cur, exists := byID[id]; !exists || (cur.AvatarPath == "" && avatar != "") {
			byID[id] = ContactView{ID: id, Name: name, AvatarPath: avatar}
		}
	}
	for id, name := range m.contacts {
		av := ""
		if th := m.threads[id]; th != nil {
			av = th.AvatarPath
		}
		addContact(id, name, av)
	}
	for _, th := range m.threads {
		if th == nil {
			continue
		}
		if th.ThreadType == 0 || table.ThreadType(th.ThreadType).IsOneToOne() {
			addContact(th.ID, th.Name, th.AvatarPath)
		}
	}
	addContact(MetaAIMessengerID, "Meta AI", "")
	m.mu.RUnlock()

	if q != "" && connected && cli != nil {
		searchCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
		resp, err := cli.ExecuteTasks(searchCtx, &socket.SearchUserTask{
			Query: strings.TrimSpace(query),
			SupportedTypes: []table.SearchType{
				table.SearchTypeContact, table.SearchTypeGroup, table.SearchTypePage, table.SearchTypeNonContact,
				table.SearchTypeAIBot,
				table.SearchTypeIGContactFollowing, table.SearchTypeIGContactNonFollowing,
				table.SearchTypeIGNonContactFollowing, table.SearchTypeIGNonContactNonFollowing,
				table.SearchTypeCommunityMessagingThread,
			},
			SurfaceType: 5,
		})
		cancel()
		if err == nil && resp != nil {
			m.mu.Lock()
			for _, sr := range resp.LSInsertSearchResult {
				if sr == nil {
					continue
				}
				id := sr.GetFBID()
				if id <= 0 {
					id, _ = strconv.ParseInt(sr.ResultId, 10, 64)
				}
				name := strings.TrimSpace(sr.GetName())
				if id <= 0 || id == userID || name == "" {
					continue
				}
				if m.contacts[id] == "" {
					m.contacts[id] = name
				}
				if _, exists := byID[id]; !exists {
					av := ""
					if th := m.threads[id]; th != nil {
						av = th.AvatarPath
					}
					byID[id] = ContactView{ID: id, Name: name, AvatarPath: av}
				}
			}
			m.mu.Unlock()
		}
	}

	out := make([]ContactView, 0, len(byID))
	for _, c := range byID {
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool {
		li := strings.ToLower(out[i].Name)
		lj := strings.ToLower(out[j].Name)
		if li != lj {
			return li < lj
		}
		return out[i].ID < out[j].ID
	})
	if len(out) > 60 {
		out = out[:60]
	}
	return out, nil
}

// SetTyping updates typing presence for a thread.
func (m *Manager) SetTyping(ctx context.Context, threadID int64, typing bool) error {
	if threadID <= 0 {
		return fmt.Errorf("%w: invalid thread id", ErrBadInput)
	}
	m.mu.RLock()
	if !m.loggedIn {
		m.mu.RUnlock()
		return ErrNotLoggedIn
	}
	th := m.threads[threadID]
	isEncrypted := th != nil && th.Encrypted
	threadType := int64(0)
	if th != nil {
		threadType = th.ThreadType
	}
	cli := m.cli
	e2ee := m.e2eeCli
	e2eeReady := m.e2eeConnected
	connected := m.connected
	m.mu.RUnlock()

	if !connected {
		return nil
	}
	if isEncrypted {
		if e2ee == nil || !e2eeReady {
			return nil
		}
		server := waTypes.MessengerServer
		if threadType == int64(table.ENCRYPTED_OVER_WA_GROUP) {
			server = waTypes.GroupServer
		}
		chatJID := waTypes.JID{
			User:   strconv.FormatInt(threadID, 10),
			Server: server,
		}
		state := waTypes.ChatPresencePaused
		if typing {
			state = waTypes.ChatPresenceComposing
		}
		_ = e2ee.SendChatPresence(ctx, chatJID, state, waTypes.ChatPresenceMediaText)
		return nil
	}
	if cli == nil {
		return nil
	}
	isGroup := int64(0)
	if !table.ThreadType(threadType).IsOneToOne() && threadType != 0 {
		isGroup = 1
	}
	isTyping := int64(0)
	if typing {
		isTyping = 1
	}
	_, _ = cli.ExecuteTasks(ctx, &socket.UpdatePresenceTask{
		ThreadKey:     threadID,
		IsGroupThread: isGroup,
		IsTyping:      isTyping,
		SyncGroup:     1,
		ThreadType:    threadType,
	})
	return nil
}

// Logs returns recent daemon log lines.
func (m *Manager) Logs() string {
	if m.logs == nil {
		return ""
	}
	return m.logs.String()
}

func isRetryableE2EESendErr(parentCtx context.Context, err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, whatsmeow.ErrMessageTimedOut) ||
		errors.Is(err, whatsmeow.ErrNotConnected) ||
		errors.Is(err, whatsmeow.ErrIQTimedOut) {
		return true
	}
	msg := strings.ToLower(err.Error())
	if strings.Contains(msg, "timed out waiting for message send response") ||
		strings.Contains(msg, "websocket not connected") ||
		strings.Contains(msg, "not connected") ||
		strings.Contains(msg, "use of closed network connection") ||
		strings.Contains(msg, "connection reset") ||
		strings.Contains(msg, "broken pipe") ||
		strings.Contains(msg, "eof") {
		return true
	}
	if errors.Is(err, context.DeadlineExceeded) && (parentCtx == nil || parentCtx.Err() == nil) {
		return true
	}
	return false
}

func (m *Manager) waitForE2EE(ctx context.Context, timeout time.Duration) (*whatsmeow.Client, error) {
	deadline := time.After(timeout)
	ticker := time.NewTicker(150 * time.Millisecond)
	defer ticker.Stop()

	triggeredConnect := false
	for {
		m.mu.RLock()
		e2ee := m.e2eeCli
		ready := m.e2eeConnected
		status := m.e2eeStatus
		loggedIn := m.loggedIn
		cli := m.cli
		m.mu.RUnlock()

		if e2ee != nil && ready && e2ee.IsConnected() {
			return e2ee, nil
		}
		if loggedIn && cli != nil && !triggeredConnect {
			if e2ee == nil {
				triggeredConnect = true
				go m.connectE2EE()
			} else if !e2ee.IsConnected() &&
				status != "connecting" &&
				status != "reconnecting" &&
				status != "registering" &&
				status != "re-registering" {
				triggeredConnect = true
				go m.ReconnectE2EE()
			}
		}

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-deadline:
			return nil, fmt.Errorf("%w: E2EE connection not ready", ErrNotConnected)
		case <-ticker.C:
		}
	}
}

func (m *Manager) sendFBMessageWithRetry(
	ctx context.Context,
	chatJID waTypes.JID,
	waMsg *waConsumerApplication.ConsumerApplication,
	appMeta *waMsgApplication.MessageApplication_Metadata,
	extra whatsmeow.SendRequestExtra,
) (whatsmeow.SendResponse, error) {
	e2ee, err := m.waitForE2EE(ctx, 8*time.Second)
	if err != nil {
		return whatsmeow.SendResponse{}, err
	}
	attemptCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	resp, sendErr := e2ee.SendFBMessage(attemptCtx, chatJID, waMsg, appMeta, extra)
	cancel()
	if sendErr == nil || !isRetryableE2EESendErr(ctx, sendErr) {
		return resp, sendErr
	}

	m.logger.Warn().
		Err(sendErr).
		Stringer("chat_jid", chatJID).
		Str("msg_id", extra.ID).
		Msg("E2EE send timed out or disconnected, reconnecting and retrying once")
	m.ReconnectE2EE()

	e2ee2, waitErr := m.waitForE2EE(ctx, 12*time.Second)
	if waitErr != nil {
		return whatsmeow.SendResponse{}, sendErr
	}
	retryCtx, cancel2 := context.WithTimeout(ctx, 12*time.Second)
	defer cancel2()
	return e2ee2.SendFBMessage(retryCtx, chatJID, waMsg, appMeta, extra)
}

func (m *Manager) sendE2EE(
	ctx context.Context,
	th *Thread,
	userID int64,
	userName string,
	text string,
	replyToID string,
	replySender string,
	replyText string,
) (*Message, error) {
	server := waTypes.MessengerServer
	if th.ThreadType == int64(table.ENCRYPTED_OVER_WA_GROUP) {
		server = waTypes.GroupServer
	}
	chatJID := waTypes.JID{
		User:   strconv.FormatInt(th.ID, 10),
		Server: server,
	}
	msgID := strconv.FormatInt(methods.GenerateEpochID(), 10)
	waMsg := &waConsumerApplication.ConsumerApplication{
		Payload: &waConsumerApplication.ConsumerApplication_Payload{
			Payload: &waConsumerApplication.ConsumerApplication_Payload_Content{
				Content: &waConsumerApplication.ConsumerApplication_Content{
					Content: &waConsumerApplication.ConsumerApplication_Content_MessageText{
						MessageText: &waCommon.MessageText{
							Text: proto.String(text),
						},
					},
				},
			},
		},
	}
	appMeta := &waMsgApplication.MessageApplication_Metadata{}
	if replyToID != "" {
		appMeta.QuotedMessage = &waMsgApplication.MessageApplication_Metadata_QuotedMessage{
			StanzaID:  proto.String(replyToID),
			RemoteJID: proto.String(chatJID.String()),
		}
	}
	m.logger.Info().Stringer("chat_jid", chatJID).Int64("thread_type", th.ThreadType).Msg("Sending E2EE message")
	resp, err := m.sendFBMessageWithRetry(ctx, chatJID, waMsg, appMeta, whatsmeow.SendRequestExtra{
		ID: msgID,
	})
	if err != nil {
		m.logger.Err(err).Stringer("chat_jid", chatJID).Msg("SendFBMessage failed")
		return nil, fmt.Errorf("send E2EE message (%s): %w", chatJID.String(), err)
	}
	ts := resp.Timestamp.UnixMilli()
	if ts <= 0 {
		ts = time.Now().UnixMilli()
	}
	msg := &Message{
		ID:            msgID,
		ThreadID:      th.ID,
		SenderID:      userID,
		SenderName:    userName,
		Text:          text,
		ReplyToID:     replyToID,
		ReplyToSender: replySender,
		ReplyToText:   replyText,
		TimestampMs:   ts,
		IsSelf:        true,
	}
	m.mu.Lock()
	m.upsertMessageLocked(msg, false)
	m.mu.Unlock()
	go m.persistCacheSnapshot()

	out := *msg
	return &out, nil
}

func (m *Manager) setE2EEState(connected bool, status string) {
	m.mu.Lock()
	m.e2eeConnected = connected
	m.e2eeStatus = status
	m.mu.Unlock()
	m.publishStatusLockedOut()
}

// ReconnectE2EE disconnects any existing E2EE client and restarts E2EE registration/connection.
func (m *Manager) ReconnectE2EE() {
	m.mu.Lock()
	e2ee := m.e2eeCli
	m.e2eeCli = nil
	m.e2eeConnected = false
	m.e2eeStatus = "reconnecting"
	m.mu.Unlock()
	if e2ee != nil {
		e2ee.Disconnect()
	}
	m.publishStatusLockedOut()
	go m.connectE2EE()
}

func (m *Manager) connectE2EE() {
	m.e2eeMu.Lock()
	defer m.e2eeMu.Unlock()

	m.mu.RLock()
	cli := m.cli
	userID := m.userID
	existing := m.e2eeCli
	loggedIn := m.loggedIn
	m.mu.RUnlock()

	if !loggedIn || cli == nil || existing != nil || userID == 0 {
		return
	}

	ctx := context.Background()
	waLogger := waLog.Zerolog(m.logger.With().Str("component", "whatsmeow").Logger())
	dev, isNew, err := m.waStore.LoadOrCreateDevice(waLogger)
	if err != nil {
		m.logger.Err(err).Msg("Failed to load or create E2EE device")
		m.setE2EEState(false, "error: store: "+err.Error())
		return
	}
	if dev.FacebookUUID == uuid.Nil {
		dev.FacebookUUID = uuid.New()
	}
	cli.SetDevice(dev)

	if isNew || dev.ID == nil || dev.ID.IsEmpty() {
		m.logger.Info().Msg("Registering new E2EE device")
		m.setE2EEState(false, "registering")
		regCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
		err = cli.RegisterE2EE(regCtx, userID)
		cancel()
		if err != nil {
			m.logger.Err(err).Msg("Failed to register E2EE device")
			m.setE2EEState(false, "error: register: "+err.Error())
			return
		}
		if err = dev.Save(ctx); err != nil {
			m.logger.Err(err).Msg("Failed to save E2EE device")
			m.setE2EEState(false, "error: save device: "+err.Error())
			return
		}
	}

	cli.E2EELogger = newWACallProbeLogger(m.logger)
	e2eeCli, err := cli.PrepareE2EEClient()
	if err != nil {
		m.logger.Err(err).Msg("Failed to prepare E2EE client")
		m.setE2EEState(false, "error: prepare: "+err.Error())
		return
	}
	e2eeCli.AddEventHandler(m.handleWAEvent)

	m.mu.Lock()
	if m.cli != cli || !m.loggedIn {
		m.mu.Unlock()
		return
	}
	m.e2eeCli = e2eeCli
	m.e2eeStatus = "connecting"
	m.mu.Unlock()
	m.publishStatusLockedOut()

	if err = e2eeCli.Connect(); err != nil {
		m.logger.Err(err).Msg("Failed to connect E2EE socket")
		m.mu.Lock()
		m.e2eeCli = nil
		m.mu.Unlock()
		m.setE2EEState(false, "error: connect: "+err.Error())
	}
}

func (m *Manager) handleWAEvent(rawEvt any) {
	switch evt := rawEvt.(type) {
	case *events.Connected:
		m.mu.Lock()
		m.e2eeConnected = true
		m.e2eeStatus = "connected"
		m.e2eeResetTried = false
		m.presenceSubscribed = make(map[int64]bool)
		e2ee := m.e2eeCli
		var recentThreads []*Thread
		for _, th := range m.threads {
			if th.ThreadType == 0 || table.ThreadType(th.ThreadType).IsOneToOne() {
				cp := *th
				recentThreads = append(recentThreads, &cp)
			}
		}
		m.mu.Unlock()
		sort.Slice(recentThreads, func(i, j int) bool {
			return recentThreads[i].LastActivityMs > recentThreads[j].LastActivityMs
		})
		if len(recentThreads) > 15 {
			recentThreads = recentThreads[:15]
		}
		m.logger.Info().Msg("E2EE socket connected, sending available presence")
		if e2ee != nil {
			go func(targets []*Thread) {
				if err := e2ee.SendPresence(context.Background(), waTypes.PresenceAvailable); err != nil {
					m.logger.Warn().Err(err).Msg("Failed to send E2EE available presence")
					return
				}
				for _, th := range targets {
					m.subscribePresenceForThread(th.ID)
				}
			}(recentThreads)
		}
		m.publishStatusLockedOut()
	case *events.OfflineSyncCompleted:
		m.logger.Info().Int("count", evt.Count).Msg("E2EE offline sync completed")
	case *events.UndecryptableMessage:
		m.logger.Warn().
			Stringer("chat", evt.Info.Chat).
			Stringer("sender", evt.Info.Sender).
			Str("id", evt.Info.ID).
			Bool("unavailable", evt.IsUnavailable).
			Str("unavailable_type", string(evt.UnavailableType)).
			Msg("E2EE undecryptable message")
	case *events.Disconnected:
		m.logger.Warn().Msg("E2EE socket disconnected")
		m.setE2EEState(false, "disconnected")
	case *events.CATRefreshError:
		errText := "CAT refresh failed"
		if evt.Error != nil {
			errText = evt.Error.Error()
		}
		m.logger.Warn().Str("err", errText).Msg("E2EE CATRefreshError")
		m.setE2EEState(false, "error: CAT: "+errText)
	case *events.LoggedOut:
		desc := evt.PermanentDisconnectDescription()
		m.logger.Warn().Str("reason", desc).Msg("E2EE LoggedOut")
		m.setE2EEState(false, "error: logged out: "+desc)
	case *events.ConnectFailure:
		m.mu.Lock()
		m.e2eeConnected = false
		tried := m.e2eeResetTried
		if (evt.Reason == events.ConnectFailureNotFound || evt.Reason == events.ConnectFailureClientUnknown) && !tried {
			m.e2eeResetTried = true
			e2ee := m.e2eeCli
			m.e2eeCli = nil
			m.e2eeStatus = "re-registering"
			m.mu.Unlock()
			if e2ee != nil {
				e2ee.Disconnect()
			}
			_ = m.waStore.Clear()
			m.publishStatusLockedOut()
			go m.connectE2EE()
			return
		}
		desc := evt.PermanentDisconnectDescription()
		m.e2eeStatus = "error: " + desc
		m.mu.Unlock()
		m.logger.Warn().Str("reason", desc).Msg("E2EE ConnectFailure")
		m.publishStatusLockedOut()
	case *events.FBMessage:
		m.logger.Info().
			Stringer("chat", evt.Info.Chat).
			Stringer("sender", evt.Info.Sender).
			Str("id", evt.Info.ID).
			Type("msg_type", evt.Message).
			Msg("E2EE FBMessage received")
		m.ingestWAMessage(evt)
	default:
		if callEvt, ok := rawEvt.(*events.FBCallEvent); ok {
			m.logWACallEvent(rawEvt)
			m.ingestWACallEvent(callEvt)
			if strings.EqualFold(strings.TrimSpace(callEvt.EventType), "started") &&
				strings.Contains(strings.ToLower(callEvt.CallType), "video") &&
				callEvt.ServerInfoData != "" {
				var upgradedConf string
				m.mu.Lock()
				if m.activeCall != nil && m.activeCall.info.ServerInfoData == callEvt.ServerInfoData && m.activeCall.info.CallType != "video" {
					m.activeCall.info.CallType = "video"
					upgradedConf = m.activeCall.info.ConferenceName
					updatedEvt := m.activeCall.info
					m.pushEventLocked(Event{
						Type: "call",
						Call: &updatedEvt,
					})
				}
				m.mu.Unlock()
				if upgradedConf != "" {
					m.logger.Info().
						Str("conference", upgradedConf).
						Str("server_info_data", callEvt.ServerInfoData).
						Msg("Upgraded active call to video from FBCallEvent")
				}
			}
			return
		}
		if m.logWACallEvent(rawEvt) {
			return
		}
		switch evt := rawEvt.(type) {
		case *events.ChatPresence:
			tid, _ := strconv.ParseInt(evt.Chat.User, 10, 64)
			sid, _ := strconv.ParseInt(evt.Sender.User, 10, 64)
			if tid > 0 {
				m.mu.Lock()
				if sid != m.userID {
					m.pushEventLocked(Event{
						Type:     "typing",
						ThreadID: tid,
						Typing: &TypingEvent{
							ThreadID:   tid,
							SenderID:   sid,
							SenderName: m.contacts[sid],
							IsTyping:   evt.State == waTypes.ChatPresenceComposing,
						},
					})
				}
				m.mu.Unlock()
			}
		case *events.Presence:
			cid, _ := strconv.ParseInt(evt.From.User, 10, 64)
			if cid > 0 {
				var lastMs int64
				if !evt.LastSeen.IsZero() {
					lastMs = evt.LastSeen.UnixMilli()
				}
				m.logger.Info().Int64("contact_id", cid).Bool("online", !evt.Unavailable).Int64("last_ms", lastMs).Msg("E2EE presence update")
				m.mu.Lock()
				m.applyContactPresenceLocked(cid, !evt.Unavailable, lastMs, true)
				m.mu.Unlock()
			}
		case *events.Receipt:
			// High-volume non-call events; skip.
		case *events.KeepAliveTimeout:
			m.logger.Warn().Int("error_count", evt.ErrorCount).Time("last_success", evt.LastSuccess).Msg("E2EE keepalive timeout")
			if evt.ErrorCount >= 2 {
				m.logger.Warn().Int("error_count", evt.ErrorCount).Msg("E2EE keepalive stalled, forcing reconnect")
				go m.ReconnectE2EE()
			}
		case *events.KeepAliveRestored:
			m.logger.Info().Msg("E2EE keepalive restored")
		default:
			m.logger.Info().Type("event_type", rawEvt).Msg("WA call probe: unhandled E2EE event")
		}
	}
}

type waExtractedContent struct {
	text        string
	kind        string
	callType    string
	callMissed  bool
	fileName    string
	fileSize    int64
	fileMime    string
	filePath    string
	imagePath   string
	linkURL     string
	linkTitle   string
	linkDesc    string
	linkImgPath string
}

func (w waExtractedContent) isEmpty() bool {
	return w.text == "" &&
		w.kind == "" &&
		w.filePath == "" &&
		w.fileName == "" &&
		w.imagePath == "" &&
		w.linkURL == "" &&
		w.linkTitle == ""
}

func (m *Manager) ingestWACallEvent(evt *events.FBCallEvent) {
	if evt == nil {
		return
	}
	evType := strings.ToLower(strings.TrimSpace(evt.EventType))
	isMissed := strings.Contains(evType, "miss") ||
		strings.Contains(evType, "cancel") ||
		strings.Contains(evType, "declin") ||
		strings.Contains(evType, "reject")
	isEnded := isMissed ||
		strings.Contains(evType, "end") ||
		strings.Contains(evType, "terminat") ||
		evt.Duration > 0
	if !isEnded {
		return
	}
	if evt.Duration > 0 {
		isMissed = false
	}

	threadID, err := strconv.ParseInt(evt.Chat.User, 10, 64)
	if err != nil || threadID <= 0 {
		return
	}
	senderID, _ := strconv.ParseInt(evt.Actor.User, 10, 64)
	if senderID == 0 {
		senderID, _ = strconv.ParseInt(evt.From.User, 10, 64)
	}
	ts := evt.Timestamp.UnixMilli()
	if ts <= 0 {
		ts = time.Now().UnixMilli()
	}
	msgID := ""
	if evt.ParentID != "" {
		msgID = "call-" + evt.ParentID
	} else if evt.ID != "" {
		msgID = "call-" + evt.ID
	} else {
		msgID = fmt.Sprintf("call-%d-%d", threadID, ts)
	}

	isVideo := strings.Contains(strings.ToLower(evt.CallType), "video")
	callType := "audio"
	if isVideo {
		callType = "video"
	}
	summary := formatCallSummary(isVideo, isMissed, false, evt.Duration.Milliseconds())
	tt := table.ENCRYPTED_OVER_WA_ONE_TO_ONE
	if evt.Chat.Server == waTypes.GroupServer {
		tt = table.ENCRYPTED_OVER_WA_GROUP
	}

	m.mu.Lock()
	isSelf := senderID != 0 && senderID == m.userID
	senderName := m.resolveSenderNameLocked(senderID, isSelf, "")
	m.upsertThreadLocked(threadID, "", summary, ts, 0, false, tt, m.contactAvatars[threadID], false)
	m.upsertMessageLocked(&Message{
		ID:          msgID,
		ThreadID:    threadID,
		SenderID:    senderID,
		SenderName:  senderName,
		Text:        summary,
		Kind:        "call",
		CallType:    callType,
		CallMissed:  isMissed,
		TimestampMs: ts,
		IsSelf:      isSelf,
	}, true)
	m.mu.Unlock()
	go m.persistCacheSnapshot()
}

func (m *Manager) ingestWAMessage(evt *events.FBMessage) {
	if evt == nil {
		return
	}
	threadID, err := strconv.ParseInt(evt.Info.Chat.User, 10, 64)
	if err != nil || threadID <= 0 {
		return
	}
	senderID, _ := strconv.ParseInt(evt.Info.Sender.User, 10, 64)

	if ca, ok := evt.Message.(*waConsumerApplication.ConsumerApplication); ok {
		if content := ca.GetPayload().GetContent(); content != nil {
			if reaction := content.GetReactionMessage(); reaction != nil {
				targetID := reaction.GetKey().GetID()
				if targetID != "" {
					actor := evt.Info.Sender.User
					if actor == "" && senderID != 0 {
						actor = strconv.FormatInt(senderID, 10)
					}
					m.mu.Lock()
					changed := m.applyReactionLocked(threadID, targetID, actor, reaction.GetText(), true)
					m.mu.Unlock()
					if changed {
						go m.persistCacheSnapshot()
					}
				}
				return
			}
			if edit := content.GetEditMessage(); edit != nil {
				targetID := edit.GetKey().GetID()
				newText := strings.TrimSpace(edit.GetMessage().GetText())
				if targetID != "" && newText != "" {
					m.mu.Lock()
					changed := m.applyMessageEditLocked(threadID, targetID, newText, true)
					m.mu.Unlock()
					if changed {
						go m.persistCacheSnapshot()
					}
				}
				return
			}
		}
	}

	ts := evt.Info.Timestamp.UnixMilli()
	if ts <= 0 {
		ts = time.Now().UnixMilli()
	}
	msgID := evt.Info.ID
	if msgID == "" {
		msgID = fmt.Sprintf("wa.%d.%d", threadID, ts)
	}

	m.mu.RLock()
	cli := m.cli
	e2ee := m.e2eeCli
	m.mu.RUnlock()

	wa := m.extractWAContent(context.Background(), cli, e2ee, evt, nil, msgID)
	if wa.isEmpty() {
		return
	}

	msg := &Message{
		ID:            msgID,
		ThreadID:      threadID,
		SenderID:      senderID,
		Text:          wa.text,
		Kind:          wa.kind,
		CallType:      wa.callType,
		CallMissed:    wa.callMissed,
		FileName:      wa.fileName,
		FileSize:      wa.fileSize,
		FileMime:      wa.fileMime,
		FilePath:      wa.filePath,
		ImagePath:     wa.imagePath,
		LinkURL:       wa.linkURL,
		LinkTitle:     wa.linkTitle,
		LinkDesc:      wa.linkDesc,
		LinkImagePath: wa.linkImgPath,
		TimestampMs:   ts,
	}
	snippet := messageSnippet(msg)

	tt := table.ENCRYPTED_OVER_WA_ONE_TO_ONE
	if evt.Info.Chat.Server == waTypes.GroupServer {
		tt = table.ENCRYPTED_OVER_WA_GROUP
	}

	m.mu.Lock()
	isSelf := evt.Info.IsFromMe || (senderID != 0 && senderID == m.userID)
	msg.IsSelf = isSelf
	msg.SenderName = m.resolveSenderNameLocked(senderID, isSelf, evt.Info.PushName)
	m.upsertThreadLocked(threadID, "", snippet, ts, 0, false, tt, m.contactAvatars[threadID], false)
	m.upsertMessageLocked(msg, true)
	m.mu.Unlock()
	go m.persistCacheSnapshot()
}

type ravenImageDecoder interface {
	DecodeImageMessage() (*waMediaTransport.ImageTransport, error)
}

func (m *Manager) downloadImageTransport(
	ctx context.Context,
	e2ee *whatsmeow.Client,
	imgT *waMediaTransport.ImageTransport,
	archivePaths map[string]string,
	cacheKey string,
) string {
	if imgT == nil {
		return ""
	}
	tr := imgT.GetIntegral().GetTransport()
	return m.downloadWAMedia(ctx, e2ee, tr, archivePaths, tr.GetAncillary().GetMimetype(), cacheKey)
}

func (m *Manager) extractWAContent(
	ctx context.Context,
	cli *messagix.Client,
	e2ee *whatsmeow.Client,
	evt *events.FBMessage,
	archivePaths map[string]string,
	msgID string,
) waExtractedContent {
	var res waExtractedContent
	switch msg := evt.Message.(type) {
	case *waConsumerApplication.ConsumerApplication:
		payload := msg.GetPayload()
		content := payload.GetContent()
		if content == nil {
			if appData := payload.GetApplicationData(); appData != nil && appData.GetRevoke() != nil {
				res.text = "[unsent]"
			}
			return res
		}
		switch c := content.GetContent().(type) {
		case *waConsumerApplication.ConsumerApplication_Content_MessageText:
			res.text = c.MessageText.GetText()
			res.linkURL = extractFirstHTTPURL(res.text)
		case *waConsumerApplication.ConsumerApplication_Content_ExtendedTextMessage:
			et := c.ExtendedTextMessage
			if et != nil {
				res.text = et.GetText().GetText()
				res.linkURL = firstValidHTTPURL(et.GetCanonicalURL(), et.GetMatchedText(), res.text)
				res.linkTitle = strings.TrimSpace(et.GetTitle())
				res.linkDesc = strings.TrimSpace(et.GetDescription())
				if thumb, err := et.DecodeThumbnail(); err == nil && thumb != nil {
					res.linkImgPath = m.downloadImageTransport(ctx, e2ee, thumb, archivePaths, "wa-etthumb-"+msgID)
				}
			}
		case *waConsumerApplication.ConsumerApplication_Content_StatusTextMessage:
			if st := c.StatusTextMessage.GetText(); st != nil {
				res.text = st.GetText().GetText()
				res.linkURL = firstValidHTTPURL(st.GetCanonicalURL(), st.GetMatchedText(), res.text)
				res.linkTitle = strings.TrimSpace(st.GetTitle())
				res.linkDesc = strings.TrimSpace(st.GetDescription())
			}
		case *waConsumerApplication.ConsumerApplication_Content_ImageMessage:
			if c.ImageMessage != nil {
				res.text = c.ImageMessage.GetCaption().GetText()
				if imgT, err := c.ImageMessage.Decode(); err == nil {
					res.imagePath = m.downloadImageTransport(ctx, e2ee, imgT, archivePaths, "wa-img-"+msgID)
				}
			}
			if res.imagePath == "" && res.text == "" {
				res.text = "[E2EE image]"
			}
		case *waConsumerApplication.ConsumerApplication_Content_ViewOnceMessage:
			if c.ViewOnceMessage != nil {
				switch vo := c.ViewOnceMessage.GetViewOnceContent().(type) {
				case *waConsumerApplication.ConsumerApplication_ViewOnceMessage_ImageMessage:
					if imgT, err := vo.ImageMessage.Decode(); err == nil {
						res.imagePath = m.downloadImageTransport(ctx, e2ee, imgT, archivePaths, "wa-vo-"+msgID)
					}
					if res.imagePath == "" {
						res.text = "[E2EE image]"
					}
				case *waConsumerApplication.ConsumerApplication_ViewOnceMessage_VideoMessage:
					res.text = "[E2EE video]"
				default:
					res.text = "[View-once media]"
				}
			}
		case *waConsumerApplication.ConsumerApplication_Content_StickerMessage:
			if c.StickerMessage != nil {
				if stT, err := c.StickerMessage.Decode(); err == nil && stT != nil {
					if rfID := stT.GetAncillary().GetReceiverFetchID(); rfID != "" && cli != nil {
						if media, rErr := cli.FetchReceiverFetchMedia(ctx, rfID); rErr == nil && media != nil && media.URL != "" {
							res.imagePath = m.downloadHTTPImage(ctx, media.URL, media.MimeType, "wa-rf-"+rfID)
						}
					} else {
						tr := stT.GetIntegral().GetTransport()
						res.imagePath = m.downloadWAMedia(ctx, e2ee, tr, archivePaths, tr.GetAncillary().GetMimetype(), "wa-stk-"+msgID)
					}
				}
			}
			if res.imagePath == "" {
				res.text = "[E2EE sticker]"
			}
		case *waConsumerApplication.ConsumerApplication_Content_VideoMessage:
			if c.VideoMessage != nil {
				res.text = c.VideoMessage.GetCaption().GetText()
				if vidT, err := c.VideoMessage.Decode(); err == nil && vidT != nil {
					tr := vidT.GetIntegral().GetTransport()
					mime := tr.GetAncillary().GetMimetype()
					if th := tr.GetAncillary().GetThumbnail(); th != nil && len(th.GetJPEGThumbnail()) > 0 {
						thumbKey := "wa-vthumb-" + msgID
						if cached := findCachedMedia(m.mediaDir(), thumbKey); cached != "" {
							res.imagePath = cached
						} else if saved, sErr := writeMediaAtomic(m.mediaDir(), mediaFileBase(thumbKey)+".jpg", th.GetJPEGThumbnail()); sErr == nil {
							res.imagePath = saved
						}
					}
					if strings.HasPrefix(mime, "image/") {
						res.imagePath = m.downloadWAMedia(ctx, e2ee, tr, archivePaths, mime, "wa-vimg-"+msgID)
					} else {
						res.kind = "file"
						res.fileMime = mime
						res.fileSize = int64(tr.GetAncillary().GetFileLength())
						res.fileName = "video" + extForFile("", mime, nil)
						res.filePath = m.downloadWAMediaType(ctx, e2ee, tr, archivePaths, whatsmeow.MediaVideo, mime, res.fileName, "wa-vid-"+msgID)
					}
				}
			}
			if res.imagePath == "" && res.kind == "" && res.text == "" {
				res.text = "[E2EE video]"
			}
		case *waConsumerApplication.ConsumerApplication_Content_AudioMessage:
			if c.AudioMessage != nil {
				res.kind = "file"
				if audT, err := c.AudioMessage.Decode(); err == nil && audT != nil {
					tr := audT.GetIntegral().GetTransport()
					res.fileMime = tr.GetAncillary().GetMimetype()
					res.fileSize = int64(tr.GetAncillary().GetFileLength())
					ext := extForFile("", res.fileMime, nil)
					if c.AudioMessage.GetPTT() {
						res.fileName = "voice_note" + ext
					} else {
						res.fileName = "audio" + ext
					}
					res.filePath = m.downloadWAMediaType(ctx, e2ee, tr, archivePaths, whatsmeow.MediaAudio, res.fileMime, res.fileName, "wa-aud-"+msgID)
				}
				if res.fileName == "" {
					if c.AudioMessage.GetPTT() {
						res.fileName = "Voice message"
					} else {
						res.fileName = "Audio"
					}
				}
			}
		case *waConsumerApplication.ConsumerApplication_Content_DocumentMessage:
			if c.DocumentMessage != nil {
				res.kind = "file"
				res.fileName = sanitizeFileName(c.DocumentMessage.GetFileName())
				if docT, err := c.DocumentMessage.Decode(); err == nil && docT != nil {
					tr := docT.GetIntegral().GetTransport()
					res.fileMime = tr.GetAncillary().GetMimetype()
					res.fileSize = int64(tr.GetAncillary().GetFileLength())
					if res.fileName == "" {
						res.fileName = "document" + extForFile("", res.fileMime, nil)
					}
					res.filePath = m.downloadWAMediaType(ctx, e2ee, tr, archivePaths, whatsmeow.MediaDocument, res.fileMime, res.fileName, "wa-doc-"+msgID)
				}
				if res.fileName == "" {
					res.fileName = "Document"
				}
			}
		case *waConsumerApplication.ConsumerApplication_Content_GroupInviteMessage:
			if name := strings.TrimSpace(c.GroupInviteMessage.GetGroupName()); name != "" {
				res.text = "[Group invite] " + name
			} else {
				res.text = "[Group invite]"
			}
		case *waConsumerApplication.ConsumerApplication_Content_ContactMessage:
			if ct, err := c.ContactMessage.Decode(); err == nil && ct != nil && strings.TrimSpace(ct.GetAncillary().GetDisplayName()) != "" {
				res.text = "[Contact] " + strings.TrimSpace(ct.GetAncillary().GetDisplayName())
			} else {
				res.text = "[Contact]"
			}
		case *waConsumerApplication.ConsumerApplication_Content_ContactsArrayMessage:
			res.text = "[Contacts]"
		case *waConsumerApplication.ConsumerApplication_Content_LocationMessage:
			if loc := c.LocationMessage; loc != nil {
				name := strings.TrimSpace(loc.GetLocation().GetName())
				addr := strings.TrimSpace(loc.GetAddress())
				if name != "" && addr != "" {
					res.text = "[Location] " + name + " - " + addr
				} else if name != "" {
					res.text = "[Location] " + name
				} else if addr != "" {
					res.text = "[Location] " + addr
				} else {
					res.text = "[Location]"
				}
			}
		case *waConsumerApplication.ConsumerApplication_Content_LiveLocationMessage:
			res.text = "[Live location]"
		case *waConsumerApplication.ConsumerApplication_Content_PollCreationMessage:
			if c.PollCreationMessage != nil {
				rawOpts := c.PollCreationMessage.GetOptions()
				opts := make([]table.PollOption, 0, len(rawOpts))
				for i, opt := range rawOpts {
					if opt != nil && strings.TrimSpace(opt.GetOptionName()) != "" {
						opts = append(opts, table.PollOption{
							OptionID: int64(i + 1),
							Text:     opt.GetOptionName(),
						})
					}
				}
				res.text = formatPollText(c.PollCreationMessage.GetName(), opts, nil, m.userID)
			} else {
				res.text = "[Poll]"
			}
		case *waConsumerApplication.ConsumerApplication_Content_EditMessage,
			*waConsumerApplication.ConsumerApplication_Content_ReactionMessage,
			*waConsumerApplication.ConsumerApplication_Content_PollUpdateMessage:
			// Ignore metadata-only updates instead of rendering [E2EE message].
			return res
		default:
			m.logger.Info().Str("msg_id", msgID).Type("content_type", c).Msg("Unhandled ConsumerApplication E2EE content type")
			res.text = "[E2EE message]"
		}
	case *waArmadilloApplication.Armadillo:
		content := msg.GetPayload().GetContent()
		if content == nil {
			return res
		}
		if ext := content.GetExtendedContentMessage(); ext != nil {
			if kind, callType, missed, summary := decodeArmadilloCall(ext); kind != "" {
				res.kind = kind
				res.callType = callType
				res.callMissed = missed
				res.text = summary
				return res
			}
			res.linkURL = extractExtURL(ext)
			res.linkTitle = ext.GetTitleText()
			res.linkDesc = ext.GetSubtitleText()
			res.text = ext.GetMessageText()
			if res.linkURL == "" && res.text != "" {
				res.linkURL = extractFirstHTTPURL(res.text)
			}
			for _, rawPreview := range ext.GetPreviews() {
				imgT, err := armadilloutil.Unmarshal(&waMediaTransport.ImageTransport{}, rawPreview, 2)
				if err != nil {
					continue
				}
				if p := m.downloadImageTransport(ctx, e2ee, imgT, archivePaths, "wa-xma-"+msgID); p != "" {
					if res.linkURL == "" && res.linkTitle == "" {
						res.imagePath = p
					} else {
						res.linkImgPath = p
					}
					break
				}
			}
			if res.isEmpty() {
				res.text = "[E2EE attachment]"
			}
			return res
		}
		if content.GetCommonSticker() != nil {
			res.text = "[Sticker]"
			return res
		}
		if content.GetScreenshotAction() != nil {
			res.text = "Took a screenshot"
			return res
		}
		if nr := content.GetNoteReplyMessage(); nr != nil {
			if txt := nr.GetTextContent().GetText(); txt != "" {
				res.text = txt
			} else if noteTxt := nr.GetNoteText().GetText(); noteTxt != "" {
				res.text = "[Note] " + noteTxt
			} else {
				res.text = "[Note reply]"
			}
			return res
		}
		if sear := content.GetExtendedMessageContentWithSear(); sear != nil {
			if u := unwrapFBRedirectURL(sear.GetNativeURL()); isValidHTTPURL(u) {
				res.linkURL = u
			} else {
				res.text = "[Shared content]"
			}
			return res
		}
		if gal := content.GetImageGalleryMessage(); gal != nil {
			if imgs, err := gal.Decode(); err == nil && len(imgs) > 0 {
				res.imagePath = m.downloadImageTransport(ctx, e2ee, imgs[0], archivePaths, "wa-gal-"+msgID)
				if len(imgs) > 1 {
					res.text = fmt.Sprintf("[%d photos]", len(imgs))
				}
			}
			if res.imagePath == "" && res.text == "" {
				res.text = "[E2EE gallery]"
			}
			return res
		}
		var ravenDec ravenImageDecoder
		if r := content.GetRavenMessage(); r != nil {
			ravenDec = r
		} else if r := content.GetRavenMessageMsgr(); r != nil {
			ravenDec = r
		}
		if ravenDec != nil {
			if imgT, err := ravenDec.DecodeImageMessage(); err == nil && imgT != nil {
				res.imagePath = m.downloadImageTransport(ctx, e2ee, imgT, archivePaths, "wa-raven-"+msgID)
				if res.imagePath == "" {
					res.text = "[E2EE image]"
				}
				return res
			}
		}
		if content.GetBumpExistingMessage() != nil {
			res.text = "Bumped a message"
			return res
		}
		m.logger.Info().Str("msg_id", msgID).Type("armadillo_type", content.GetContent()).Msg("Unhandled Armadillo E2EE content type")
		res.text = "[E2EE attachment]"
	}
	return res
}

func unwrapFBRedirectURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	if strings.HasSuffix(strings.ToLower(parsed.Hostname()), "facebook.com") && parsed.Path == "/l.php" {
		if target := parsed.Query().Get("u"); target != "" {
			return target
		}
	}
	return raw
}

func isValidHTTPURL(raw string) bool {
	parsed, err := url.Parse(raw)
	return err == nil && (parsed.Scheme == "https" || parsed.Scheme == "http") && parsed.Host != ""
}

func firstValidHTTPURL(candidates ...string) string {
	for _, c := range candidates {
		c = unwrapFBRedirectURL(c)
		if isValidHTTPURL(c) {
			return c
		}
		if u := extractFirstHTTPURL(c); u != "" {
			return u
		}
	}
	return ""
}

func extractFirstHTTPURL(text string) string {
	for _, tok := range strings.Fields(text) {
		tok = strings.TrimLeft(tok, "<([{\"'")
		tok = strings.TrimRight(tok, ".,;:!?)]}\"'")
		if !strings.HasPrefix(tok, "http://") && !strings.HasPrefix(tok, "https://") {
			continue
		}
		tok = unwrapFBRedirectURL(tok)
		if isValidHTTPURL(tok) {
			return tok
		}
	}
	return ""
}

func formatCallDuration(ms int64) string {
	if ms <= 0 {
		return ""
	}
	sec := (ms + 500) / 1000
	if sec < 1 {
		sec = 1
	}
	h := sec / 3600
	m := (sec % 3600) / 60
	s := sec % 60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%d:%02d", m, s)
}

func formatCallSummary(isVideo, missed, ongoing bool, durationMs int64) string {
	noun := "voice call"
	capNoun := "Voice call"
	if isVideo {
		noun = "video call"
		capNoun = "Video call"
	}
	if ongoing {
		return "Ongoing " + noun
	}
	if missed {
		return "Missed " + noun
	}
	if dur := formatCallDuration(durationMs); dur != "" {
		return capNoun + " (" + dur + ")"
	}
	return capNoun
}

type recentCallDuration struct {
	durationMs int64
	endedAt    time.Time
	callType   string
}

func hasCallDuration(text string) bool {
	open := strings.LastIndex(text, "(")
	close := strings.LastIndex(text, ")")
	if open < 0 || close <= open+1 {
		return false
	}
	for i := open + 1; i < close; i++ {
		if text[i] >= '0' && text[i] <= '9' {
			return true
		}
	}
	return false
}

func appendCallDuration(text string, durationMs int64) string {
	dur := formatCallDuration(durationMs)
	if dur == "" || hasCallDuration(text) {
		return text
	}
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return "(" + dur + ")"
	}
	return trimmed + " (" + dur + ")"
}

func (m *Manager) callThreadKeysLocked(threadID int64) []int64 {
	if threadID <= 0 {
		return nil
	}
	seen := map[int64]bool{threadID: true}
	keys := []int64{threadID}
	if mapped := m.mapThreadKeyLocked(threadID); mapped > 0 && !seen[mapped] {
		seen[mapped] = true
		keys = append(keys, mapped)
	}
	for waID, mapped := range m.waThreadMap {
		if (mapped == threadID || waID == threadID) && !seen[waID] && waID > 0 {
			seen[waID] = true
			keys = append(keys, waID)
		}
		if waID == threadID && mapped > 0 && !seen[mapped] {
			seen[mapped] = true
			keys = append(keys, mapped)
		}
	}
	return keys
}

func (m *Manager) recordCompletedCallLocked(active *activeCallState) {
	if active == nil || active.connectedAt.IsZero() {
		return
	}
	now := time.Now()
	durMs := now.Sub(active.connectedAt).Milliseconds()
	if durMs <= 0 {
		return
	}
	tid := active.threadID
	if tid <= 0 && active.info.CallerID != "" {
		tid, _ = strconv.ParseInt(active.info.CallerID, 10, 64)
	}
	keys := m.callThreadKeysLocked(tid)
	if len(keys) == 0 {
		return
	}
	if m.recentCallDurations == nil {
		m.recentCallDurations = make(map[int64]recentCallDuration)
	}
	rec := recentCallDuration{
		durationMs: durMs,
		endedAt:    now,
		callType:   active.info.CallType,
	}
	for _, k := range keys {
		m.recentCallDurations[k] = rec
		list := m.messages[k]
		start := len(list) - 5
		if start < 0 {
			start = 0
		}
		for i := len(list) - 1; i >= start; i-- {
			msg := list[i]
			if msg == nil || msg.Kind != "call" || msg.CallMissed || hasCallDuration(msg.Text) {
				continue
			}
			diffMs := now.UnixMilli() - msg.TimestampMs
			if diffMs < -60000 || diffMs > 60000 {
				continue
			}
			updated := appendCallDuration(msg.Text, durMs)
			if updated != msg.Text {
				msg.Text = updated
				m.refreshThreadSnippetFromMsgLocked(msg, true)
				cp := cloneMessage(msg)
				m.pushEventLocked(Event{Type: "message", ThreadID: k, Message: &cp})
				break
			}
		}
	}
}

func (m *Manager) enrichCallMessageDurationLocked(msg *Message) {
	if msg == nil || msg.Kind != "call" || msg.CallMissed || hasCallDuration(msg.Text) || len(m.recentCallDurations) == 0 {
		return
	}
	rec, ok := m.recentCallDurations[msg.ThreadID]
	if !ok || rec.durationMs <= 0 {
		return
	}
	now := time.Now()
	if now.Sub(rec.endedAt) > 60*time.Second {
		return
	}
	if msg.TimestampMs > 0 {
		diffMs := rec.endedAt.UnixMilli() - msg.TimestampMs
		if diffMs < -120000 || diffMs > 120000 {
			return
		}
	}
	msg.Text = appendCallDuration(msg.Text, rec.durationMs)
}

func decodeArmadilloCall(ext *waArmadilloXMA.ExtendedContentMessage) (kind, callType string, missed bool, summary string) {
	if ext == nil {
		return "", "", false, ""
	}
	tt := ext.GetTargetType()
	isRTC := tt >= waArmadilloXMA.ExtendedContentMessage_RTC_AUDIO_CALL && tt <= waArmadilloXMA.ExtendedContentMessage_RTC_ONGOING_VIDEO_CALL
	var ctaType string
	for _, cta := range ext.GetCtas() {
		if t := strings.ToLower(cta.GetCtaType()); strings.HasPrefix(t, "xma_rtc_") || strings.Contains(t, "rtc_") {
			isRTC = true
			ctaType = t
			break
		}
	}
	if !isRTC {
		return "", "", false, ""
	}
	isVideo := tt == waArmadilloXMA.ExtendedContentMessage_RTC_VIDEO_CALL ||
		tt == waArmadilloXMA.ExtendedContentMessage_RTC_MISSED_VIDEO_CALL ||
		tt == waArmadilloXMA.ExtendedContentMessage_RTC_GROUP_VIDEO_CALL ||
		tt == waArmadilloXMA.ExtendedContentMessage_RTC_MISSED_GROUP_VIDEO_CALL ||
		tt == waArmadilloXMA.ExtendedContentMessage_RTC_ONGOING_VIDEO_CALL ||
		strings.Contains(ctaType, "video")
	missed = tt == waArmadilloXMA.ExtendedContentMessage_RTC_MISSED_AUDIO_CALL ||
		tt == waArmadilloXMA.ExtendedContentMessage_RTC_MISSED_VIDEO_CALL ||
		tt == waArmadilloXMA.ExtendedContentMessage_RTC_MISSED_GROUP_AUDIO_CALL ||
		tt == waArmadilloXMA.ExtendedContentMessage_RTC_MISSED_GROUP_VIDEO_CALL ||
		strings.Contains(ctaType, "missed")
	ongoing := tt == waArmadilloXMA.ExtendedContentMessage_RTC_ONGOING_AUDIO_CALL ||
		tt == waArmadilloXMA.ExtendedContentMessage_RTC_ONGOING_VIDEO_CALL ||
		strings.Contains(ctaType, "ongoing")

	callType = "audio"
	if isVideo {
		callType = "video"
	}
	title := strings.TrimSpace(ext.GetTitleText())
	sub := strings.TrimSpace(ext.GetSubtitleText())
	switch {
	case title != "" && sub != "":
		summary = title + " (" + sub + ")"
	case title != "":
		summary = title
	default:
		summary = formatCallSummary(isVideo, missed, ongoing, 0)
	}
	return "call", callType, missed, summary
}

func extractExtURL(ext *waArmadilloXMA.ExtendedContentMessage) string {
	for _, cta := range ext.GetCtas() {
		for _, candidate := range []string{cta.GetNativeURL(), cta.GetActionURL()} {
			candidate = unwrapFBRedirectURL(candidate)
			if isValidHTTPURL(candidate) {
				return candidate
			}
		}
	}
	return ""
}

func (m *Manager) resolveSenderNameLocked(senderID int64, isSelf bool, fallback string) string {
	if name := m.contacts[senderID]; name != "" {
		return name
	}
	if isSelf && m.userName != "" {
		return m.userName
	}
	if fallback != "" {
		return fallback
	}
	if senderID != 0 {
		return strconv.FormatInt(senderID, 10)
	}
	return ""
}

// WaitEvents returns events with Seq > sinceSeq, waiting up to timeout if none are ready.
func (m *Manager) WaitEvents(ctx context.Context, sinceSeq uint64, timeout time.Duration) (uint64, []Event) {
	if evts, cur, ok := m.eventsSince(sinceSeq); ok {
		return cur, evts
	}

	timer := time.NewTimer(timeout)
	defer timer.Stop()

	for {
		m.mu.RLock()
		ch := m.notify
		m.mu.RUnlock()

		select {
		case <-ch:
			if evts, cur, ok := m.eventsSince(sinceSeq); ok {
				return cur, evts
			}
		case <-timer.C:
			m.mu.RLock()
			cur := m.seq
			m.mu.RUnlock()
			return cur, []Event{}
		case <-ctx.Done():
			m.mu.RLock()
			cur := m.seq
			m.mu.RUnlock()
			return cur, []Event{}
		}
	}
}

func (m *Manager) eventsSince(sinceSeq uint64) ([]Event, uint64, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	cur := m.seq
	if cur <= sinceSeq {
		return nil, cur, false
	}
	var out []Event
	for _, ev := range m.events {
		if ev.Seq > sinceSeq {
			out = append(out, ev)
		}
	}
	if out == nil {
		out = []Event{}
	}
	return out, cur, true
}

func (m *Manager) handleEvent(_ context.Context, rawEvt any) {
	switch evt := rawEvt.(type) {
	case *table.LSTable:
		m.mu.Lock()
		cli := m.cli
		m.ingestTableLocked(evt, false)
		m.mu.Unlock()
		if cli != nil {
			cli.PostHandlePublishResponse(evt)
		}
		go m.persistCacheSnapshot()
	case *messagix.ConnectedEvent:
		m.mu.Lock()
		m.connected = true
		m.lastError = ""
		m.mu.Unlock()
		m.publishStatusLockedOut()
		go m.connectE2EE()
		go m.connectRPSignaling()
		go m.backfillMissingAvatars(true)
		go m.backfillMissingSnippets()
		go m.fetchPendingPolls()
		go m.syncCookiesIfChanged()
	case *messagix.ReconnectedEvent:
		m.mu.Lock()
		m.connected = true
		m.lastError = ""
		needE2EE := m.e2eeCli == nil
		needRTC := m.rtcSock == nil
		m.mu.Unlock()
		m.publishStatusLockedOut()
		if needE2EE {
			go m.connectE2EE()
		}
		if needRTC {
			go m.connectRPSignaling()
		}
		go m.backfillMissingAvatars(true)
		go m.backfillMissingSnippets()
		go m.fetchPendingPolls()
		go m.syncCookiesIfChanged()
	case *messagix.TransientDisconnectEvent:
		errStr := ""
		if evt.Err != nil {
			errStr = evt.Err.Error()
		}
		m.mu.Lock()
		m.connected = false
		m.lastError = errStr
		m.mu.Unlock()
		m.publishStatusLockedOut()
	case *messagix.PermanentErrorEvent:
		errStr := ""
		if evt.Err != nil {
			errStr = evt.Err.Error()
		}
		m.mu.Lock()
		m.connected = false
		m.lastError = errStr
		m.mu.Unlock()
		m.publishStatusLockedOut()
	}
}

func (m *Manager) publishStatusLockedOut() {
	st := m.Status()
	m.mu.Lock()
	m.pushEventLocked(Event{Type: "status", Status: &st})
	m.mu.Unlock()
}

func (m *Manager) pushEventLocked(ev Event) {
	m.seq++
	ev.Seq = m.seq
	m.events = append(m.events, ev)
	if len(m.events) > maxBufferedEvents {
		m.events = m.events[len(m.events)-maxBufferedEvents:]
	}
	close(m.notify)
	m.notify = make(chan struct{})
}

func (m *Manager) addThreadParticipantLocked(threadKey, contactID int64) {
	if threadKey <= 0 || contactID <= 0 || contactID == m.userID {
		return
	}
	cur := m.threadParticipants[threadKey]
	if slices.Contains(cur, contactID) || len(cur) >= 4 {
		return
	}
	m.threadParticipants[threadKey] = append(cur, contactID)
}

func (m *Manager) groupParticipantCandidatesLocked(threadID int64) []int64 {
	var out []int64
	seen := make(map[int64]bool)
	for _, pid := range m.threadParticipants[threadID] {
		if pid != 0 && pid != m.userID && !seen[pid] {
			seen[pid] = true
			out = append(out, pid)
		}
	}
	for _, msg := range m.messages[threadID] {
		if msg != nil && msg.SenderID != 0 && msg.SenderID != m.userID && !seen[msg.SenderID] {
			seen[msg.SenderID] = true
			out = append(out, msg.SenderID)
			if len(out) >= 4 {
				break
			}
		}
	}
	return out
}

func (m *Manager) ensureGroupPlaceholderLocked(threadID int64, isInitial bool) {
	th, ok := m.threads[threadID]
	if !ok || m.threadCustomPic[threadID] {
		return
	}
	base := filepath.Base(th.AvatarPath)
	if th.AvatarPath != "" && (strings.HasPrefix(base, "grp_col_") || strings.HasPrefix(base, "grp_mock_")) {
		return
	}
	dir := m.mediaDir()
	mockPath := findCachedMedia(dir, "grp_mock_v1")
	if mockPath == "" {
		pngBytes, err := buildGroupPlaceholderPNG()
		if err != nil {
			return
		}
		saved, err := saveMediaBytes(dir, "grp_mock_v1", "image/png", pngBytes)
		if err != nil {
			return
		}
		mockPath = saved
	}
	delete(m.threadAvatarURL, threadID)
	th.AvatarPath = mockPath
	if !isInitial {
		cp := *th
		m.pushEventLocked(Event{Type: "thread_update", ThreadID: th.ID, Thread: &cp})
	}
}

func (m *Manager) refreshGroupCollage(threadID int64) {
	m.mu.RLock()
	if !m.loggedIn || m.threadCustomPic[threadID] {
		m.mu.RUnlock()
		return
	}
	th := m.threads[threadID]
	if th == nil || table.ThreadType(th.ThreadType).IsOneToOne() {
		m.mu.RUnlock()
		return
	}
	pids := m.groupParticipantCandidatesLocked(threadID)
	var candLists [][]string
	for _, pid := range pids {
		if urls := m.contactAvatars[pid]; len(urls) > 0 {
			candLists = append(candLists, append([]string(nil), urls...))
			if len(candLists) >= 2 {
				break
			}
		}
	}
	m.mu.RUnlock()

	if len(candLists) < 2 {
		m.mu.Lock()
		prev := ""
		if t := m.threads[threadID]; t != nil {
			prev = t.AvatarPath
		}
		m.ensureGroupPlaceholderLocked(threadID, false)
		changed := m.threads[threadID] != nil && m.threads[threadID].AvatarPath != prev
		m.mu.Unlock()
		if changed {
			go m.persistCacheSnapshot()
		}
		return
	}

	var paths []string
	for _, urls := range candLists {
		var lp string
		for _, rawURL := range urls {
			lp = m.downloadHTTPImage(context.Background(), rawURL, "", "avatar-"+rawURL)
			if lp != "" {
				break
			}
		}
		if lp != "" {
			paths = append(paths, lp)
		}
	}
	if len(paths) < 2 {
		m.mu.Lock()
		prev := ""
		if t := m.threads[threadID]; t != nil {
			prev = t.AvatarPath
		}
		m.ensureGroupPlaceholderLocked(threadID, false)
		changed := m.threads[threadID] != nil && m.threads[threadID].AvatarPath != prev
		m.mu.Unlock()
		if changed {
			go m.persistCacheSnapshot()
		}
		return
	}

	dir := m.mediaDir()
	colKey := fmt.Sprintf("grp_col_%d_%s_%s", threadID, filepath.Base(paths[0]), filepath.Base(paths[1]))
	colPath := findCachedMedia(dir, colKey)
	if colPath == "" {
		pngBytes, err := buildGroupCollagePNG(paths[0], paths[1])
		if err != nil {
			m.logger.Warn().Err(err).Int64("thread_id", threadID).Msg("Build group collage failed")
			return
		}
		saved, err := saveMediaBytes(dir, colKey, "image/png", pngBytes)
		if err != nil {
			m.logger.Warn().Err(err).Int64("thread_id", threadID).Msg("Save group collage failed")
			return
		}
		colPath = saved
	}

	m.mu.Lock()
	if !m.loggedIn || m.threadCustomPic[threadID] {
		m.mu.Unlock()
		return
	}
	curTh, ok := m.threads[threadID]
	if !ok || curTh.AvatarPath == colPath {
		m.mu.Unlock()
		return
	}
	curTh.AvatarPath = colPath
	cp := *curTh
	m.pushEventLocked(Event{Type: "thread_update", ThreadID: curTh.ID, Thread: &cp})
	m.mu.Unlock()
	go m.persistCacheSnapshot()
}

func (m *Manager) ingestTaskTable(tbl *table.LSTable) {
	if tbl == nil {
		return
	}
	m.mu.Lock()
	m.ingestTableLocked(tbl, false)
	m.mu.Unlock()
	go m.persistCacheSnapshot()
}

func (m *Manager) backfillMissingAvatars(_ bool) {
	m.avatarBackfillMu.Lock()
	defer m.avatarBackfillMu.Unlock()

	m.mu.RLock()
	cli := m.cli
	loggedIn := m.loggedIn
	connected := m.connected
	selfID := m.userID
	needSelfAvatar := selfID > 0 && m.userAvatarPath == ""
	var cachedSelfURLs []string
	var triedSelf bool
	if needSelfAvatar {
		cachedSelfURLs = m.contactAvatars[selfID]
		triedSelf = m.avatarLookupsTried[selfID]
	}
	m.mu.RUnlock()
	if !loggedIn || !connected || cli == nil {
		return
	}
	if needSelfAvatar {
		if len(cachedSelfURLs) > 0 {
			m.mu.Lock()
			if m.loggedIn && m.userID == selfID {
				m.queueSelfAvatarLocked(cachedSelfURLs)
			}
			m.mu.Unlock()
		} else if !triedSelf {
			m.mu.Lock()
			m.avatarLookupsTried[selfID] = true
			m.mu.Unlock()
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			tbl, err := cli.ExecuteTasks(ctx, &socket.GetContactsFullTask{ContactID: selfID})
			cancel()
			if err != nil {
				m.mu.Lock()
				delete(m.avatarLookupsTried, selfID)
				m.mu.Unlock()
			} else {
				m.ingestTaskTable(tbl)
			}
		}
	}

	m.mu.Lock()
	if !m.loggedIn || m.cli != cli {
		m.mu.Unlock()
		return
	}
	ordered := m.sortedThreadsLocked()
	var targets []Thread
	for _, th := range ordered {
		if m.avatarLookupsTried[th.ID] {
			continue
		}
		isDM := table.ThreadType(th.ThreadType).IsOneToOne() || th.ThreadType == 0
		if isDM {
			if th.AvatarPath != "" {
				continue
			}
		} else {
			if m.threadCustomPic[th.ID] || strings.HasPrefix(filepath.Base(th.AvatarPath), "grp_col_") {
				continue
			}
		}
		m.avatarLookupsTried[th.ID] = true
		targets = append(targets, th)
		if len(targets) >= 50 {
			break
		}
	}
	m.mu.Unlock()

	m.logger.Info().Int("targets", len(targets)).Msg("Avatar backfill: resolving missing threads")

	for _, th := range targets {
		m.mu.RLock()
		stillOK := m.loggedIn && m.connected && m.cli == cli
		curTh := m.threads[th.ID]
		isDM := curTh != nil && (table.ThreadType(curTh.ThreadType).IsOneToOne() || curTh.ThreadType == 0)
		doneDM := isDM && curTh.AvatarPath != ""
		doneGrp := curTh != nil && !isDM && (m.threadCustomPic[th.ID] || strings.HasPrefix(filepath.Base(curTh.AvatarPath), "grp_col_"))
		m.mu.RUnlock()
		if !stillOK {
			return
		}
		if doneDM || doneGrp {
			continue
		}

		if isDM {
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			tbl, err := cli.ExecuteTasks(ctx, &socket.GetContactsFullTask{ContactID: th.ID})
			cancel()
			if err != nil {
				m.mu.Lock()
				delete(m.avatarLookupsTried, th.ID)
				m.mu.Unlock()
				m.logger.Warn().Err(err).Int64("contact_id", th.ID).Msg("Avatar backfill: GetContactsFullTask failed")
				continue
			}
			m.ingestTaskTable(tbl)
			continue
		}

		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		tbl, err := cli.ExecuteTasks(ctx, &socket.FetchAdditionalThreadData{ThreadKey: th.ID})
		cancel()
		if err != nil {
			m.mu.Lock()
			delete(m.avatarLookupsTried, th.ID)
			m.mu.Unlock()
			m.logger.Warn().Err(err).Int64("thread_id", th.ID).Msg("Avatar backfill: FetchAdditionalThreadData failed")
		} else {
			m.ingestTaskTable(tbl)
		}

		m.mu.RLock()
		hasCustom := m.threadCustomPic[th.ID]
		pids := m.groupParticipantCandidatesLocked(th.ID)
		var fetchPIDs []int64
		for _, pid := range pids {
			if len(m.contactAvatars[pid]) == 0 {
				fetchPIDs = append(fetchPIDs, pid)
			}
			if len(fetchPIDs) >= 2 {
				break
			}
		}
		m.mu.RUnlock()
		if hasCustom {
			continue
		}

		for _, pid := range fetchPIDs {
			pCtx, pCancel := context.WithTimeout(context.Background(), 8*time.Second)
			pTbl, pErr := cli.ExecuteTasks(pCtx, &socket.GetContactsFullTask{ContactID: pid})
			pCancel()
			if pErr == nil {
				m.ingestTaskTable(pTbl)
			}
		}
		m.refreshGroupCollage(th.ID)
	}
}

func (m *Manager) collectSnippetBackfillTargetsLocked(maxTargets int) []Thread {
	hasHistDev := m.historyDevice != nil && m.historyDevice.ID != ""
	ordered := m.sortedThreadsLocked()
	var targets []Thread
	for _, th := range ordered {
		if strings.TrimSpace(th.Snippet) != "" {
			continue
		}
		if m.snippetBackfillTried[th.ID] || len(m.messages[th.ID]) > 0 {
			continue
		}
		if th.Encrypted && !hasHistDev {
			continue
		}
		m.snippetBackfillTried[th.ID] = true
		targets = append(targets, th)
		if maxTargets > 0 && len(targets) >= maxTargets {
			break
		}
	}
	return targets
}

func (m *Manager) backfillMissingSnippets() {
	m.snippetBackfillMu.Lock()
	defer m.snippetBackfillMu.Unlock()

	m.mu.RLock()
	cli := m.cli
	loggedIn := m.loggedIn
	connected := m.connected
	m.mu.RUnlock()
	if !loggedIn || !connected || cli == nil {
		return
	}

	m.mu.Lock()
	if !m.loggedIn || m.cli != cli {
		m.mu.Unlock()
		return
	}
	targets := m.collectSnippetBackfillTargetsLocked(20)
	m.mu.Unlock()
	if len(targets) == 0 {
		return
	}

	m.logger.Info().Int("targets", len(targets)).Msg("Snippet backfill: loading previews for empty threads")
	updatedAny := false
	for i, th := range targets {
		m.mu.RLock()
		stillOK := m.loggedIn && m.connected && m.cli == cli
		curTh := m.threads[th.ID]
		alreadyHasSnippet := curTh == nil || strings.TrimSpace(curTh.Snippet) != ""
		m.mu.RUnlock()
		if !stillOK {
			break
		}
		if alreadyHasSnippet {
			continue
		}

		if curTh.Encrypted {
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			_, _, _ = m.loadEncryptedHistory(ctx, th.ID, curTh, false)
			cancel()
		} else {
			ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
			_, _, _ = m.LoadHistory(ctx, th.ID)
			cancel()
		}

		m.mu.Lock()
		if cur := m.threads[th.ID]; cur != nil {
			if strings.TrimSpace(cur.Snippet) == "" {
				cur.Snippet = m.latestMessageSnippetLocked(th.ID)
			}
			if strings.TrimSpace(cur.Snippet) != "" {
				updatedAny = true
				cp := *cur
				m.pushEventLocked(Event{Type: "thread_update", ThreadID: cur.ID, Thread: &cp})
			}
		}
		m.mu.Unlock()

		if i+1 < len(targets) {
			time.Sleep(150 * time.Millisecond)
		}
	}
	if updatedAny {
		go m.persistCacheSnapshot()
	}
}

func (m *Manager) mapThreadKeyLocked(key int64) int64 {
	if mapped, ok := m.waThreadMap[key]; ok && mapped > 0 {
		return mapped
	}
	return key
}

func (m *Manager) migrateThreadKeyLocked(fbKey, waKey int64) {
	if fbKey == 0 || waKey == 0 || fbKey == waKey {
		return
	}
	if oldTh, ok := m.threads[fbKey]; ok {
		if _, exists := m.threads[waKey]; !exists {
			oldTh.ID = waKey
			m.threads[waKey] = oldTh
		}
		delete(m.threads, fbKey)
	}
	if avURL, ok := m.threadAvatarURL[fbKey]; ok {
		if m.threadAvatarURL[waKey] == "" {
			m.threadAvatarURL[waKey] = avURL
		}
		delete(m.threadAvatarURL, fbKey)
	}
	if pids, ok := m.threadParticipants[fbKey]; ok {
		for _, pid := range pids {
			m.addThreadParticipantLocked(waKey, pid)
		}
		delete(m.threadParticipants, fbKey)
	}
	if m.threadCustomPic[fbKey] {
		m.threadCustomPic[waKey] = true
		delete(m.threadCustomPic, fbKey)
	}
	if oldMsgs, ok := m.messages[fbKey]; ok {
		for _, msg := range oldMsgs {
			msg.ThreadID = waKey
		}
		m.messages[waKey] = append(m.messages[waKey], oldMsgs...)
		delete(m.messages, fbKey)
	}
}

func uniqueNonEmpty(vals ...string) []string {
	var out []string
	seen := make(map[string]bool, len(vals))
	for _, v := range vals {
		if v == "" || strings.HasPrefix(v, "/messaging/lightspeed/media_fallback/") || seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	return out
}

func (m *Manager) applyContactAvatarLocked(contactID int64, urls []string) {
	if contactID == 0 || len(urls) == 0 {
		return
	}
	var prevPrimary string
	if prev := m.contactAvatars[contactID]; len(prev) > 0 {
		prevPrimary = prev[0]
	}
	m.contactAvatars[contactID] = urls
	if m.userID > 0 && contactID == m.userID {
		m.queueSelfAvatarLocked(urls)
	}

	targets := []int64{contactID}
	if mapped := m.mapThreadKeyLocked(contactID); mapped != contactID {
		targets = append(targets, mapped)
	}
	for _, tid := range targets {
		if th, ok := m.threads[tid]; ok {
			curURL := m.threadAvatarURL[tid]
			if curURL == "" || curURL == prevPrimary || th.AvatarPath == "" {
				m.queueThreadAvatarLocked(th, urls)
			}
		}
	}
	for tid, pids := range m.threadParticipants {
		if slices.Contains(pids, contactID) && !m.threadCustomPic[tid] {
			if th, ok := m.threads[tid]; ok && !strings.HasPrefix(filepath.Base(th.AvatarPath), "grp_col_") {
				go m.refreshGroupCollage(tid)
			}
		}
	}
}

func (m *Manager) queueThreadAvatarLocked(th *Thread, urls []string) {
	if th == nil || th.ID <= 0 || len(urls) == 0 {
		return
	}
	primary := urls[0]
	if m.threadAvatarURL[th.ID] == primary && th.AvatarPath != "" {
		return
	}
	m.threadAvatarURL[th.ID] = primary
	flightKey := fmt.Sprintf("%d:%s", th.ID, primary)
	if m.avatarInFlight[flightKey] {
		return
	}
	m.avatarInFlight[flightKey] = true
	cpURLs := append([]string(nil), urls...)
	go m.asyncDownloadThreadAvatar(th.ID, cpURLs, flightKey)
}

func (m *Manager) asyncDownloadThreadAvatar(threadID int64, urls []string, flightKey string) {
	defer func() {
		m.mu.Lock()
		delete(m.avatarInFlight, flightKey)
		m.mu.Unlock()
	}()

	if m.avatarSem != nil {
		m.avatarSem <- struct{}{}
		defer func() { <-m.avatarSem }()
	}

	var localPath string
	for _, rawURL := range urls {
		localPath = m.downloadCircleAvatar(context.Background(), rawURL, "avatar-circ-"+rawURL)
		if localPath != "" {
			break
		}
	}
	if localPath == "" {
		m.logger.Warn().Int64("thread_id", threadID).Int("candidates", len(urls)).Msg("Thread avatar download failed")
		m.mu.Lock()
		if len(urls) > 0 && m.threadAvatarURL[threadID] == urls[0] {
			delete(m.threadAvatarURL, threadID)
		}
		m.mu.Unlock()
		return
	}

	m.mu.Lock()
	if !m.loggedIn || len(urls) == 0 || m.threadAvatarURL[threadID] != urls[0] {
		m.mu.Unlock()
		return
	}
	th, ok := m.threads[threadID]
	if !ok {
		m.mu.Unlock()
		return
	}
	if th.AvatarPath == localPath {
		m.mu.Unlock()
		return
	}
	th.AvatarPath = localPath
	cp := *th
	m.pushEventLocked(Event{Type: "thread_update", ThreadID: th.ID, Thread: &cp})
	m.mu.Unlock()

	go m.persistCacheSnapshot()
}

func (m *Manager) queueSelfAvatarLocked(urls []string) {
	if m.userID <= 0 || len(urls) == 0 {
		return
	}
	primary := urls[0]
	if m.userAvatarURL == primary && m.userAvatarPath != "" {
		return
	}
	m.userAvatarURL = primary
	flightKey := fmt.Sprintf("self:%d:%s", m.userID, primary)
	if m.avatarInFlight[flightKey] {
		return
	}
	m.avatarInFlight[flightKey] = true
	cpURLs := append([]string(nil), urls...)
	go m.asyncDownloadSelfAvatar(cpURLs, flightKey)
}

func (m *Manager) asyncDownloadSelfAvatar(urls []string, flightKey string) {
	defer func() {
		m.mu.Lock()
		delete(m.avatarInFlight, flightKey)
		m.mu.Unlock()
	}()

	if m.avatarSem != nil {
		m.avatarSem <- struct{}{}
		defer func() { <-m.avatarSem }()
	}

	var localPath string
	for _, rawURL := range urls {
		localPath = m.downloadCircleAvatar(context.Background(), rawURL, "avatar-circ-"+rawURL)
		if localPath != "" {
			break
		}
	}
	if localPath == "" {
		m.mu.Lock()
		if len(urls) > 0 && m.userAvatarURL == urls[0] {
			m.userAvatarURL = ""
		}
		m.mu.Unlock()
		return
	}

	m.mu.Lock()
	if !m.loggedIn || len(urls) == 0 || m.userAvatarURL != urls[0] || m.userAvatarPath == localPath {
		m.mu.Unlock()
		return
	}
	m.userAvatarPath = localPath
	m.mu.Unlock()
	m.publishStatusLockedOut()
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}

func (m *Manager) setContactNameLocked(contactID int64, name string, publish bool) {
	name = strings.TrimSpace(name)
	if contactID == 0 || name == "" {
		return
	}
	m.contacts[contactID] = name
	if th, ok := m.threads[contactID]; ok && (th.Name == "" || strings.HasPrefix(th.Name, "Thread ")) {
		th.Name = name
	}
	idStr := strconv.FormatInt(contactID, 10)
	for tid, msgs := range m.messages {
		for _, msg := range msgs {
			if msg == nil || msg.SenderID != contactID {
				continue
			}
			if msg.SenderName == "" || msg.SenderName == idStr {
				msg.SenderName = name
				if publish {
					cp := cloneMessage(msg)
					m.pushEventLocked(Event{Type: "message", ThreadID: tid, Message: &cp})
				}
			}
		}
	}
}

func (m *Manager) resolveUnknownSenders(threadID int64) {
	if threadID <= 0 {
		return
	}
	m.mu.Lock()
	// Backfill any already-known contact names on cached messages first.
	for _, msg := range m.messages[threadID] {
		if msg == nil || msg.SenderID <= 0 {
			continue
		}
		idStr := strconv.FormatInt(msg.SenderID, 10)
		if name := m.contacts[msg.SenderID]; name != "" && (msg.SenderName == "" || msg.SenderName == idStr) {
			msg.SenderName = name
			cp := cloneMessage(msg)
			m.pushEventLocked(Event{Type: "message", ThreadID: threadID, Message: &cp})
		}
	}
	if !m.connected || m.cli == nil {
		m.mu.Unlock()
		return
	}
	cli := m.cli
	var parentID int64
	if th := m.threads[threadID]; th != nil && th.ParentThreadKey > 0 && !m.communityMembersTried[th.ParentThreadKey] {
		parentID = th.ParentThreadKey
		m.communityMembersTried[parentID] = true
	}
	var missing []int64
	seen := make(map[int64]bool)
	for _, msg := range m.messages[threadID] {
		if msg == nil || msg.IsSelf || msg.SenderID <= 0 {
			continue
		}
		sid := msg.SenderID
		if seen[sid] || m.contacts[sid] != "" || m.contactFetchTried[sid] {
			continue
		}
		seen[sid] = true
		m.contactFetchTried[sid] = true
		missing = append(missing, sid)
		if len(missing) >= 16 {
			break
		}
	}
	m.mu.Unlock()

	if parentID == 0 && len(missing) == 0 {
		return
	}

	go func(tid, cid int64, ids []int64) {
		resolved := 0
		if cid > 0 {
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			resp, err := cli.ExecuteTasks(ctx, &socket.FetchCommunityMemberList{
				CommunityID:     cid,
				Roles:           []int{0},
				FetchAdminsOnly: 0,
				Source:          7,
				ThreadKey:       tid,
				ThreadRoles:     []int{},
				RequestID:       methods.GenerateEpochID(),
			})
			cancel()
			if err != nil {
				m.logger.Warn().Err(err).Int64("community_id", cid).Int64("thread_id", tid).Msg("FetchCommunityMemberList failed")
				m.mu.Lock()
				delete(m.communityMembersTried, cid)
				m.mu.Unlock()
			} else if resp != nil {
				m.logger.Info().
					Int64("community_id", cid).
					Int("inserted", len(resp.LSInsertCommunityMember)).
					Int("upserted", len(resp.LSUpdateOrInsertCommunityMember)).
					Int("contacts", len(resp.LSDeleteThenInsertContact)).
					Msg("FetchCommunityMemberList completed")
				m.mu.Lock()
				m.ingestTableLocked(resp, false)
				m.mu.Unlock()
				resolved += len(resp.LSInsertCommunityMember) + len(resp.LSUpdateOrInsertCommunityMember) + len(resp.LSDeleteThenInsertContact)
			}
		}

		for _, id := range ids {
			m.mu.RLock()
			alreadyKnown := m.contacts[id] != ""
			m.mu.RUnlock()
			if alreadyKnown {
				resolved++
				continue
			}

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			resp, err := cli.ExecuteTasks(ctx, &socket.GetContactsFullTask{ContactID: id})
			cancel()
			if err != nil {
				m.logger.Warn().Err(err).Int64("contact_id", id).Msg("GetContactsFullTask failed")
				m.mu.Lock()
				delete(m.contactFetchTried, id)
				m.mu.Unlock()
				continue
			}
			if resp != nil {
				m.mu.Lock()
				m.ingestTableLocked(resp, false)
				resolvedNow := m.contacts[id] != ""
				m.mu.Unlock()
				if resolvedNow {
					resolved++
				}
			}
		}

		if resolved > 0 {
			m.logger.Info().Int64("thread_id", tid).Int("resolved", resolved).Int("requested", len(ids)).Msg("Resolved community/group sender names")
			go m.persistCacheSnapshot()
		}
	}(threadID, parentID, missing)
}

func (m *Manager) ingestTableLocked(tbl *table.LSTable, isInitial bool) {
	for _, c := range tbl.LSDeleteThenInsertContact {
		m.setContactNameLocked(c.Id, c.Name, !isInitial)
		m.applyContactAvatarLocked(c.Id, uniqueNonEmpty(c.ProfilePictureUrl, c.ProfilePictureFallbackUrl, c.ProfilePictureLargeUrl, c.ProfilePictureLargeFallbackUrl))
	}
	for _, c := range tbl.LSVerifyContactRowExists {
		m.setContactNameLocked(c.ContactId, c.Name, !isInitial)
		m.applyContactAvatarLocked(c.ContactId, uniqueNonEmpty(c.ProfilePictureUrl, c.ProfilePictureFallbackUrl))
	}
	for _, c := range tbl.LSInsertCommunityMember {
		name := firstNonEmpty(c.Name, c.Nickname, c.FirstName)
		m.setContactNameLocked(c.ContactID, name, !isInitial)
		m.applyContactAvatarLocked(c.ContactID, uniqueNonEmpty(c.ProfilePictureURL, c.ProfilePictureURLFallback))
	}
	for _, c := range tbl.LSUpdateOrInsertCommunityMember {
		name := firstNonEmpty(c.Name, c.Nickname, c.FirstName)
		m.setContactNameLocked(c.ContactID, name, !isInitial)
		m.applyContactAvatarLocked(c.ContactID, uniqueNonEmpty(c.ProfilePictureURL, c.ProfilePictureURLFallback))
	}

	for _, jid := range tbl.LSUpdateThreadAuthorityAndMappingWithOTIDFromJID {
		if jid.ThreadKey != 0 && jid.ThreadJID != 0 {
			m.waThreadMap[jid.ThreadKey] = jid.ThreadJID
			m.migrateThreadKeyLocked(jid.ThreadKey, jid.ThreadJID)
		}
	}
	for _, jid := range tbl.LSVerifyHybridThreadExists {
		if jid.ThreadKey != 0 && jid.ThreadJID != 0 {
			m.waThreadMap[jid.ThreadKey] = jid.ThreadJID
			m.migrateThreadKeyLocked(jid.ThreadKey, jid.ThreadJID)
			avURLs := m.contactAvatars[jid.ThreadJID]
			if len(avURLs) == 0 {
				avURLs = m.contactAvatars[jid.ThreadKey]
			}
			m.upsertThreadLocked(jid.ThreadJID, "", "", jid.LastActivityTimestampMS, 0, false, jid.ThreadType, avURLs, isInitial)
		}
	}

	for _, t := range tbl.LSDeleteThenInsertThread {
		key := m.mapThreadKeyLocked(t.ThreadKey)
		m.addThreadParticipantLocked(key, t.SnippetSenderContactId)
		customURLs := uniqueNonEmpty(t.ThreadPictureUrl, t.ThreadPictureUrlFallback)
		if t.ThreadType != 0 && !t.ThreadType.IsOneToOne() {
			if len(customURLs) > 0 {
				m.threadCustomPic[key] = true
				m.upsertThreadLocked(key, t.ThreadName, t.Snippet, t.LastActivityTimestampMs, t.UnreadMessageCount, true, t.ThreadType, customURLs, isInitial)
			} else {
				m.threadCustomPic[key] = false
				m.upsertThreadLocked(key, t.ThreadName, t.Snippet, t.LastActivityTimestampMs, t.UnreadMessageCount, true, t.ThreadType, nil, isInitial)
				m.ensureGroupPlaceholderLocked(key, isInitial)
			}
		} else {
			avURLs := customURLs
			if len(avURLs) == 0 {
				avURLs = m.contactAvatars[key]
				if len(avURLs) == 0 {
					avURLs = m.contactAvatars[t.ThreadKey]
				}
			}
			m.upsertThreadLocked(key, t.ThreadName, t.Snippet, t.LastActivityTimestampMs, t.UnreadMessageCount, true, t.ThreadType, avURLs, isInitial)
		}
		if t.ParentThreadKey > 0 {
			if th := m.threads[key]; th != nil {
				th.ParentThreadKey = t.ParentThreadKey
			}
		}
	}
	for _, t := range tbl.LSUpdateOrInsertThread {
		key := m.mapThreadKeyLocked(t.ThreadKey)
		m.addThreadParticipantLocked(key, t.SnippetSenderContactId)
		customURLs := uniqueNonEmpty(t.ThreadPictureUrl, t.ThreadPictureUrlFallback)
		if t.ThreadType != 0 && !t.ThreadType.IsOneToOne() {
			if len(customURLs) > 0 {
				m.threadCustomPic[key] = true
				m.upsertThreadLocked(key, t.ThreadName, t.Snippet, t.LastActivityTimestampMs, 0, false, t.ThreadType, customURLs, isInitial)
			} else {
				m.threadCustomPic[key] = false
				m.upsertThreadLocked(key, t.ThreadName, t.Snippet, t.LastActivityTimestampMs, 0, false, t.ThreadType, nil, isInitial)
				m.ensureGroupPlaceholderLocked(key, isInitial)
			}
		} else {
			avURLs := customURLs
			if len(avURLs) == 0 {
				avURLs = m.contactAvatars[key]
				if len(avURLs) == 0 {
					avURLs = m.contactAvatars[t.ThreadKey]
				}
			}
			m.upsertThreadLocked(key, t.ThreadName, t.Snippet, t.LastActivityTimestampMs, 0, false, t.ThreadType, avURLs, isInitial)
		}
		if t.ParentThreadKey > 0 {
			if th := m.threads[key]; th != nil {
				th.ParentThreadKey = t.ParentThreadKey
			}
		}
	}
	for _, p := range tbl.LSAddParticipantIdToGroupThread {
		key := m.mapThreadKeyLocked(p.ThreadKey)
		m.addThreadParticipantLocked(key, p.ContactId)
		if p.Nickname != "" && m.contacts[p.ContactId] == "" {
			m.setContactNameLocked(p.ContactId, p.Nickname, !isInitial)
		}
	}
	for _, sn := range tbl.LSUpdateThreadSnippet {
		key := m.mapThreadKeyLocked(sn.ThreadKey)
		if th, ok := m.threads[key]; ok {
			if strings.TrimSpace(sn.Snippet) != "" {
				th.Snippet = sn.Snippet
			} else if strings.TrimSpace(th.Snippet) == "" {
				th.Snippet = m.latestMessageSnippetLocked(key)
			}
			if !isInitial {
				cp := *th
				m.pushEventLocked(Event{Type: "thread_update", ThreadID: th.ID, Thread: &cp})
			}
		}
	}

	for _, rng := range tbl.LSInsertNewMessageRange {
		key := m.mapThreadKeyLocked(rng.ThreadKey)
		r, ok := m.ranges[key]
		if !ok {
			r = &msgRange{}
			m.ranges[key] = r
		}
		if r.MinTimestampMs == 0 || (rng.MinTimestampMs > 0 && rng.MinTimestampMs < r.MinTimestampMs) {
			r.MinTimestampMs = rng.MinTimestampMs
			r.MinMessageID = rng.MinMessageId
		}
		r.HasMoreBefore = rng.HasMoreBefore
		m.signalHistoryWaitersLocked(key)
	}
	for _, rng := range tbl.LSUpdateExistingMessageRange {
		key := m.mapThreadKeyLocked(rng.ThreadKey)
		if r, ok := m.ranges[key]; ok {
			if rng.UnknownBool2 && !rng.UnknownBool3 {
				r.HasMoreBefore = false
			}
		}
		m.signalHistoryWaitersLocked(key)
	}

	upserts, inserts := tbl.WrapMessages()
	for _, um := range upserts {
		for _, wm := range um.Messages {
			m.ingestWrappedMessageLocked(wm, isInitial)
		}
	}
	for _, wm := range inserts {
		m.ingestWrappedMessageLocked(wm, isInitial)
	}
	for _, cta := range tbl.LSApplyAdminMessageCTAV2 {
		m.applyAdminPollCTALocked(cta, isInitial)
	}
	for _, pd := range tbl.WrapPollData() {
		m.applyPollSnapshotLocked(pd, !isInitial)
	}
	for _, r := range tbl.LSUpsertReaction {
		m.applyReactionLocked(m.mapThreadKeyLocked(r.ThreadKey), r.MessageId, strconv.FormatInt(r.ActorId, 10), r.Reaction, !isInitial)
	}
	for _, r := range tbl.LSDeleteReaction {
		m.applyReactionLocked(m.mapThreadKeyLocked(r.ThreadKey), r.MessageId, strconv.FormatInt(r.ActorId, 10), "", !isInitial)
	}
	for _, ed := range tbl.LSEditMessage {
		if ed == nil || ed.MessageID == "" || ed.Text == "" {
			continue
		}
		m.applyMessageEditLocked(0, ed.MessageID, ed.Text, !isInitial)
	}
	if len(tbl.LSTruncatePresenceDatabase) > 0 {
		m.contactOnline = make(map[int64]bool)
		for _, th := range m.threads {
			if th.Online {
				th.Online = false
				if !isInitial {
					cp := *th
					m.pushEventLocked(Event{Type: "thread_update", ThreadID: th.ID, Thread: &cp})
				}
			}
		}
	}
	nowMs := time.Now().UnixMilli()
	for _, p := range tbl.LSDeleteThenInsertContactPresence {
		expMs := p.ExpirationTimestampMs
		if expMs > 0 && expMs < 1_000_000_000_000 {
			expMs *= 1000
		}
		online := p.Status > 0 && (expMs == 0 || expMs > nowMs-30_000)
		m.applyContactPresenceLocked(p.ContactId, online, p.LastActiveTimestampMs, !isInitial)
	}
	if !isInitial {
		for _, ti := range tbl.LSUpdateTypingIndicator {
			if ti.ThreadKey <= 0 || ti.SenderId == m.userID {
				continue
			}
			tid := m.mapThreadKeyLocked(ti.ThreadKey)
			m.pushEventLocked(Event{
				Type:     "typing",
				ThreadID: tid,
				Typing: &TypingEvent{
					ThreadID:   tid,
					SenderID:   ti.SenderId,
					SenderName: m.contacts[ti.SenderId],
					IsTyping:   ti.IsTyping,
				},
			})
		}
	}
}

func (m *Manager) applyContactPresenceLocked(contactID int64, online bool, lastActiveMs int64, publish bool) {
	if contactID <= 0 || contactID == m.userID {
		return
	}
	if lastActiveMs > 0 && lastActiveMs < 1_000_000_000_000 {
		lastActiveMs *= 1000
	}
	prevOnline := m.contactOnline[contactID]
	if !online && prevOnline && lastActiveMs == 0 {
		lastActiveMs = time.Now().UnixMilli()
	}
	m.contactOnline[contactID] = online
	if lastActiveMs > 0 {
		m.contactLastActive[contactID] = lastActiveMs
	}
	mapped := m.mapThreadKeyLocked(contactID)
	for _, th := range m.threads {
		isOneToOne := th.ThreadType == 0 || table.ThreadType(th.ThreadType).IsOneToOne()
		if !isOneToOne {
			continue
		}
		matches := th.ID == contactID || (mapped > 0 && th.ID == mapped) || slices.Contains(m.threadParticipants[th.ID], contactID)
		if !matches {
			continue
		}
		changed := th.Online != online
		th.Online = online
		if lastActiveMs > 0 && lastActiveMs != th.LastActiveMs {
			th.LastActiveMs = lastActiveMs
			changed = true
		}
		if changed && publish {
			cp := *th
			m.pushEventLocked(Event{Type: "thread_update", ThreadID: th.ID, Thread: &cp})
		}
	}
}

func (m *Manager) subscribePresenceForThread(threadID int64) {
	if threadID <= 0 {
		return
	}
	m.mu.Lock()
	e2ee := m.e2eeCli
	ready := m.e2eeConnected
	if e2ee == nil || !ready {
		m.mu.Unlock()
		return
	}
	th := m.threads[threadID]
	if th != nil && th.ThreadType != 0 && !table.ThreadType(th.ThreadType).IsOneToOne() {
		m.mu.Unlock()
		return
	}
	seen := make(map[int64]struct{})
	var targets []int64
	addTarget := func(id int64) {
		if id <= 0 || id == m.userID || m.presenceSubscribed[id] {
			return
		}
		if _, dup := seen[id]; dup {
			return
		}
		seen[id] = struct{}{}
		m.presenceSubscribed[id] = true
		targets = append(targets, id)
	}
	addTarget(threadID)
	for _, pid := range m.threadParticipants[threadID] {
		addTarget(pid)
	}
	for fbID, waID := range m.waThreadMap {
		if waID == threadID {
			addTarget(fbID)
		}
	}
	m.mu.Unlock()

	if len(targets) == 0 {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		for _, id := range targets {
			jid := waTypes.JID{User: strconv.FormatInt(id, 10), Server: waTypes.MessengerServer}
			if err := e2ee.SubscribePresence(ctx, jid); err != nil {
				m.logger.Warn().Err(err).Int64("contact_id", id).Msg("E2EE SubscribePresence failed")
			}
		}
	}()
}

func (m *Manager) upsertThreadLocked(
	key int64,
	name string,
	snippet string,
	lastActivity int64,
	unread int64,
	hasUnread bool,
	tt table.ThreadType,
	avatarURLs []string,
	isInitial bool,
) {
	if key <= 0 || tt == table.FOLDER {
		return
	}
	th, exists := m.threads[key]
	if !exists {
		th = &Thread{ID: key}
		m.threads[key] = th
	}
	if name != "" {
		th.Name = name
	} else if th.Name == "" || strings.HasPrefix(th.Name, "Thread ") {
		if cname := m.contacts[key]; cname != "" {
			th.Name = cname
		} else if th.Name == "" {
			th.Name = fmt.Sprintf("Thread %d", key)
		}
	}
	if snippet != "" || !exists {
		th.Snippet = snippet
	}
	if lastActivity > th.LastActivityMs {
		th.LastActivityMs = lastActivity
	}
	if hasUnread {
		th.UnreadCount = unread
	}
	if tt != 0 {
		if tt.IsWhatsApp() {
			th.ThreadType = int64(tt)
			th.Encrypted = true
		} else if !th.Encrypted {
			th.ThreadType = int64(tt)
		}
	}
	if th.ThreadType == 0 || table.ThreadType(th.ThreadType).IsOneToOne() {
		if m.contactOnline[key] {
			th.Online = true
		} else {
			for _, pid := range m.threadParticipants[key] {
				if m.contactOnline[pid] {
					th.Online = true
					break
				}
			}
		}
		if la := m.contactLastActive[key]; la > th.LastActiveMs {
			th.LastActiveMs = la
		} else {
			for _, pid := range m.threadParticipants[key] {
				if la := m.contactLastActive[pid]; la > th.LastActiveMs {
					th.LastActiveMs = la
					break
				}
			}
		}
	}
	m.queueThreadAvatarLocked(th, avatarURLs)
	if !isInitial {
		cp := *th
		m.pushEventLocked(Event{Type: "thread_update", ThreadID: th.ID, Thread: &cp})
	}
}

func extractAISuggestions(xma *table.WrappedXMA) []string {
	if xma == nil || xma.LSInsertXmaAttachment == nil {
		return nil
	}
	raw := []string{
		xma.Cta1Title,
		xma.Cta2Title,
		xma.Cta3Title,
		xma.DefaultCtaTitle,
		xma.ListItemTitleText1,
		xma.ListItemTitleText2,
		xma.ListItemTitleText3,
	}
	if xma.CTA != nil {
		raw = append(raw, xma.CTA.Title)
	}
	var out []string
	seen := make(map[string]bool)
	for _, s := range raw {
		s = strings.TrimSpace(s)
		if s == "" || len([]rune(s)) > 80 {
			continue
		}
		lower := strings.ToLower(s)
		if lower == "view" || lower == "open" || lower == "learn more" || lower == "see more" {
			continue
		}
		if seen[lower] {
			continue
		}
		seen[lower] = true
		out = append(out, s)
		if len(out) >= 4 {
			break
		}
	}
	return out
}

func (m *Manager) ingestWrappedMessageLocked(wm *table.WrappedMessage, isInitial bool) {
	if wm == nil || wm.LSInsertMessage == nil || wm.ThreadKey <= 0 || wm.MessageId == "" {
		return
	}
	threadID := m.mapThreadKeyLocked(wm.ThreadKey)
	text := wm.Text
	isMetaAI := (threadID == MetaAIMessengerID || wm.SenderId == MetaAIMessengerID) && wm.SenderId != m.userID
	if isMetaAI {
		text = cleanAIMarkdown(text)
	}
	var (
		kind, callType                                                    string
		callMissed                                                        bool
		needPollFetch                                                     bool
		pollID                                                            int64
		pollQuestion                                                      string
		pollOptions                                                       []PollOptionView
		suggestions                                                       []string
		imgURL, imgMime, xmaURL, xmaTitle, xmaDesc, xmaPreviewURL, xmaMime string
		fileURL, fileName, fileMime                                       string
		fileSize                                                          int64
	)
	if wm.PollID != 0 {
		var pollText string
		var isAnchor bool
		pollText, isAnchor, needPollFetch = m.ingestPollWrappedMessageLocked(threadID, wm, isInitial)
		if pollText != "" {
			text = pollText
		}
		if isAnchor {
			kind = "poll"
			pollID = wm.PollID
			if ps := m.polls[wm.PollID]; ps != nil {
				pollQuestion = ps.Question
				pollOptions = buildPollOptionViews(ps.Options, ps.Votes, m.userID)
			}
		} else {
			kind = "system"
		}
	}

	for _, blob := range wm.BlobAttachments {
		if strings.HasPrefix(blob.PlayableUrlMimeType, "image/") && blob.PlayableUrl != "" {
			imgURL = blob.PlayableUrl
			imgMime = blob.PlayableUrlMimeType
			break
		}
		if blob.PlayableUrl != "" && (blob.Filename != "" || blob.PlayableUrlMimeType != "" ||
			blob.AttachmentType == table.AttachmentTypeFile || blob.AttachmentType == table.AttachmentTypeVideo || blob.AttachmentType == table.AttachmentTypeAudio) {
			fileURL = blob.PlayableUrl
			fileMime = blob.PlayableUrlMimeType
			if fileMime == "" {
				fileMime = blob.AttachmentMimeType
			}
			fileSize = blob.Filesize
			fileName = sanitizeFileName(blob.Filename)
			if fileName == "" {
				fileName = defaultAttachmentName(fileMime, blob.AttachmentType)
			}
			if imgURL == "" && blob.PreviewUrl != "" {
				imgURL = blob.PreviewUrl
				imgMime = blob.PreviewUrlMimeType
			}
			break
		}
		if blob.PreviewUrl != "" {
			imgURL = blob.PreviewUrl
			imgMime = blob.PreviewUrlMimeType
			break
		}
	}
	if imgURL == "" && fileURL == "" {
		for _, att := range wm.Attachments {
			if att.PlayableUrl != "" && strings.HasPrefix(att.PlayableUrlMimeType, "image/") {
				imgURL = att.PlayableUrl
				imgMime = att.PlayableUrlMimeType
				break
			}
			if att.ImageUrl != "" {
				imgURL = att.ImageUrl
				imgMime = att.ImageUrlMimeType
				break
			}
			if att.PlayableUrl != "" {
				fileURL = att.PlayableUrl
				fileMime = att.PlayableUrlMimeType
				if fileMime == "" {
					fileMime = att.AttachmentMimeType
				}
				fileSize = att.Filesize
				fileName = sanitizeFileName(att.Filename)
				if fileName == "" {
					fileName = defaultAttachmentName(fileMime, att.AttachmentType)
				}
				if imgURL == "" {
					if att.PreviewUrl != "" {
						imgURL = att.PreviewUrl
						imgMime = att.PreviewUrlMimeType
					} else if att.ImageUrl != "" {
						imgURL = att.ImageUrl
						imgMime = att.ImageUrlMimeType
					}
				}
				break
			}
			if att.PreviewUrl != "" {
				imgURL = att.PreviewUrl
				imgMime = att.PreviewUrlMimeType
				break
			}
		}
	}
	if imgURL == "" && fileURL == "" {
		for _, st := range wm.Stickers {
			if st.PlayableUrl != "" {
				imgURL = st.PlayableUrl
				imgMime = st.PlayableUrlMimeType
				break
			}
			if st.PreviewUrl != "" {
				imgURL = st.PreviewUrl
				imgMime = st.PreviewUrlMimeType
				break
			}
			if st.ImageUrl != "" {
				imgURL = st.ImageUrl
				imgMime = st.ImageUrlMimeType
				break
			}
		}
	}
	for _, xma := range wm.XMAAttachments {
		if wm.PollID != 0 && xma.CTA != nil && strings.HasPrefix(xma.CTA.Type_, "xma_poll_") {
			continue
		}
		if ok, ct, cm, csum := parseWrappedXMACall(xma); ok {
			kind = "call"
			callType = ct
			callMissed = cm
			if text == "" {
				text = csum
			}
			break
		}
		if isMetaAI {
			for _, sg := range extractAISuggestions(xma) {
				if !slices.Contains(suggestions, sg) {
					suggestions = append(suggestions, sg)
					if len(suggestions) >= 4 {
						break
					}
				}
			}
			if text == "" {
				if body := strings.TrimSpace(firstNonEmpty(xma.CaptionBodyText, xma.BodyText, xma.DescriptionText)); body != "" {
					text = cleanAIMarkdown(body)
				}
			}
			bestAIImg := firstNonEmpty(xma.PreviewUrlLarge, xma.PreviewUrl, xma.HeaderImageUrl)
			if imgURL == "" && bestAIImg != "" && xma.ActionUrl == "" {
				imgURL = bestAIImg
				imgMime = firstNonEmpty(xma.PreviewUrlMimeType, xma.HeaderImageUrlMimeType, "image/jpeg")
				continue
			}
		}
		if xma.TitleText != "" || xma.ActionUrl != "" || xma.PreviewUrl != "" {
			xmaURL = unwrapFBRedirectURL(xma.ActionUrl)
			if !isValidHTTPURL(xmaURL) {
				xmaURL = ""
			}
			xmaTitle = xma.TitleText
			xmaDesc = xma.SubtitleText
			if xmaTitle == "" && xmaURL == "" && imgURL == "" && fileURL == "" {
				imgURL = xma.PreviewUrl
				imgMime = xma.PreviewUrlMimeType
			} else {
				xmaPreviewURL = xma.PreviewUrl
				xmaMime = xma.PreviewUrlMimeType
			}
			break
		}
	}
	if xmaURL == "" && text != "" && kind != "call" {
		xmaURL = extractFirstHTTPURL(text)
	}

	mediaDir := m.mediaDir()
	imgKey := "fb-img-" + wm.MessageId
	xmaKey := "fb-xma-" + wm.MessageId
	fileKey := "fb-file-" + wm.MessageId
	cachedImg := ""
	if imgURL != "" {
		cachedImg = findCachedMedia(mediaDir, imgKey)
	}
	cachedXMA := ""
	if xmaPreviewURL != "" {
		cachedXMA = findCachedMedia(mediaDir, xmaKey)
	}
	cachedFile := ""
	if fileURL != "" {
		cachedFile = findCachedFile(mediaDir, fileKey)
		if kind == "" {
			kind = "file"
		}
	}

	if wm.IsUnsent {
		text = "[unsent]"
	} else if text == "" {
		switch {
		case kind == "call":
			// Summary populated above.
		case cachedFile != "" || fileURL != "":
			if cachedFile == "" && fileName == "" {
				fileName = "Attachment"
			}
		case cachedImg != "" || imgURL != "":
			if cachedImg == "" {
				text = "[image]"
			}
		case xmaTitle != "" || xmaURL != "":
			// Link preview card carries the title/URL.
		case len(wm.Stickers) > 0 || wm.StickerId != 0:
			text = "[sticker]"
		case len(wm.BlobAttachments) > 0 || len(wm.Attachments) > 0 || len(wm.XMAAttachments) > 0:
			text = "[attachment]"
		default:
			return
		}
	}

	var reactions map[string]string
	if len(wm.Reactions) > 0 {
		reactions = make(map[string]string, len(wm.Reactions))
		for _, r := range wm.Reactions {
			if r != nil && r.Reaction != "" {
				reactions[strconv.FormatInt(r.ActorId, 10)] = r.Reaction
			}
		}
		if len(reactions) == 0 {
			reactions = nil
		}
	}

	if kind == "" && (wm.IsAdminMessage || isPollAdminText(text)) {
		kind = "system"
	}

	senderName := m.resolveSenderNameLocked(wm.SenderId, wm.SenderId == m.userID, "")
	msg := &Message{
		ID:            wm.MessageId,
		ThreadID:      threadID,
		SenderID:      wm.SenderId,
		SenderName:    senderName,
		Text:          text,
		Kind:          kind,
		CallType:      callType,
		CallMissed:    callMissed,
		PollID:        pollID,
		PollQuestion:  pollQuestion,
		PollOptions:   pollOptions,
		FileName:      fileName,
		FileSize:      fileSize,
		FileMime:      fileMime,
		FilePath:      cachedFile,
		ImagePath:     cachedImg,
		LinkURL:       xmaURL,
		LinkTitle:     xmaTitle,
		LinkDesc:      xmaDesc,
		LinkImagePath: cachedXMA,
		Suggestions:   suggestions,
		Reactions:     reactions,
		TimestampMs:   wm.TimestampMs,
		IsSelf:        wm.SenderId == m.userID,
	}
	m.upsertMessageLocked(msg, !isInitial)
	m.signalHistoryWaitersLocked(threadID)
	if needPollFetch {
		go m.fetchPollDetails(wm.ThreadKey, threadID, wm.PollID)
	}
	if !isInitial && wm.SenderId != m.userID && wm.SenderId > 0 && m.contacts[wm.SenderId] == "" {
		go m.resolveUnknownSenders(threadID)
	}

	if imgURL != "" && cachedImg == "" {
		go m.asyncDownloadMessageAttachment(threadID, wm.MessageId, imgURL, "", imgMime, imgKey, "image")
	}
	if xmaPreviewURL != "" && cachedXMA == "" {
		go m.asyncDownloadMessageAttachment(threadID, wm.MessageId, xmaPreviewURL, "", xmaMime, xmaKey, "link_preview")
	}
	if fileURL != "" && cachedFile == "" {
		go m.asyncDownloadMessageAttachment(threadID, wm.MessageId, fileURL, fileName, fileMime, fileKey, "file")
	}
}

func defaultAttachmentName(mimeType string, attType table.AttachmentType) string {
	ext := extForFile("", mimeType, nil)
	switch {
	case attType == table.AttachmentTypeAudio || strings.HasPrefix(strings.ToLower(mimeType), "audio/"):
		return "audio" + ext
	case attType == table.AttachmentTypeVideo || strings.HasPrefix(strings.ToLower(mimeType), "video/"):
		return "video" + ext
	default:
		return "file" + ext
	}
}

func parseWrappedXMACall(xma *table.WrappedXMA) (ok bool, callType string, missed bool, summary string) {
	if xma == nil || xma.CTA == nil || !strings.HasPrefix(strings.ToLower(xma.CTA.Type_), "xma_rtc_") {
		return false, "", false, ""
	}
	ctaType := strings.ToLower(xma.CTA.Type_)
	isVideo := strings.Contains(ctaType, "video")
	missed = strings.Contains(ctaType, "missed")
	ongoing := strings.Contains(ctaType, "ongoing")
	callType = "audio"
	if isVideo {
		callType = "video"
	}
	title := strings.TrimSpace(xma.TitleText)
	sub := strings.TrimSpace(xma.SubtitleText)
	switch {
	case title != "" && sub != "":
		summary = title + " (" + sub + ")"
	case title != "":
		summary = title
	default:
		summary = formatCallSummary(isVideo, missed, ongoing, 0)
	}
	return true, callType, missed, summary
}

func (m *Manager) asyncDownloadMessageAttachment(threadID int64, msgID, rawURL, fileName, mimeType, cacheKey, target string) {
	var localPath string
	if target == "file" {
		localPath = m.downloadHTTPFile(context.Background(), rawURL, fileName, mimeType, cacheKey)
	} else {
		localPath = m.downloadHTTPImage(context.Background(), rawURL, mimeType, cacheKey)
	}
	if localPath == "" {
		return
	}
	m.mu.Lock()
	var updated *Message
	for _, existing := range m.messages[threadID] {
		if existing.ID == msgID {
			switch target {
			case "link_preview":
				existing.LinkImagePath = localPath
			case "file":
				existing.FilePath = localPath
				if existing.Kind == "" {
					existing.Kind = "file"
				}
				if isMediaPlaceholder(existing.Text) {
					existing.Text = ""
				}
			default:
				existing.ImagePath = localPath
				if isMediaPlaceholder(existing.Text) {
					existing.Text = ""
				}
			}
			cp := cloneMessage(existing)
			updated = &cp
			break
		}
	}
	if updated != nil {
		m.pushEventLocked(Event{Type: "message", ThreadID: threadID, Message: updated})
	}
	m.mu.Unlock()
	if updated != nil {
		go m.persistCacheSnapshot()
	}
}

func (m *Manager) applyReactionLocked(threadID int64, targetMsgID, actorID, emoji string, publish bool) bool {
	if threadID <= 0 || targetMsgID == "" || actorID == "" {
		return false
	}
	for _, msg := range m.messages[threadID] {
		if msg.ID != targetMsgID {
			continue
		}
		if emoji == "" {
			if _, exists := msg.Reactions[actorID]; !exists {
				return false
			}
			delete(msg.Reactions, actorID)
			if len(msg.Reactions) == 0 {
				msg.Reactions = nil
			}
		} else {
			if msg.Reactions == nil {
				msg.Reactions = make(map[string]string)
			} else if msg.Reactions[actorID] == emoji {
				return false
			}
			msg.Reactions[actorID] = emoji
		}
		if publish {
			cp := cloneMessage(msg)
			m.pushEventLocked(Event{Type: "message", ThreadID: threadID, Message: &cp})
		}
		return true
	}
	return false
}

func isMediaPlaceholder(text string) bool {
	return text == "[E2EE message]" ||
		text == "[E2EE image]" ||
		text == "[E2EE sticker]" ||
		text == "[E2EE attachment]" ||
		text == "[E2EE file]" ||
		text == "[E2EE audio]" ||
		text == "[E2EE video]" ||
		text == "[image]" ||
		text == "[sticker]" ||
		text == "[video]" ||
		text == "[audio]" ||
		text == "[attachment]"
}

func messageSnippet(msg *Message) string {
	if msg == nil {
		return ""
	}
	if msg.Text != "" {
		return msg.Text
	}
	if msg.Kind == "call" {
		return formatCallSummary(msg.CallType == "video", msg.CallMissed, false, 0)
	}
	if msg.FileName != "" {
		return "[File] " + msg.FileName
	}
	if msg.FilePath != "" {
		return "[File]"
	}
	if msg.ImagePath != "" {
		return "[Image]"
	}
	if msg.LinkTitle != "" {
		return msg.LinkTitle
	}
	return msg.LinkURL
}

func (m *Manager) latestMessageSnippetLocked(threadID int64) string {
	list := m.messages[threadID]
	if len(list) == 0 {
		return ""
	}
	return messageSnippet(list[len(list)-1])
}

func (m *Manager) refreshThreadSnippetFromMsgLocked(msg *Message, publish bool) {
	if msg == nil {
		return
	}
	th, ok := m.threads[msg.ThreadID]
	if !ok {
		return
	}
	list := m.messages[msg.ThreadID]
	isLatest := len(list) > 0 && list[len(list)-1].ID == msg.ID
	if msg.TimestampMs < th.LastActivityMs && !(isLatest && strings.TrimSpace(th.Snippet) == "") {
		return
	}
	if msg.TimestampMs > th.LastActivityMs {
		th.LastActivityMs = msg.TimestampMs
	}
	if snippet := messageSnippet(msg); snippet != "" && th.Snippet != snippet {
		th.Snippet = snippet
		if publish {
			cp := *th
			m.pushEventLocked(Event{Type: "thread_update", ThreadID: th.ID, Thread: &cp})
		}
	}
}

func (m *Manager) applyMessageEditLocked(threadID int64, messageID, newText string, publish bool) bool {
	if messageID == "" || newText == "" {
		return false
	}
	updateMsg := func(tid int64, msgs []*Message) bool {
		for _, msg := range msgs {
			if msg == nil || msg.ID != messageID {
				continue
			}
			if msg.Kind == "unsent" {
				return false
			}
			edText := newText
			if (tid == MetaAIMessengerID || msg.SenderID == MetaAIMessengerID) && !msg.IsSelf {
				edText = cleanAIMarkdown(edText)
			}
			if msg.Text == edText {
				return false
			}
			msg.Text = edText
			m.refreshThreadSnippetFromMsgLocked(msg, publish)
			if publish {
				cp := cloneMessage(msg)
				m.pushEventLocked(Event{Type: "message", ThreadID: tid, Message: &cp})
			}
			return true
		}
		return false
	}
	if threadID > 0 {
		if updateMsg(threadID, m.messages[threadID]) {
			return true
		}
	}
	for tid, msgs := range m.messages {
		if tid == threadID {
			continue
		}
		if updateMsg(tid, msgs) {
			return true
		}
	}
	return false
}

func (m *Manager) upsertMessageLocked(msg *Message, publish bool) {
	m.enrichCallMessageDurationLocked(msg)
	if m.messages == nil {
		m.messages = make(map[int64][]*Message)
	}
	if m.msgSeen == nil {
		m.msgSeen = make(map[int64]map[string]struct{})
	}
	seen, ok := m.msgSeen[msg.ThreadID]
	if !ok {
		seen = make(map[string]struct{})
		m.msgSeen[msg.ThreadID] = seen
	}
	if _, dup := seen[msg.ID]; dup {
		for _, existing := range m.messages[msg.ThreadID] {
			if existing.ID != msg.ID {
				continue
			}
			changed := false
			if existing.Kind == "call" && !existing.CallMissed && !hasCallDuration(existing.Text) && hasCallDuration(msg.Text) {
				existing.Text = msg.Text
				changed = true
			}
			if existing.Kind != "unsent" && existing.Kind != "call" && msg.Text != "" && !isMediaPlaceholder(msg.Text) && msg.Text != existing.Text {
				existing.Text = msg.Text
				changed = true
			}
			if strings.HasPrefix(msg.Text, "[Poll]") && msg.Text != existing.Text {
				existing.Text = msg.Text
				changed = true
			}
			if msg.Kind == "poll" || msg.PollID != 0 {
				if existing.Kind != "poll" {
					existing.Kind = "poll"
					changed = true
				}
				if msg.PollID != 0 && existing.PollID != msg.PollID {
					existing.PollID = msg.PollID
					changed = true
				}
				if msg.PollQuestion != "" && existing.PollQuestion != msg.PollQuestion {
					existing.PollQuestion = msg.PollQuestion
					changed = true
				}
				if !slices.Equal(existing.PollOptions, msg.PollOptions) && len(msg.PollOptions) > 0 {
					existing.PollOptions = slices.Clone(msg.PollOptions)
					changed = true
				}
			}
			if existing.Kind == "" && msg.Kind != "" {
				existing.Kind = msg.Kind
				if existing.CallType == "" {
					existing.CallType = msg.CallType
				}
				existing.CallMissed = msg.CallMissed
				if isMediaPlaceholder(existing.Text) && msg.Kind != "call" {
					existing.Text = ""
				}
				changed = true
			}
			if existing.FileName == "" && msg.FileName != "" {
				existing.FileName = msg.FileName
				if isMediaPlaceholder(existing.Text) {
					existing.Text = ""
				}
				changed = true
			}
			if existing.FileSize == 0 && msg.FileSize > 0 {
				existing.FileSize = msg.FileSize
				changed = true
			}
			if existing.FileMime == "" && msg.FileMime != "" {
				existing.FileMime = msg.FileMime
				changed = true
			}
			if existing.FilePath == "" && msg.FilePath != "" {
				existing.FilePath = msg.FilePath
				if isMediaPlaceholder(existing.Text) {
					existing.Text = ""
				}
				changed = true
			}
			if existing.ImagePath == "" && msg.ImagePath != "" {
				existing.ImagePath = msg.ImagePath
				if isMediaPlaceholder(existing.Text) {
					existing.Text = ""
				}
				changed = true
			}
			if existing.LinkURL == "" && msg.LinkURL != "" {
				existing.LinkURL = msg.LinkURL
				changed = true
			}
			if existing.LinkTitle == "" && msg.LinkTitle != "" {
				existing.LinkTitle = msg.LinkTitle
				if isMediaPlaceholder(existing.Text) {
					existing.Text = ""
				}
				changed = true
			}
			if existing.LinkDesc == "" && msg.LinkDesc != "" {
				existing.LinkDesc = msg.LinkDesc
				changed = true
			}
			if len(msg.Suggestions) > 0 && !slices.Equal(existing.Suggestions, msg.Suggestions) {
				existing.Suggestions = slices.Clone(msg.Suggestions)
				changed = true
			}
			if existing.LinkImagePath == "" && msg.LinkImagePath != "" {
				existing.LinkImagePath = msg.LinkImagePath
				changed = true
			}
			if len(msg.Reactions) > 0 {
				if existing.Reactions == nil {
					existing.Reactions = make(map[string]string, len(msg.Reactions))
				}
				for actor, emoji := range msg.Reactions {
					if emoji != "" && existing.Reactions[actor] != emoji {
						existing.Reactions[actor] = emoji
						changed = true
					}
				}
			}
			if changed {
				m.refreshThreadSnippetFromMsgLocked(existing, publish)
				if publish {
					cp := cloneMessage(existing)
					m.pushEventLocked(Event{Type: "message", ThreadID: msg.ThreadID, Message: &cp})
				}
			}
			break
		}
		return
	}
	seen[msg.ID] = struct{}{}

	list := append(m.messages[msg.ThreadID], msg)
	sort.Slice(list, func(i, j int) bool {
		if list[i].TimestampMs != list[j].TimestampMs {
			return list[i].TimestampMs < list[j].TimestampMs
		}
		return list[i].ID < list[j].ID
	})
	if len(list) > maxMessagesPerChat {
		dropped := list[:len(list)-maxMessagesPerChat]
		for _, d := range dropped {
			delete(seen, d.ID)
		}
		list = list[len(list)-maxMessagesPerChat:]
	}
	m.messages[msg.ThreadID] = list

	m.refreshThreadSnippetFromMsgLocked(msg, publish)

	if publish {
		cp := cloneMessage(msg)
		m.pushEventLocked(Event{Type: "message", ThreadID: msg.ThreadID, Message: &cp})
		if msg.LinkURL != "" && (msg.LinkTitle == "" || msg.LinkDesc == "" || msg.LinkImagePath == "") {
			go m.scheduleLinkPreview(msg.ThreadID, msg.ID, msg.LinkURL)
		}
	}
}
