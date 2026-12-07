package client

import (
	"encoding/base64"
	"testing"
)

func TestDecodeCapturedRingRequest(t *testing.T) {
	const capturedB64 = "DQAAJAIAAIAYnAQVCBgVUk9PTToxMTE2NDgzNjM4MDQwNDM5GBQxNzQzMDIyODE0MzQ3NzY3ODA2MRQAGCxHQU53Y200b0VIWlVaVWhEWlVOVGVrZDZVa1paUTJvVzd0MmtxdlBiK3dNQTYCVR5IDzEwMDAzNTA3NTc0MTU5NCaI5NbAyGgAjBgONjE1OTcwODE3NzI5NzAaGA8xMDAwMzUwNzU3NDE1OTQlACIpLBwoAAAsHBgYY2FsbGVyX2NsaWVudF9zZXNzaW9uX2lkGAoxNzQ0ODc2NzAxAAAAHBgPMTAwMDM1MDc1NzQxNTk0GABBACwcGBljb2xsaXNpb25fY29udGV4dF9wYXlsb2FkGK8BeyJncm91cF90aHJlYWRfaWQiOm51bGwsInBlZXJfaWQiOiI2MTU5NzA4MTc3Mjk3MCIsInNlcnZlcl9pbmZvX2RhdGEiOiJHQU53Y200b0VIWlVaVWhEWlVOVGVrZDZVa1paUTJvVzd0MmtxdlBiK3dNQSIsImxpbmtfdXJsIjpudWxsLCJsaXZlX2Jyb2FkY2FzdF9pZCI6bnVsbCwiY2FsbGluZ190YWdzIjoyfQAAAEI1AhwVBBIVAAASEiwZHBgEOZAPhxgQKgMogPMxAYf6zrAMAABVPhWG8QQloH4l9gYAKBBKQXFFc2t1WEhlRHkxS3dqGBhGZHVTOWdXRUx6R0ZkQ2QrR1BDTEcwN0QAAAAVAgA="
	raw, err := base64.StdEncoding.DecodeString(capturedB64)
	if err != nil {
		t.Fatalf("decode b64: %v", err)
	}
	if len(raw) <= 8 {
		t.Fatalf("frame too short: %d", len(raw))
	}

	msg, err := DecodeSignalingMessage(raw[8:])
	if err != nil {
		t.Fatalf("DecodeSignalingMessage: %v", err)
	}

	if msg.Header.Type != 4 {
		t.Fatalf("Header.Type = %d, want 4", msg.Header.Type)
	}
	if msg.Header.ConferenceName != "ROOM:1116483638040439" {
		t.Fatalf("Header.ConferenceName = %q", msg.Header.ConferenceName)
	}
	if msg.Header.RecipientID != "100035075741594" {
		t.Fatalf("Header.RecipientID = %q", msg.Header.RecipientID)
	}
	if msg.BodyType != 8 || msg.Ring == nil {
		t.Fatalf("BodyType=%d Ring=%v, want 8 and non-nil", msg.BodyType, msg.Ring)
	}
	if msg.Ring.CallerID != "61597081772970" {
		t.Fatalf("Ring.CallerID = %q", msg.Ring.CallerID)
	}
	if msg.Ring.RingType != 0 {
		t.Fatalf("Ring.RingType = %d, want 0", msg.Ring.RingType)
	}
	if msg.Ring.E2eeMode != 2 || msg.Ring.E2eeRequired {
		t.Fatalf("E2EE = (mode=%d, required=%v), want (2, false)", msg.Ring.E2eeMode, msg.Ring.E2eeRequired)
	}
	if msg.Ring.Turn == nil {
		t.Fatal("expected non-nil Turn info")
	}
	if msg.Ring.Turn.IPv4 != "57.144.15.135" {
		t.Fatalf("Turn.IPv4 = %q, want 57.144.15.135", msg.Ring.Turn.IPv4)
	}
	if msg.Ring.Turn.UDPPort != 40003 || msg.Ring.Turn.TLSPort != 443 {
		t.Fatalf("Turn ports = (udp=%d, tls=%d), want (40003, 443)", msg.Ring.Turn.UDPPort, msg.Ring.Turn.TLSPort)
	}
	if msg.Ring.Turn.Username != "JAqEskuXHeDy1Kwj" {
		t.Fatalf("Turn.Username = %q", msg.Ring.Turn.Username)
	}
}

func TestDecodeCapturedDismissRequest(t *testing.T) {
	const capturedB64 = "DQAApAAABYAYnAEVChgVUk9PTToxMTE2NDgzNjM4MDQwNDM5GBM2NjAwODI3NzAzODY2NDc5MjczFAAYLEdBTndjbTRvRUhaTVZuQkpXV3RRZEVKcVFWcFpSWFlXN3Qya3F2UGIrd01BNgxVHkgPMTAwMDM1MDc1NzQxNTk0JqK1/8DIaACsFQIYGkFuc3dlcmVkIG9uIGFub3RoZXIgZGV2aWNlAAAVAgA="
	raw, err := base64.StdEncoding.DecodeString(capturedB64)
	if err != nil {
		t.Fatalf("decode b64: %v", err)
	}

	msg, err := DecodeSignalingMessage(raw[8:])
	if err != nil {
		t.Fatalf("DecodeSignalingMessage: %v", err)
	}

	if msg.Header.Type != 5 {
		t.Fatalf("Header.Type = %d, want 5", msg.Header.Type)
	}
	if msg.BodyType != 10 || msg.Dismiss == nil {
		t.Fatalf("BodyType=%d Dismiss=%v, want 10 and non-nil", msg.BodyType, msg.Dismiss)
	}
	if msg.Dismiss.Reason != 1 || msg.Dismiss.ReasonText != "Answered on another device" {
		t.Fatalf("Dismiss = %+v", msg.Dismiss)
	}
}

func TestEncodeRoundTrips(t *testing.T) {
	reqHdr := RTCHeader{
		Type:           4,
		ConferenceName: "ROOM:12345",
		TransactionID:  "99887766",
		ServerInfoData: "srv-info",
		ConferenceType: 15,
	}

	ringRespPayload := EncodeRingResponse(reqHdr, "1869144298", "100035075741594")
	msg, err := DecodeSignalingMessage(ringRespPayload)
	if err != nil {
		t.Fatalf("decode RingResponse: %v", err)
	}
	if msg.Header.Type != 4 || msg.Header.StatusCode != 200 || msg.Header.ConferenceName != "ROOM:12345" || msg.Header.SenderID != "100035075741594" || msg.BodyType != 9 {
		t.Fatalf("unexpected decoded RingResponse: %+v", msg)
	}

	dismissAckPayload := EncodeDismissAck(reqHdr, "1869144298")
	msg, err = DecodeSignalingMessage(dismissAckPayload)
	if err != nil {
		t.Fatalf("decode DismissAck: %v", err)
	}
	if msg.Header.Type != 5 || msg.Header.StatusCode != 200 || msg.Header.Seq != 1 || msg.BodyType != 0 {
		t.Fatalf("unexpected decoded DismissAck: %+v", msg)
	}

	hangupPayload := EncodeHangupRequest("ROOM:12345", "srv-info", "tx-1", "1869144298", "100035075741594", 2, 1)
	msg, err = DecodeSignalingMessage(hangupPayload)
	if err != nil {
		t.Fatalf("decode HangupRequest: %v", err)
	}
	if msg.Header.Type != 2 || msg.Header.Seq != 2 || msg.Header.SenderID != "100035075741594" || msg.BodyType != 5 {
		t.Fatalf("unexpected decoded HangupRequest: %+v", msg)
	}
}

func TestEncodeJoinRequest(t *testing.T) {
	keys, err := GenerateCallKeys()
	if err != nil {
		t.Fatalf("GenerateCallKeys: %v", err)
	}
	bundle := encodePreKeyBundle(keys)
	if len(bundle) != 218 {
		t.Fatalf("encodePreKeyBundle len = %d, want 218", len(bundle))
	}
	e2eeState := EncodeE2eeState(keys, 418)

	payload := EncodeJoinRequest(
		"ROOM:12345",
		"srv-info",
		"2006150056",
		"1869144298",
		"100035075741594",
		"61597081772970",
		"track-1",
		"v=0\r\no=- 1 2 IN IP4 127.0.0.1\r\n",
		1,
		e2eeState,
		nil,
	)
	msg, err := DecodeSignalingMessage(payload)
	if err != nil {
		t.Fatalf("decode JoinRequest: %v", err)
	}
	if msg.Header.Type != 0 || msg.Header.ConferenceName != "ROOM:12345" || msg.Header.TransactionID != "2006150056" || msg.Header.SenderID != "100035075741594" {
		t.Fatalf("unexpected header: %+v", msg.Header)
	}
	if msg.BodyType != 1 {
		t.Fatalf("BodyType = %d, want 1", msg.BodyType)
	}

	outPayload := EncodeJoinRequest(
		"",
		"",
		"867995524",
		"4218787900",
		"100035075741594",
		"61597081772970",
		"track-2",
		"v=0\r\n",
		0,
		e2eeState,
		[]string{"61597081772970"},
	)
	outMsg, err := DecodeSignalingMessage(outPayload)
	if err != nil {
		t.Fatalf("decode outgoing JoinRequest: %v", err)
	}
	if outMsg.Header.ConferenceName != "" || outMsg.BodyType != 1 {
		t.Fatalf("unexpected outgoing JoinRequest: %+v", outMsg)
	}

	smuAck := EncodeServerMediaUpdateResponse(RTCHeader{
		ConferenceName: "ROOM:12345",
		TransactionID:  "999",
		ServerInfoData: "srv-info",
		ConferenceType: 15,
	}, "4218787900", 10, 3)
	smuMsg, err := DecodeSignalingMessage(smuAck)
	if err != nil {
		t.Fatalf("decode ServerMediaUpdateResponse: %v", err)
	}
	if smuMsg.Header.Type != 1 || smuMsg.Header.StatusCode != 200 || smuMsg.BodyType != 4 {
		t.Fatalf("unexpected ServerMediaUpdateResponse: %+v", smuMsg)
	}

	// Verify ServerMediaUpdateRequest (#3) decodes version + PeerE2eeBundles.
	e2eeStateWithBundle := func() []byte {
		es := &compactWriter{}
		es.writeMapStringStruct(5, "615970:ep1", func(sub *compactWriter) {
			sub.writeBytes(1, bundle)
		})
		es.stop()
		return es.b
	}()
	smuReq := func() []byte {
		w := &compactWriter{}
		writeResponseHeader(w, RTCHeader{Type: 1, ConferenceName: "ROOM:1", TransactionID: "777", Seq: 7, ConferenceType: 15, Version: 5})
		b := &compactWriter{}
		b.writeStruct(3, func(smu *compactWriter) {
			smu.writeI64(2, 9)
			smu.writeMapStringStates(10, []syncStateEntry{{Key: "E2eeState", Version: 5, Data: e2eeStateWithBundle}})
		})
		b.stop()
		w.b = append(w.b, b.b...)
		return EncodeSignalingWrapper(w.b)
	}()
	decodedSMU, err := DecodeSignalingMessage(smuReq)
	if err != nil {
		t.Fatalf("decode ServerMediaUpdateRequest: %v", err)
	}
	if decodedSMU.BodyType != 3 || decodedSMU.ServerMediaUpdateVersion != 9 || len(decodedSMU.PeerE2eeBundles["615970:ep1"]) != len(bundle) {
		t.Fatalf("unexpected decoded ServerMediaUpdateRequest: %+v", decodedSMU)
	}

	// Verify ConferenceStateRequest (#11) decodes version + ParticipantStates.
	csReq := func() []byte {
		w := &compactWriter{}
		writeResponseHeader(w, RTCHeader{Type: 6, ConferenceName: "ROOM:1", TransactionID: "888", Seq: 8, ConferenceType: 15, Version: 5})
		b := &compactWriter{}
		b.writeStruct(11, func(cs *compactWriter) {
			cs.writeI64(1, 7)
			cs.writeMapStringStruct(2, "615970", func(ps *compactWriter) {
				ps.writeI32(1, 8)
			})
		})
		b.stop()
		w.b = append(w.b, b.b...)
		return EncodeSignalingWrapper(w.b)
	}()
	decodedCS, err := DecodeSignalingMessage(csReq)
	if err != nil {
		t.Fatalf("decode ConferenceStateRequest: %v", err)
	}
	if decodedCS.BodyType != 11 || decodedCS.ConferenceVersion != 7 || decodedCS.ParticipantStates["615970"] != 8 {
		t.Fatalf("unexpected decoded ConferenceStateRequest: %+v", decodedCS)
	}

	cmuPayload := EncodeClientMediaUpdateRequest(
		"ROOM:1",
		"srv-info",
		"999",
		"4218787900",
		"100035075741594",
		9,
		1,
		2,
		"track-audio",
		true,
		"track-video",
		false,
	)
	decodedCMU, err := DecodeSignalingMessage(cmuPayload)
	if err != nil {
		t.Fatalf("decode ClientMediaUpdateRequest: %v", err)
	}
	if decodedCMU.Header.Type != 9 || decodedCMU.BodyType != 15 {
		t.Fatalf("unexpected ClientMediaUpdateRequest header=%d body=%d", decodedCMU.Header.Type, decodedCMU.BodyType)
	}
}
