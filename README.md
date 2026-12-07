# MessengerX

Native BlackBerry 10 (Cascades / Qt 4.8) client for Facebook Messenger, powered by an embedded Go (`messagix` + `whatsmeow`) daemon running natively on QNX ARMv7.

## Features
- **Native Cascades UI**: tuned for 1:1 (Q10 / Classic / Passport) and 16:9 BB10 screens, with Dark OLED, Light Mode, Compact Mode, Account card, About sheet, and multi-language support.
- **Standard & E2EE chats**: text, replies, long-press floating reactions (plus full emote picker), OpenGraph link previews, unsend, typing indicators, online/last-active presence, and 6-digit PIN E2EE history restore.
- **Rich media**: photos, videos, audio, documents & ZIP archives (up to 25 MB), native Camera capture (`sys.camera.card`), Ogg/Opus voice notes, and GPS location sharing.
- **Voice & Video calls**: outgoing & incoming E2EE WebRTC/SFrame calls with QNX ALSA 48 kHz + Opus/SpeexDSP audio, bidirectional H.264 video (`libcamapi` hardware encoder + `libq10video.so` decoder), mid-call voice-to-video upgrade, camera on/off + front/rear switch, and swappable PiP preview.
- **BlackBerry 10 integration**: native BlackBerry Hub UDS account, Headless background service (with 128 MB root memory patch installer), Active Frame (`SceneCover`), and `bb.action.SHARE` invoke target.

## Project Structure
```text
MessengerX/
├── assets/              # Cascades QML screens and native BB10 icon pack
├── src/                 # C++ Cascades UI, Hub UDS, voice recorder, audio & video bridges
├── res_hub/             # Public 81x81 BlackBerry Hub icons
├── lib/                 # Bundled QNX ARM shared libraries (libq10dsp.so, libq10video.so)
├── backend/             # Go QNX ARMv7 Messenger/E2EE daemon + HTTP/event API
├── third_party/         # Patched mautrix-meta dependency
├── scripts/             # Backend & Opus cross-build scripts
├── bar-descriptor.xml   # BB10 package descriptor
├── messenger10.pro      # QMake project file
├── build.sh             # Full BB10 build & BAR packager
└── deploy.sh            # Deploy BAR to a BB10 device
```

## Build & Deploy
```bash
# Build Go QNX ARM daemon + package build/messenger10.bar
./build.sh --backend

# Package UI-only changes
./build.sh

# Deploy to BB10 device (prompts for device password or uses BB10_PASSWORD)
./deploy.sh 192.168.0.100
```

## Credits & References
- [mautrix-meta](https://github.com/mautrix/meta) (**AGPL-3.0-or-later**) — Meta Lightspeed/MQTT (`messagix`) protocol and Labyrinth/Vesta encrypted backup recovery.
- [whatsmeow](https://github.com/tulir/whatsmeow) (**MPL-2.0**) — E2EE Armadillo / WhatsApp transport and Signal session store.
- [XIAZY/go-qnx](https://github.com/XIAZY/go-qnx) (**BSD-3-Clause**) — Go compiler and runtime port for QNX 6.6 / BlackBerry 10 ARMv7.
- [Pion WebRTC](https://github.com/pion/webrtc) (**MIT**) — Pure-Go WebRTC ICE/DTLS/SRTP media transport.
- [Opus](https://github.com/xiph/opus) & [SpeexDSP](https://github.com/xiph/speexdsp) (**BSD-3-Clause**) — VoIP audio codec, acoustic echo cancellation, and noise suppression.
- [FFmpeg](https://ffmpeg.org) (`libq10video.so`, **LGPL-2.1-or-later**) — H.264 software video decoding.
- [BBerryLife/zalo10](https://github.com/BBerryLife/zalo10) (**GPL-3.0**) & BB10 community — BlackBerry 10 Cascades UI, Hub/Headless integration, and Q10 VoIP/H.264 media reference.

## License
**MessengerX** is licensed under the **GNU Affero General Public License v3.0 or later (AGPL-3.0-or-later)** — see [LICENSE](LICENSE) — as required by its direct integration with `mautrix-meta` (`AGPL-3.0-or-later`). Third-party libraries retain their respective licenses listed above.

Independent open-source community project for BlackBerry 10 — not affiliated with Meta Platforms, Inc.
