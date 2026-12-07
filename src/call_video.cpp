#include "call_video.h"

#include <QDebug>

#include <arpa/inet.h>
#include <dlfcn.h>
#include <errno.h>
#include <netinet/in.h>
#include <netinet/tcp.h>
#include <signal.h>
#include <stdint.h>
#include <sys/socket.h>
#include <time.h>
#include <unistd.h>

#include <cstring>

namespace {

typedef void *(*FnDecOpen)();
typedef void (*FnDecClose)(void *ctx);
typedef int (*FnDecFrame)(void *ctx, const char *h264, int len,
                          char *rgbxOut, int maxOut, int *outW, int *outH);

const int kMaxVideoFrameBytes = 1024 * 1024;
const int kMaxRgbxBytes = 1280 * 720 * 4;

qint64 videoMonotonicMs()
{
    struct timespec ts;
    clock_gettime(CLOCK_MONOTONIC, &ts);
    return static_cast<qint64>(ts.tv_sec) * 1000LL + static_cast<qint64>(ts.tv_nsec / 1000000LL);
}

bool readExact(int fd, char *dst, size_t n, volatile bool *stopFlag)
{
    size_t got = 0;
    while (got < n) {
        if (*stopFlag) {
            return false;
        }
        ssize_t r = ::recv(fd, dst + got, n - got, 0);
        if (r > 0) {
            got += static_cast<size_t>(r);
            continue;
        }
        if (r < 0 && errno == EINTR) {
            continue;
        }
        return false;
    }
    return true;
}

bool sendExact(int fd, const char *src, size_t n, volatile bool *stopFlag)
{
    size_t sent = 0;
    while (sent < n) {
        if (stopFlag && *stopFlag) {
            return false;
        }
        ssize_t w = ::send(fd, src + sent, n - sent, 0);
        if (w > 0) {
            sent += static_cast<size_t>(w);
            continue;
        }
        if (w < 0 && errno == EINTR) {
            continue;
        }
        return false;
    }
    return true;
}

bool readHttpHeader(int fd, QByteArray *hdrOut, volatile bool *stopFlag)
{
    hdrOut->clear();
    char ch = 0;
    while (hdrOut->size() < 4096) {
        if (*stopFlag) {
            return false;
        }
        ssize_t r = ::recv(fd, &ch, 1, 0);
        if (r == 1) {
            hdrOut->append(ch);
            if (hdrOut->endsWith("\r\n\r\n")) {
                return true;
            }
            continue;
        }
        if (r < 0 && errno == EINTR) {
            continue;
        }
        return false;
    }
    return false;
}

int connectLoopback(const QString &host, int port)
{
    int fd = ::socket(AF_INET, SOCK_STREAM, 0);
    if (fd < 0) {
        return -1;
    }
    struct sockaddr_in addr;
    std::memset(&addr, 0, sizeof(addr));
    addr.sin_family = AF_INET;
    addr.sin_port = htons(static_cast<uint16_t>(port));
    addr.sin_addr.s_addr = ::inet_addr(host.toAscii().constData());
    if (::connect(fd, reinterpret_cast<struct sockaddr *>(&addr), sizeof(addr)) != 0) {
        ::close(fd);
        return -1;
    }
    int one = 1;
    ::setsockopt(fd, IPPROTO_TCP, TCP_NODELAY, &one, sizeof(one));
    return fd;
}

} // namespace

CallVideoPlayer::CallVideoPlayer(QObject *parent)
    : QThread(parent)
    , m_host("127.0.0.1")
    , m_port(18080)
    , m_sockFd(-1)
    , m_stop(false)
    , m_latestW(0)
    , m_latestH(0)
    , m_framePending(false)
{
}

CallVideoPlayer::~CallVideoPlayer()
{
    stopVideo();
}

void CallVideoPlayer::startVideo(const QString &host, int port)
{
    stopVideo();
    ::signal(SIGPIPE, SIG_IGN);
    {
        QMutexLocker lock(&m_mu);
        m_host = host;
        m_port = port;
        m_stop = false;
    }
    {
        QMutexLocker fLock(&m_frameMu);
        m_latestRgbx.clear();
        m_latestW = 0;
        m_latestH = 0;
        m_framePending = false;
    }
    start(QThread::LowPriority);
}

void CallVideoPlayer::stopVideo()
{
    {
        QMutexLocker lock(&m_mu);
        m_stop = true;
        if (m_sockFd >= 0) {
            ::shutdown(m_sockFd, SHUT_RDWR);
        }
    }
    if (isRunning()) {
        wait();
    }
    {
        QMutexLocker fLock(&m_frameMu);
        m_latestRgbx.clear();
        m_latestW = 0;
        m_latestH = 0;
        m_framePending = false;
    }
}

bool CallVideoPlayer::takeLatestFrame(QByteArray &outRgbx, int &outW, int &outH)
{
    QMutexLocker fLock(&m_frameMu);
    if (!m_framePending || m_latestRgbx.isEmpty() || m_latestW <= 0 || m_latestH <= 0) {
        return false;
    }
    outRgbx = m_latestRgbx;
    outW = m_latestW;
    outH = m_latestH;
    m_framePending = false;
    return true;
}

void CallVideoPlayer::run()
{
    void *videoLib = dlopen("app/native/lib/libq10video.so", RTLD_NOW);
    if (!videoLib) {
        videoLib = dlopen("libq10video.so", RTLD_NOW);
    }
    if (!videoLib) {
        qWarning() << "[CallVideo] Failed to load libq10video.so:" << dlerror();
        return;
    }
    FnDecOpen fnOpen = reinterpret_cast<FnDecOpen>(dlsym(videoLib, "q10_decoder_open"));
    FnDecClose fnClose = reinterpret_cast<FnDecClose>(dlsym(videoLib, "q10_decoder_close"));
    FnDecFrame fnFrame = reinterpret_cast<FnDecFrame>(dlsym(videoLib, "q10_decoder_frame"));
    if (!fnOpen || !fnClose || !fnFrame) {
        qWarning() << "[CallVideo] Missing q10_decoder symbols";
        dlclose(videoLib);
        return;
    }

    void *dec = fnOpen();
    if (!dec) {
        qWarning() << "[CallVideo] q10_decoder_open failed";
        dlclose(videoLib);
        return;
    }

    QString host;
    int port = 0;
    {
        QMutexLocker lock(&m_mu);
        host = m_host;
        port = m_port;
    }

    int fd = connectLoopback(host, port);
    if (fd < 0) {
        qWarning() << "[CallVideo] connect() failed:" << errno;
        fnClose(dec);
        dlclose(videoLib);
        return;
    }
    {
        QMutexLocker lock(&m_mu);
        if (m_stop) {
            ::close(fd);
            fnClose(dec);
            dlclose(videoLib);
            return;
        }
        m_sockFd = fd;
    }

    QByteArray req = QString("GET /call/video/rx HTTP/1.0\r\nHost: %1:%2\r\n\r\n")
                         .arg(host).arg(port).toAscii();
    if (!sendExact(fd, req.constData(), static_cast<size_t>(req.size()), &m_stop)) {
        qWarning() << "[CallVideo] send() failed:" << errno;
        goto cleanup;
    }
    {
        QByteArray hdr;
        if (!readHttpHeader(fd, &hdr, &m_stop)) {
            qWarning() << "[CallVideo] failed reading HTTP response header";
            goto cleanup;
        }
        int lineEnd = hdr.indexOf("\r\n");
        QByteArray statusLine = lineEnd > 0 ? hdr.left(lineEnd) : hdr;
        if (!statusLine.contains(" 200 ")) {
            qWarning() << "[CallVideo] HTTP error:" << statusLine;
            goto cleanup;
        }
    }

    {
        QByteArray rgbxBuf(kMaxRgbxBytes, 0);
        qint64 lastUiMs = 0;
        unsigned int decCount = 0;
        unsigned char lenBuf[4];

        while (!m_stop) {
            if (!readExact(fd, reinterpret_cast<char *>(lenBuf), 4, &m_stop)) {
                break;
            }
            uint32_t frameLen = (static_cast<uint32_t>(lenBuf[0]) << 24) |
                                (static_cast<uint32_t>(lenBuf[1]) << 16) |
                                (static_cast<uint32_t>(lenBuf[2]) << 8) |
                                static_cast<uint32_t>(lenBuf[3]);
            if (frameLen == 0 || frameLen > static_cast<uint32_t>(kMaxVideoFrameBytes)) {
                qWarning() << "[CallVideo] invalid frame length:" << frameLen;
                break;
            }
            QByteArray h264(static_cast<int>(frameLen), 0);
            if (!readExact(fd, h264.data(), static_cast<size_t>(frameLen), &m_stop)) {
                break;
            }

            int w = 0;
            int h = 0;
            int nbytes = fnFrame(dec, h264.constData(), h264.size(),
                                 rgbxBuf.data(), kMaxRgbxBytes, &w, &h);
            if (nbytes > 0 && w > 0 && h > 0 && nbytes == w * h * 4) {
                decCount++;
                if (decCount == 1 || (decCount % 100) == 0) {
                    qDebug() << "[CallVideo] decoded frame=" << decCount << "size=" << w << "x" << h;
                }
                qint64 nowMs = videoMonotonicMs();
                if ((nowMs - lastUiMs) >= 40 || decCount == 1) {
                    lastUiMs = nowMs;
                    bool shouldEmit = false;
                    {
                        QMutexLocker fLock(&m_frameMu);
                        m_latestRgbx = QByteArray(rgbxBuf.constData(), nbytes);
                        m_latestW = w;
                        m_latestH = h;
                        if (!m_framePending) {
                            m_framePending = true;
                            shouldEmit = true;
                        }
                    }
                    if (shouldEmit) {
                        emit frameReady();
                    }
                }
            }
        }
    }

cleanup:
    {
        QMutexLocker lock(&m_mu);
        if (m_sockFd >= 0) {
            ::close(m_sockFd);
            m_sockFd = -1;
        }
    }
    fnClose(dec);
    dlclose(videoLib);
}
