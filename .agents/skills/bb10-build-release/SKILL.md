---
name: bb10-build-release
description: >-
  Build, test Go QNX ARM daemon and Cascades UI, deploy to BlackBerry 10
  Wi-Fi/USB device, pull sandbox logs, create GitHub Releases, and handle BB10
  OpenSSL 1.0.1i TLS 1.2 & Qt 4.8.6 quirks.
  Use when building Messenger10 BAR packages, deploying/debugging on a BB10
  device, publishing update releases, or troubleshooting HTTPS/TLS on BB10.
---

# Messenger10 BB10 Build, Deploy, Log & Release Runbook

## 1. Static Checks, Go Daemon & ARMv7 Device Build
1. QML pitfall checks for `assets/*.qml` (enforced by `./build.sh`):
   - Reject `readonly property` (unsupported on BB10 Qt 4.8).
   - Reject `Component.onCompleted` / `Component.onDestruction` (use `onCreationCompleted`).
   - Reject duplicate JS `function <name>(...)` declarations within the same `.qml` file.
   - Parse QML with `lupdate assets/*.qml -ts /tmp/qml-check.ts` inside `docker.io/accupara/bbndk:latest`.
   - Always set `loadEffect: ImageViewLoadEffect.None` on `ImageView` and qualify `ListItem.view` with `<delegateRootId>.ListItem.view` inside `ListItemComponent`.
2. Build device binary & `.bar` package via Podman BBNDK (`docker.io/accupara/bbndk:latest`):
   - UI / C++ only (reuses existing `build/messenger-daemon-qnx-arm`): `./build.sh`
   - Go unit tests + QNX ARMv7 Go daemon + UI/C++ + `.bar`: `./build.sh --backend`
3. Confirm `build/messenger10.bar` is produced cleanly with bumped `Package-Version` (`build/app-buildid.txt`) and zero compiler warnings.

## 2. Deploy & Pull Device Sandbox Log (`192.168.0.100` / `169.254.0.1`)
- Deploy over Wi-Fi (`192.168.0.100`) or USB (`169.254.0.1`) without committing or printing the device password:
  `BB10_PASSWORD='<dev_password>' ./deploy.sh 192.168.0.100`
- Pull runtime daemon/state files from the app sandbox (in QNX, app `HOME` maps to `data/` inside the sandbox, and Go daemon writes under `./data/`):
  ```bash
  podman run --rm --net=host --userns=keep-id -e BB10_PASSWORD='<dev_password>' -v "$PWD":/work:ro -w /work \
    docker.io/accupara/bbndk:latest bash -c '
      blackberry-deploy -getFile data/messenger-daemon.log /tmp/messenger-daemon.log \
        -device 192.168.0.100 -password "$BB10_PASSWORD" -package build/messenger10.bar
      tail -n 100 /tmp/messenger-daemon.log
    '
  ```
- In-app daemon ring-buffer logs are also accessible anytime via Swipe-down Menu -> **Logs** (`GET /logs`).

## 3. Creating a GitHub Release (`MN1356/Messenger10`)
1. Run `./build.sh --backend` so `build/messenger10.bar` includes the latest Go tests and QNX ARMv7 binary.
2. Create an annotated tag and publish via `gh release create`:
   ```bash
   git tag -a vX.Y.Z -m "Messenger10 vX.Y.Z"
   git push origin main --tags
   gh release create vX.Y.Z build/messenger10.bar --title "Messenger10 vX.Y.Z" --notes "..."
   ```

## 4. BB10 HTTPS / TLS 1.2 & Qt 4.8.6 Caveats
- **Qt 4.8.6 cipher filtering:** `QSslSocketPrivate::resetDefaultCiphers()` only recognizes `"SSLv3"`, `"SSLv2"`, and `"TLSv1"` in OpenSSL `SSL_CIPHER_description()`, stripping all `"TLSv1.2"` AES-GCM/SHA256 ciphers (`49` legacy ciphers left) and causing TLS Alert 40 (`handshake_failure`) on modern hosts.
- **BB10 `libssl.so` (`OpenSSL 1.0.1i`) `SSLv23_client_method()` quirk:** Advertises TLS 1.0 (`error:1407742E` / `SSL_AD_PROTOCOL_VERSION`) on hosts requiring TLS 1.2+.
- **Solution:** Offload external HTTPS/WebSocket connections to the bundled Go daemon (`SSL_CERT_FILE=app/native/assets/cacert.pem`), or if native C++/OpenSSL HTTPS is ever added, use `TLSv1_2_client_method()`, `SSL_OP_NO_COMPRESSION`, SNI, `SSL_CTX_load_verify_locations` (`app/native/assets/cacert.pem`), `SSL_VERIFY_PEER`, and RFC 6125 SAN/CN hostname verification.
- **Qt 4 slot caveat:** Do not connect a timeout `QTimer` directly to `QNetworkReplyImpl` `SLOT(abort())` (triggers `No such slot` warning at runtime).
