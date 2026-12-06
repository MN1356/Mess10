# Messenger10

Native BlackBerry 10 (Cascades / Qt 4.8) client for Facebook Messenger, powered by an embedded Go (`messagix` + `whatsmeow`) daemon running natively on QNX ARMv7.

## Features
- **Native Cascades UI** tuned for 1:1 (Q10 / Classic / Passport) and 16:9 BB10 screens, with Dark OLED, Light Mode, and Compact Mode.
- **Standard & E2EE chats**: text, replies, reactions (floating quick-react bar + 24-emote menu), unsend, typing indicators, online/last-active presence, and 6-digit PIN E2EE history restore.
- **Rich media**: photos, videos, audio, documents & ZIP archives (up to 25 MB), native Camera capture (`sys.camera.card`), Ogg/Opus voice notes, and GPS location sharing.
- **Voice calls**: E2EE WebRTC/SFrame audio calls via QNX ALSA + bundled Opus.
- **BlackBerry 10 integration**: native BlackBerry Hub UDS account, Active Frame (`SceneCover`), and `bb.action.SHARE` invoke target.

## Project Structure
```text
Messenger10/
├── assets/              # Cascades QML screens and native BB10 icon pack
├── src/                 # C++ Cascades UI, Hub UDS, voice recorder, and audio bridge
├── res_hub/             # Public 81x81 BlackBerry Hub icons
├── lib/                 # Bundled QNX ARM shared libraries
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
