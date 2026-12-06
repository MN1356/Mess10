package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"go.mau.fi/mautrix-meta/pkg/messagix"
	"go.mau.fi/mautrix-meta/pkg/messagix/bloks"
	"go.mau.fi/mautrix-meta/pkg/messagix/cookies"
	"go.mau.fi/mautrix-meta/pkg/messagix/httpclient"
	"go.mau.fi/mautrix-meta/pkg/messagix/loginerrors"
	"go.mau.fi/mautrix-meta/pkg/messagix/types"
	"maunium.net/go/mautrix/bridgev2"
)

// NativeLoginField describes one prompt field in a multi-step Bloks login flow.
type NativeLoginField struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Type         string   `json:"type"`
	Description  string   `json:"description,omitempty"`
	DefaultValue string   `json:"default_value,omitempty"`
	Options      []string `json:"options,omitempty"`
	OptionLabels []string `json:"option_labels,omitempty"`
	Optional     bool     `json:"optional,omitempty"`
}

// NativeLoginStep represents the current UI prompt or completion state for MessengerLite login.
type NativeLoginStep struct {
	Completed    bool               `json:"completed"`
	Type         string             `json:"type,omitempty"`
	StepID       string             `json:"step_id,omitempty"`
	Instructions string             `json:"instructions,omitempty"`
	CanCancel    bool               `json:"can_cancel,omitempty"`
	ImagePath    string             `json:"image_path,omitempty"`
	Fields       []NativeLoginField `json:"fields,omitempty"`
	Status       *Status            `json:"status,omitempty"`
}

// StartNativeLogin begins a MessengerLite Bloks login session (defaulting to Messenger Android).
func (m *Manager) StartNativeLogin(ctx context.Context, platformName string) (*NativeLoginStep, error) {
	plat := parseNativePlatform(platformName)

	m.nativeLoginMu.Lock()
	defer m.nativeLoginMu.Unlock()
	m.resetNativeLoginLocked()

	dev := m.loadKnownLoginDevice()
	cli := messagix.NewClient(
		&cookies.Cookies{Platform: plat},
		m.logger.With().Str("component", "messagix-login").Logger(),
		&messagix.Config{},
	)
	if dev != nil && cli.MessengerLite != nil {
		cli.MessengerLite.SetLoginDevice(dev)
	}
	m.nativeLoginCli = cli
	m.nativeLoginPlat = plat

	return m.runNativeLoginStepLocked(ctx, cli, plat, nil)
}

// SubmitNativeLogin submits user input (or cookie fallback) to advance the active native login flow.
func (m *Manager) SubmitNativeLogin(ctx context.Context, inputs map[string]string, cookiesRaw string) (*NativeLoginStep, error) {
	if strings.TrimSpace(cookiesRaw) != "" {
		return m.submitNativeCookieFallback(ctx, cookiesRaw)
	}

	m.nativeLoginMu.Lock()
	defer m.nativeLoginMu.Unlock()
	if m.nativeLoginCli == nil || m.nativeLoginCli.MessengerLite == nil {
		return nil, fmt.Errorf("%w: native login session is not active", ErrBadInput)
	}
	clean := make(map[string]string, len(inputs))
	for k, v := range inputs {
		clean[k] = v
	}
	return m.runNativeLoginStepLocked(ctx, m.nativeLoginCli, m.nativeLoginPlat, clean)
}

// CancelNativeLogin cancels a pending wait step or steps back in the Bloks flow.
func (m *Manager) CancelNativeLogin(ctx context.Context) (*NativeLoginStep, error) {
	m.mu.Lock()
	cancel := m.nativeLoginCancel
	m.mu.Unlock()
	if cancel != nil {
		cancel(bridgev2.ErrLoginStepCancelled)
	}

	m.nativeLoginMu.Lock()
	defer m.nativeLoginMu.Unlock()
	if m.nativeLoginCli == nil || m.nativeLoginCli.MessengerLite == nil {
		return nil, fmt.Errorf("%w: native login session is not active", ErrBadInput)
	}
	if err := m.nativeLoginCli.MessengerLite.CancelLoginStep(ctx); err != nil {
		m.resetNativeLoginLocked()
		return nil, formatNativeLoginErr(err)
	}
	return m.runNativeLoginStepLocked(ctx, m.nativeLoginCli, m.nativeLoginPlat, nil)
}

func (m *Manager) resetNativeLoginLocked() {
	m.mu.Lock()
	cancel := m.nativeLoginCancel
	m.nativeLoginCancel = nil
	m.mu.Unlock()
	if cancel != nil {
		cancel(errors.New("superseded by new login"))
	}
	m.nativeLoginCli = nil
	m.nativeLoginPlat = types.Unset
}

func (m *Manager) submitNativeCookieFallback(ctx context.Context, raw string) (*NativeLoginStep, error) {
	parsed := ParseCookieBundle(raw)
	if parsed[string(cookies.FBCookieXS)] == "" ||
		parsed[string(cookies.FBCookieCUser)] == "" ||
		parsed[string(cookies.MetaCookieDatr)] == "" {
		return nil, fmt.Errorf("%w: could not find xs, c_user, and datr in pasted cookies", ErrBadInput)
	}

	m.nativeLoginMu.Lock()
	cli := m.nativeLoginCli
	plat := m.nativeLoginPlat
	m.nativeLoginMu.Unlock()

	if plat == types.Unset {
		plat = types.MessengerLiteAndroid
	}
	if cli != nil && cli.MessengerLite != nil {
		webCookies := &cookies.Cookies{Platform: types.Facebook}
		webMap := make(map[cookies.MetaCookieName]string, len(parsed))
		for k, v := range parsed {
			webMap[cookies.MetaCookieName(k)] = v
		}
		webCookies.UpdateValues(webMap)

		dev := &types.MessengerLoginDevice{}
		if known := m.loadKnownLoginDevice(); known != nil {
			*dev = *known
		}
		nativeCookies, nativeSession, err := cli.MessengerLite.ExchangeCookiesForNativeSession(ctx, webCookies, dev)
		if err == nil && nativeCookies != nil {
			m.mu.Lock()
			m.loginDevice = cloneLoginDevice(dev)
			m.mu.Unlock()
			if connErr := m.completeNativeSession(ctx, types.MessengerLiteAndroid, nativeCookies, nativeSession, dev); connErr != nil {
				return nil, connErr
			}
			m.nativeLoginMu.Lock()
			m.resetNativeLoginLocked()
			m.nativeLoginMu.Unlock()
			st := m.Status()
			return &NativeLoginStep{Completed: true, Type: "complete", Status: &st}, nil
		}
		m.logger.Warn().Err(err).Msg("Cookie-to-native exchange failed, falling back to web session")
	}

	if err := m.loginWithCookieMap(ctx, parsed, true); err != nil {
		return nil, err
	}
	m.nativeLoginMu.Lock()
	m.resetNativeLoginLocked()
	m.nativeLoginMu.Unlock()
	st := m.Status()
	return &NativeLoginStep{Completed: true, Type: "complete", Status: &st}, nil
}

func (m *Manager) runNativeLoginStepLocked(
	ctx context.Context,
	cli *messagix.Client,
	plat types.Platform,
	inputs map[string]string,
) (*NativeLoginStep, error) {
	stepCtx, cancel := context.WithCancelCause(ctx)
	m.mu.Lock()
	m.nativeLoginCancel = cancel
	m.mu.Unlock()
	defer func() {
		cancel(nil)
		m.mu.Lock()
		m.nativeLoginCancel = nil
		m.mu.Unlock()
	}()

	step, newCookies, err := cli.MessengerLite.DoLoginSteps(stepCtx, inputs)
	dev := cli.MessengerLite.GetLoginDevice()
	if dev.DeviceID != uuid.Nil {
		m.mu.Lock()
		m.loginDevice = cloneLoginDevice(&dev)
		m.mu.Unlock()
	}

	if err != nil {
		if errors.Is(err, loginerrors.PhoneNumber) {
			return &NativeLoginStep{
				Type:         "cookies",
				StepID:       "phone_cookies",
				Instructions: "Meta requires phone/browser verification. Paste Facebook cookies below to link your session.",
			}, nil
		}
		m.logger.Warn().Err(err).Msg("Native MessengerLite login step error")
		return nil, formatNativeLoginErr(err)
	}

	if step != nil {
		out := m.convertBridgeLoginStep(step)
		return out, nil
	}
	if newCookies == nil {
		return nil, errors.New("login finished without session cookies")
	}

	ns := cli.MessengerLite.GetNativeSession()
	if err := m.completeNativeSession(ctx, plat, newCookies, ns, &dev); err != nil {
		return nil, err
	}
	m.resetNativeLoginLocked()
	st := m.Status()
	return &NativeLoginStep{
		Completed: true,
		Type:      "complete",
		Status:    &st,
	}, nil
}

func (m *Manager) completeNativeSession(
	ctx context.Context,
	plat types.Platform,
	newCookies *cookies.Cookies,
	ns *types.NativeSession,
	dev *types.MessengerLoginDevice,
) error {
	cookieMap := make(map[string]string)
	for k, v := range newCookies.GetAll() {
		if v != "" {
			cookieMap[string(k)] = v
		}
	}
	targetPlat := plat
	if targetPlat.IsMessengerLite() && ns == nil {
		targetPlat = types.Facebook
	}
	err := m.loginWithSession(ctx, targetPlat, cookieMap, ns, cloneLoginDevice(dev), true)
	if err != nil && targetPlat.IsMessengerLite() && errors.Is(err, httpclient.ErrPageInternalServerError) {
		m.logger.Warn().Err(err).Msg("Retrying MessengerLite login on messenger.com after HTTP 500")
		err = m.loginWithSession(ctx, types.Messenger, cookieMap, ns, cloneLoginDevice(dev), true)
	}
	return err
}

func (m *Manager) convertBridgeLoginStep(step *bridgev2.LoginStep) *NativeLoginStep {
	out := &NativeLoginStep{
		Type:         string(step.Type),
		StepID:       step.StepID,
		Instructions: strings.TrimSpace(step.Instructions.String()),
	}
	if step.DisplayAndWaitParams != nil {
		out.CanCancel = step.DisplayAndWaitParams.CanCancel
		if out.Instructions == "" && step.DisplayAndWaitParams.Data != "" {
			out.Instructions = step.DisplayAndWaitParams.Data
		}
	}
	if step.UserInputParams != nil {
		out.CanCancel = step.UserInputParams.CanCancel
		for _, att := range step.UserInputParams.Attachments {
			if att != nil && len(att.Content) > 0 && strings.HasPrefix(strings.ToLower(att.Info.MimeType), "image/") {
				if p, err := saveMediaBytes(m.mediaDir(), "login-captcha-"+uuid.NewString(), att.Info.MimeType, att.Content); err == nil {
					out.ImagePath = p
					break
				}
			}
		}
		for _, f := range step.UserInputParams.Fields {
			nf := NativeLoginField{
				ID:           f.ID,
				Name:         strings.TrimSpace(f.Name.String()),
				Type:         string(f.Type),
				Description:  strings.TrimSpace(f.Description.String()),
				DefaultValue: f.DefaultValue,
				Optional:     f.Optional,
			}
			for _, opt := range f.Options {
				nf.Options = append(nf.Options, opt.Value)
				lbl := strings.TrimSpace(opt.Label.String())
				if lbl == "" {
					lbl = opt.Value
				}
				nf.OptionLabels = append(nf.OptionLabels, lbl)
			}
			out.Fields = append(out.Fields, nf)
		}
	}
	return out
}

func (m *Manager) loadKnownLoginDevice() *types.MessengerLoginDevice {
	m.mu.RLock()
	ld := cloneLoginDevice(m.loginDevice)
	m.mu.RUnlock()
	if ld != nil && ld.DeviceID != uuid.Nil {
		return ld
	}
	st, err := m.store.Load()
	if err == nil && st != nil && len(st.LoginDevice) > 0 {
		var parsed types.MessengerLoginDevice
		if json.Unmarshal(st.LoginDevice, &parsed) == nil && parsed.DeviceID != uuid.Nil {
			return &parsed
		}
	}
	return nil
}

func cloneLoginDevice(ld *types.MessengerLoginDevice) *types.MessengerLoginDevice {
	if ld == nil {
		return nil
	}
	cp := *ld
	return &cp
}

func cloneNativeSession(ns *types.NativeSession) *types.NativeSession {
	if ns == nil {
		return nil
	}
	cp := *ns
	return &cp
}

func parseNativePlatform(raw string) types.Platform {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "messenger-lite", "ios":
		return types.MessengerLiteIOS
	default:
		return types.MessengerLiteAndroid
	}
}

func formatNativeLoginErr(err error) error {
	if err == nil {
		return nil
	}
	var cpErr bloks.CheckpointError
	if errors.As(err, &cpErr) {
		return fmt.Errorf("Facebook security checkpoint required: please open Facebook in browser and approve this login (%w)", err)
	}
	if bloks.IsRateLimitError(err) || errors.Is(err, httpclient.ErrRateLimited) {
		return fmt.Errorf("Facebook rate limited login attempts; try again later (%w)", err)
	}
	return err
}
