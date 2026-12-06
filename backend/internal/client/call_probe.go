package client

import (
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/rs/zerolog"
	waBinary "go.mau.fi/whatsmeow/binary"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
)

type waCallProbeLogger struct {
	base   zerolog.Logger
	inner  waLog.Logger
	module string
}

func newWACallProbeLogger(base zerolog.Logger) waLog.Logger {
	return &waCallProbeLogger{
		base:  base,
		inner: waLog.Zerolog(base.With().Str("component", "whatsmeow").Logger()),
	}
}

func (l *waCallProbeLogger) Warnf(msg string, args ...any) {
	l.inner.Warnf(msg, args...)
}

func (l *waCallProbeLogger) Errorf(msg string, args ...any) {
	l.inner.Errorf(msg, args...)
}

func (l *waCallProbeLogger) Infof(msg string, args ...any) {
	l.inner.Infof(msg, args...)
}

func (l *waCallProbeLogger) Sub(module string) waLog.Logger {
	return &waCallProbeLogger{
		base:   l.base,
		inner:  l.inner.Sub(module),
		module: module,
	}
}

func isCallProbeNode(n *waBinary.Node) bool {
	if n == nil {
		return false
	}
	if n.Tag == "call" {
		return true
	}
	if n.Tag == "notification" {
		nt := strings.ToLower(fmt.Sprint(n.Attrs["type"]))
		if strings.Contains(nt, "multiway") || strings.Contains(nt, "call") || strings.Contains(nt, "rtc") || strings.Contains(nt, "voip") {
			return true
		}
	}
	for _, child := range n.GetChildren() {
		ct := strings.ToLower(child.Tag)
		if strings.Contains(ct, "multiway") || strings.Contains(ct, "call") || strings.Contains(ct, "rtc") {
			return true
		}
	}
	return false
}

func (l *waCallProbeLogger) Debugf(msg string, args ...any) {
	if l.module == "Recv" && len(args) == 1 {
		if node, ok := args[0].(*waBinary.Node); ok && isCallProbeNode(node) {
			ev := l.base.Info().
				Str("tag", node.Tag).
				Str("type", fmt.Sprint(node.Attrs["type"])).
				Str("from", fmt.Sprint(node.Attrs["from"])).
				Str("id", fmt.Sprint(node.Attrs["id"]))
			logNodeFields(ev, node).Msg("WA call probe: raw Recv node")
		}
	} else if strings.Contains(msg, "Unhandled notification") {
		l.base.Info().Str("wa_module", l.module).Msgf("WA call probe: "+msg, args...)
	}
	l.inner.Debugf(msg, args...)
}

const (
	maxProbeXMLChars = 2048
	maxProbeBinBytes = 512
)

func summarizeWANode(n *waBinary.Node) (xml string, binHex map[string]string) {
	if n == nil {
		return "", nil
	}
	xml = n.String()
	if len(xml) > maxProbeXMLChars {
		xml = xml[:maxProbeXMLChars] + "...(truncated)"
	}
	out := make(map[string]string)
	walkWANode(*n, "", out)
	if len(out) == 0 {
		return xml, nil
	}
	return xml, out
}

func walkWANode(node waBinary.Node, path string, out map[string]string) {
	curPath := node.Tag
	if path != "" {
		curPath = path + "/" + node.Tag
	}
	if _, exists := out[curPath]; exists {
		for idx := 1; ; idx++ {
			candidate := fmt.Sprintf("%s[%d]", curPath, idx)
			if _, taken := out[candidate]; !taken {
				curPath = candidate
				break
			}
		}
	}

	switch content := node.Content.(type) {
	case []byte:
		if len(content) > 0 {
			if len(content) > maxProbeBinBytes {
				out[curPath] = fmt.Sprintf("%s...(len=%d)", hex.EncodeToString(content[:maxProbeBinBytes]), len(content))
			} else {
				out[curPath] = hex.EncodeToString(content)
			}
		}
	case []waBinary.Node:
		for _, child := range content {
			walkWANode(child, curPath, out)
		}
	}
}

func logNodeFields(ev *zerolog.Event, node *waBinary.Node) *zerolog.Event {
	xml, binHex := summarizeWANode(node)
	ev = ev.Str("xml", xml)
	if len(binHex) > 0 {
		ev = ev.Interface("bin_hex", binHex)
	}
	return ev
}

func logCallMeta(ev *zerolog.Event, meta types.BasicCallMeta) *zerolog.Event {
	ev = ev.Str("call_id", meta.CallID).Str("from", meta.From.String())
	if !meta.CallCreator.IsEmpty() {
		ev = ev.Str("call_creator", meta.CallCreator.String())
	}
	if !meta.GroupJID.IsEmpty() {
		ev = ev.Str("group_jid", meta.GroupJID.String())
	}
	return ev
}

func logCallRemoteMeta(ev *zerolog.Event, remote types.CallRemoteMeta) *zerolog.Event {
	if strings.TrimSpace(remote.RemotePlatform) != "" {
		ev = ev.Str("remote_platform", remote.RemotePlatform)
	}
	if strings.TrimSpace(remote.RemoteVersion) != "" {
		ev = ev.Str("remote_version", remote.RemoteVersion)
	}
	return ev
}

func (m *Manager) logWACallEvent(rawEvt any) bool {
	switch evt := rawEvt.(type) {
	case *events.FBCallEvent:
		ev := m.logger.Info().
			Str("id", evt.ID).
			Str("from", evt.From.String()).
			Str("chat", evt.Chat.String()).
			Str("actor", evt.Actor.String()).
			Str("call_type", evt.CallType).
			Str("event_type", evt.EventType).
			Int64("duration_ms", evt.Duration.Milliseconds()).
			Str("parent_id", evt.ParentID).
			Str("server_info_data", evt.ServerInfoData)
		logNodeFields(ev, evt.Data).Msg("WA call probe: FBCallEvent")
	case *events.CallOffer:
		ev := logCallRemoteMeta(logCallMeta(m.logger.Info(), evt.BasicCallMeta), evt.CallRemoteMeta)
		logNodeFields(ev, evt.Data).Msg("WA call probe: CallOffer")
	case *events.CallOfferNotice:
		ev := logCallMeta(m.logger.Info(), evt.BasicCallMeta).
			Str("media", evt.Media).
			Str("type", evt.Type)
		logNodeFields(ev, evt.Data).Msg("WA call probe: CallOfferNotice")
	case *events.CallPreAccept:
		ev := logCallRemoteMeta(logCallMeta(m.logger.Info(), evt.BasicCallMeta), evt.CallRemoteMeta)
		logNodeFields(ev, evt.Data).Msg("WA call probe: CallPreAccept")
	case *events.CallAccept:
		ev := logCallRemoteMeta(logCallMeta(m.logger.Info(), evt.BasicCallMeta), evt.CallRemoteMeta)
		logNodeFields(ev, evt.Data).Msg("WA call probe: CallAccept")
	case *events.CallTransport:
		ev := logCallRemoteMeta(logCallMeta(m.logger.Info(), evt.BasicCallMeta), evt.CallRemoteMeta)
		logNodeFields(ev, evt.Data).Msg("WA call probe: CallTransport")
	case *events.CallRelayLatency:
		ev := logCallMeta(m.logger.Info(), evt.BasicCallMeta)
		logNodeFields(ev, evt.Data).Msg("WA call probe: CallRelayLatency")
	case *events.CallReject:
		ev := logCallMeta(m.logger.Info(), evt.BasicCallMeta)
		logNodeFields(ev, evt.Data).Msg("WA call probe: CallReject")
	case *events.CallTerminate:
		ev := logCallMeta(m.logger.Info(), evt.BasicCallMeta).
			Str("reason", evt.Reason)
		logNodeFields(ev, evt.Data).Msg("WA call probe: CallTerminate")
	case *events.UnknownCallEvent:
		logNodeFields(m.logger.Info(), evt.Node).Msg("WA call probe: UnknownCallEvent")
	default:
		return false
	}
	return true
}
