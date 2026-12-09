#include "backend.h"
#include "i18n.h"

#include <bb/AbstractBpsEventHandler>
#include <bb/ApplicationInfo>
#include <bb/cascades/Application>
#include <bb/cascades/Color>
#include <bb/cascades/ThemeSupport>
#include <bb/cascades/VisualStyle>
#include <bb/ImageData>
#include <bb/PixelFormat>
#include <bb/data/JsonDataAccess>
#include <bb/device/DisplayInfo>
#include <bb/device/DisplayTechnology>
#include <bb/device/HardwareInfo>
#include <bb/platform/Notification>
#include <bb/platform/NotificationDialog>
#include <bb/system/CardDoneMessage>
#include <bb/system/Clipboard>
#include <bb/system/InvokeManager>
#include <bb/system/InvokeRequest>
#include <bb/system/InvokeTargetReply>
#include <bb/system/SystemUiButton>
#include <bps/geolocation.h>
#include <QCoreApplication>
#include <QDate>
#include <QDateTime>
#include <QDebug>
#include <QDir>
#include <QFile>
#include <QFileInfo>
#include <QLocale>
#include <QMap>
#include <QNetworkRequest>
#include <QProcessEnvironment>
#include <QSettings>
#include <QStringList>
#include <QUrl>

#include <arpa/inet.h>
#include <cstring>
#include <fcntl.h>
#include <netinet/in.h>
#include <sys/socket.h>
#include <sys/stat.h>
#include <sys/time.h>
#include <unistd.h>

static QByteArray readDaemonAuthToken()
{
    QFile f(QDir::homePath() + "/messenger-data/api.token");
    if (!f.open(QIODevice::ReadOnly)) {
        return QByteArray();
    }
    return f.readAll().trimmed();
}

static void sendSyncLoopbackHangup()
{
    int fd = ::socket(AF_INET, SOCK_STREAM, 0);
    if (fd < 0) {
        return;
    }
    struct timeval tv;
    tv.tv_sec = 0;
    tv.tv_usec = 800000;
    ::setsockopt(fd, SOL_SOCKET, SO_SNDTIMEO, &tv, sizeof(tv));
    ::setsockopt(fd, SOL_SOCKET, SO_RCVTIMEO, &tv, sizeof(tv));
    struct sockaddr_in addr;
    std::memset(&addr, 0, sizeof(addr));
    addr.sin_family = AF_INET;
    addr.sin_port = htons(18080);
    addr.sin_addr.s_addr = ::inet_addr("127.0.0.1");
    if (::connect(fd, reinterpret_cast<struct sockaddr *>(&addr), sizeof(addr)) == 0) {
        QByteArray req = "POST /call/hangup HTTP/1.0\r\n"
                         "Host: 127.0.0.1:18080\r\n";
        const QByteArray tok = readDaemonAuthToken();
        if (!tok.isEmpty()) {
            req += "X-MessengerX-Token: " + tok + "\r\n";
        }
        req += "Content-Type: application/json\r\n"
               "Content-Length: 2\r\n\r\n{}";
        ::send(fd, req.constData(), static_cast<size_t>(req.size()), 0);
        char buf[256];
        ::recv(fd, buf, sizeof(buf), 0);
    }
    ::close(fd);
}

static QString toFileUri(const QString &path);

using namespace bb::cascades;
using namespace bb::data;

Backend::Backend(QObject *parent)
    : QObject(parent)
    , m_daemon(new QProcess(this))
    , m_nam(new QNetworkAccessManager(this))
    , m_healthTimer(new QTimer(this))
    , m_eventsReply(0)
    , m_nativeReply(0)
    , m_callAudio(new CallAudioPlayer(this))
    , m_callVideo(new CallVideoPlayer(this))
    , m_hub(new HubIntegration(this))
    , m_invoke(new bb::system::InvokeManager(this))
    , m_callNotifDialog(0)
    , m_callNotifAcceptBtn(0)
    , m_callNotifDeclineBtn(0)
    , m_hasRemoteVideo(false)
    , m_hasLocalVideo(false)
    , m_callMuted(false)
    , m_callCameraEnabled(true)
    , m_callSpeaker(false)
    , m_callMinimized(false)
    , m_callSeconds(0)
    , m_callDurationTimer(new QTimer(this))
    , m_typingTimer(new QTimer(this))
    , m_peerTypingTimer(new QTimer(this))
    , m_typingActive(false)
    , m_lightMode(false)
    , m_compactMode(false)
    , m_fontSizeLevel(1)
    , m_showArchived(false)
    , m_unreadTotal(0)
    , m_shuttingDown(false)
    , m_daemonReady(false)
    , m_loggedIn(false)
    , m_connected(false)
    , m_e2eeConnected(false)
    , m_historyEnrolled(false)
    , m_busy(false)
    , m_polling(false)
    , m_sinceSeq(0)
    , m_baseUrl("http://127.0.0.1:18080")
    , m_statusText("Starting local Messenger engine...")
    , m_activeThreadOnline(false)
    , m_activeThreadLastActiveMs(0)
    , m_activeThreadEncrypted(false)
    , m_activeThreadCanCall(false)
    , m_hasMoreHistory(false)
    , m_autoLoginTried(false)
    , m_appFullscreen(true)
    , m_uiFgLockFd(-1)
    , m_healthMissCount(0)
    , m_pendingCallAccept(false)
    , m_eventsPrimed(false)
    , m_voiceRecorder(new VoiceRecorder(this))
    , m_voiceTimer(new QTimer(this))
    , m_voiceRecording(false)
    , m_voiceSeconds(0)
    , m_waitingCameraPhoto(false)
    , m_geoLocator(0)
    , m_geoTimeout(0)
    , m_nativeCanCancel(false)
    , m_threadsModel(new ArrayDataModel(this))
    , m_messagesModel(new ArrayDataModel(this))
    , m_contactsModel(new ArrayDataModel(this))
{
    QSettings settings("Nhatu3rn", "Messenger10");
    m_savedXs = settings.value("cookies/xs").toString();
    m_savedCUser = settings.value("cookies/c_user").toString();
    m_savedDatr = settings.value("cookies/datr").toString();
    m_savedRaw = settings.value("cookies/raw").toString();

    connect(m_daemon, SIGNAL(readyReadStandardOutput()), this, SLOT(onDaemonOutput()));
    connect(m_daemon, SIGNAL(readyReadStandardError()), this, SLOT(onDaemonOutput()));
    connect(m_daemon, SIGNAL(error(QProcess::ProcessError)), this, SLOT(onDaemonError(QProcess::ProcessError)));
    connect(m_daemon, SIGNAL(finished(int, QProcess::ExitStatus)), this, SLOT(onDaemonFinished(int, QProcess::ExitStatus)));

    m_healthTimer->setInterval(120);
    connect(m_healthTimer, SIGNAL(timeout()), this, SLOT(probeHealth()));

    m_callDurationTimer->setInterval(1000);
    connect(m_callDurationTimer, SIGNAL(timeout()), this, SLOT(onCallTick()));

    m_typingTimer->setSingleShot(true);
    m_typingTimer->setInterval(3000);
    connect(m_typingTimer, SIGNAL(timeout()), this, SLOT(onTypingTimeout()));

    m_peerTypingTimer->setSingleShot(true);
    m_peerTypingTimer->setInterval(6000);
    connect(m_peerTypingTimer, SIGNAL(timeout()), this, SLOT(onPeerTypingTimeout()));

    m_voiceTimer->setInterval(1000);
    connect(m_voiceTimer, SIGNAL(timeout()), this, SLOT(onVoiceTick()));

    m_darkPageBg = "#000000";

    {
        bb::ApplicationInfo appInfo;
        m_appVersion = appInfo.version().trimmed();
        if (m_appVersion.isEmpty()) {
            m_appVersion = "0.1.1";
        }
        bb::device::HardwareInfo hwInfo;
        m_deviceModel = hwInfo.modelName().trimmed();
        if (m_deviceModel.isEmpty()) {
            m_deviceModel = "BlackBerry 10";
        }
    }

    m_lightMode = settings.value("ui/lightMode", false).toBool();
    m_compactMode = settings.value("ui/compactMode", false).toBool();
    m_fontSizeLevel = qBound(0, settings.value("ui/fontSizeLevel", 1).toInt(), 4);
    const QString savedLang = settings.value("ui/language").toString();
    m_language = normalizeLanguageCode(savedLang.isEmpty() ? QLocale::system().name() : savedLang);
    m_i18n = buildI18nMap(m_language);
    m_mutedThreads = QSet<QString>::fromList(settings.value("ui/mutedThreads").toStringList());
    m_archivedThreads = QSet<QString>::fromList(settings.value("ui/archivedThreads").toStringList());
    if (m_lightMode) {
        applyTheme();
    }

    if (Application::instance()) {
        connect(Application::instance(), SIGNAL(fullscreen()), this, SLOT(onAppFullscreen()));
        connect(Application::instance(), SIGNAL(thumbnail()), this, SLOT(onAppBackgrounded()));
        connect(Application::instance(), SIGNAL(invisible()), this, SLOT(onAppBackgrounded()));
    }
    connect(m_invoke, SIGNAL(invoked(const bb::system::InvokeRequest &)), this, SLOT(onInvoked(const bb::system::InvokeRequest &)));
    connect(m_invoke, SIGNAL(childCardDone(const bb::system::CardDoneMessage &)), this, SLOT(onChildCardDone(const bb::system::CardDoneMessage &)));
    m_hub->init();
    connect(m_callVideo, SIGNAL(frameReady()), this, SLOT(onRemoteVideoFrameReady()));
    connect(m_callVideo, SIGNAL(localFrameReady()), this, SLOT(onLocalVideoFrameReady()));

    acquireUiForegroundLock();
    invokeHeadlessStart();
    probeHealth();
    m_healthTimer->start();
}

Backend::~Backend()
{
    shutdown();
}

void Backend::shutdown()
{
    if (m_shuttingDown) {
        return;
    }
    m_shuttingDown = true;
    m_healthTimer->stop();
    releaseUiForegroundLock();
    dismissIncomingCallDialog();
    cancelVoiceRecord();
    stopCallMedia();
    if (!m_callState.isEmpty()) {
        sendSyncLoopbackHangup();
        m_callState.clear();
    }
    if (m_eventsReply) {
        m_eventsReply->abort();
        m_eventsReply = 0;
    }
    bool stoppedLocalDaemon = false;
    if (m_daemon && m_daemon->state() != QProcess::NotRunning) {
        stoppedLocalDaemon = true;
        m_daemon->terminate();
        if (!m_daemon->waitForFinished(1500)) {
            m_daemon->kill();
            m_daemon->waitForFinished(500);
        }
    }
    if (stoppedLocalDaemon && !isHeadlessRunning()) {
        invokeHeadlessStart();
    }
}

static QString firstExistingPath(const QStringList &candidates)
{
    foreach (const QString &candidate, candidates) {
        if (QFileInfo(candidate).exists()) {
            return candidate;
        }
    }
    return candidates.isEmpty() ? QString() : candidates.first();
}

void Backend::startDaemon()
{
    const QString appDir = QCoreApplication::applicationDirPath();
    const QString curDir = QDir::currentPath();

    m_daemonExePath = firstExistingPath(QStringList()
        << (appDir + "/messenger-daemon")
        << (curDir + "/app/native/messenger-daemon")
        << QString("app/native/messenger-daemon"));

    const QString certPath = firstExistingPath(QStringList()
        << (appDir + "/assets/cacert.pem")
        << (curDir + "/app/native/assets/cacert.pem")
        << QString("app/native/assets/cacert.pem"));

    const QFileInfo exeInfo(m_daemonExePath);
    qDebug() << "Starting daemon:" << m_daemonExePath
             << "exists=" << exeInfo.exists()
             << "exec=" << exeInfo.isExecutable();

    QProcessEnvironment env = QProcessEnvironment::systemEnvironment();
    env.insert("SSL_CERT_FILE", certPath);
    m_daemon->setProcessEnvironment(env);

    QStringList args;
    args << "-addr" << "127.0.0.1:18080" << "-data" << (QDir::homePath() + "/messenger-data");
    m_daemon->setProcessChannelMode(QProcess::MergedChannels);
    m_daemon->start(m_daemonExePath, args);
}

void Backend::onDaemonOutput()
{
    if (!m_daemon) {
        return;
    }
    QByteArray out = m_daemon->readAllStandardOutput();
    if (!out.isEmpty()) {
        qDebug() << "[daemon]" << QString::fromUtf8(out).trimmed();
    }
}

void Backend::onDaemonError(QProcess::ProcessError err)
{
    const QFileInfo fi(m_daemonExePath);
    const QStringList entries = QDir(QCoreApplication::applicationDirPath())
        .entryList(QDir::NoDotAndDotDot | QDir::AllEntries);
    qWarning() << "Daemon process error:" << err << m_daemon->errorString()
               << m_daemonExePath << "exists=" << fi.exists()
               << "exec=" << fi.isExecutable() << "size=" << fi.size()
               << "dir=" << entries;
    m_statusText = QString("Daemon failed to start (%1)").arg(m_daemon->errorString());
    emit stateChanged();
}

void Backend::onDaemonFinished(int exitCode, QProcess::ExitStatus exitStatus)
{
    if (m_shuttingDown) {
        return;
    }
    qWarning() << "Daemon exited unexpectedly:" << exitCode << exitStatus;
    m_daemonReady = false;
    m_connected = false;
    m_statusText = QString("Daemon stopped (code %1)").arg(exitCode);
    emit stateChanged();
}

bool Backend::daemonReady() const { return m_daemonReady; }
bool Backend::loggedIn() const { return m_loggedIn; }
bool Backend::connected() const { return m_connected; }
bool Backend::e2eeConnected() const { return m_e2eeConnected; }
QString Backend::e2eeStatus() const { return m_e2eeStatus; }
bool Backend::historyEnrolled() const { return m_historyEnrolled; }
QString Backend::historyStatus() const { return m_historyStatus; }
QString Backend::pinError() const { return m_pinError; }
bool Backend::busy() const { return m_busy; }
QString Backend::userName() const { return m_userName; }
QString Backend::userId() const { return m_userId; }
QString Backend::userEmail() const { return m_userEmail; }
QString Backend::userAvatarUrl() const { return m_userAvatarUrl; }
QString Backend::userInitials() const { return m_userInitials; }
QString Backend::appVersion() const { return m_appVersion; }
QString Backend::deviceModel() const { return m_deviceModel; }
QString Backend::statusText() const { return m_statusText; }
QString Backend::lastError() const { return m_lastError; }
QString Backend::activeThreadId() const { return m_activeThreadId; }
QString Backend::activeThreadName() const { return m_activeThreadName; }
QString Backend::activeThreadAvatarUrl() const { return m_activeThreadAvatarUrl; }
QString Backend::activeThreadInitials() const { return m_activeThreadInitials; }
QString Backend::activeThreadAvatarBg() const { return m_activeThreadAvatarBg; }
bool Backend::activeThreadOnline() const { return m_activeThreadOnline; }
QString Backend::activeThreadTypingText() const { return m_activeThreadTypingText; }

QString Backend::activeThreadStatusText() const
{
    if (!m_activeThreadTypingText.isEmpty()) {
        return m_activeThreadTypingText;
    }
    if (!m_activeThreadCanCall) {
        return "Group chat";
    }
    if (m_activeThreadOnline) {
        return "Active now";
    }
    if (m_activeThreadLastActiveMs > 0) {
        qint64 diffSec = (QDateTime::currentMSecsSinceEpoch() - m_activeThreadLastActiveMs) / 1000;
        if (diffSec < 60) {
            return "Active just now";
        }
        if (diffSec < 3600) {
            return QString("Active %1m ago").arg(diffSec / 60);
        }
        if (diffSec < 86400) {
            return QString("Active %1h ago").arg(diffSec / 3600);
        }
        if (diffSec < 7 * 86400) {
            return QString("Active %1d ago").arg(diffSec / 86400);
        }
        return QString("Last seen %1").arg(QDateTime::fromMSecsSinceEpoch(m_activeThreadLastActiveMs).toString("dd/MM"));
    }
    return "Messenger";
}
bool Backend::activeThreadEncrypted() const { return m_activeThreadEncrypted; }
bool Backend::activeThreadCanCall() const { return m_activeThreadCanCall; }
bool Backend::activeThreadMuted() const
{
    return !m_activeThreadId.isEmpty() && m_mutedThreads.contains(m_activeThreadId);
}

QString Backend::activeThreadMediaSummary() const
{
    int photos = 0;
    int files = 0;
    int links = 0;
    for (int i = 0; i < m_rawMessages.size(); ++i) {
        const QVariantMap &msg = m_rawMessages.at(i);
        if (!msg.value("image_url").toString().isEmpty()) {
            ++photos;
        }
        const QString kind = msg.value("kind").toString();
        if (!msg.value("file_name").toString().isEmpty()
            || !msg.value("file_path").toString().isEmpty()
            || kind == "file") {
            ++files;
        }
        if (!msg.value("link_url").toString().isEmpty()) {
            ++links;
        }
    }
    QStringList parts;
    if (photos > 0) {
        parts << QString("%1 photo%2").arg(photos).arg(photos == 1 ? "" : "s");
    }
    if (files > 0) {
        parts << QString("%1 file%2").arg(files).arg(files == 1 ? "" : "s");
    }
    if (links > 0) {
        parts << QString("%1 link%2").arg(links).arg(links == 1 ? "" : "s");
    }
    return parts.isEmpty() ? QString("No shared media yet") : parts.join(" · ");
}

void Backend::toggleActiveThreadMuted()
{
    if (m_activeThreadId.isEmpty()) {
        return;
    }
    bool muted = false;
    if (m_mutedThreads.contains(m_activeThreadId)) {
        m_mutedThreads.remove(m_activeThreadId);
        muted = false;
    } else {
        m_mutedThreads.insert(m_activeThreadId);
        muted = true;
    }
    QSettings settings("Nhatu3rn", "Messenger10");
    settings.setValue("ui/mutedThreads", QStringList(m_mutedThreads.toList()));
    settings.sync();
    emit activeThreadChanged();
    emit toast(muted ? trKey("toastMuted") : trKey("toastUnmuted"));
}

void Backend::openActiveThreadProfile()
{
    if (m_activeThreadId.isEmpty() || !m_activeThreadCanCall) {
        return;
    }
    openUrl("https://www.facebook.com/" + m_activeThreadId);
}

QVariantList Backend::activeThreadSharedItems(const QString &category) const
{
    QVariantList out;
    const QString cat = category.trimmed().toLower();
    for (int i = 0; i < m_rawMessages.size() && out.size() < 40; ++i) {
        const QVariantMap &msg = m_rawMessages.at(i);
        bool match = false;
        if (cat == "photos") {
            match = !msg.value("image_url").toString().isEmpty();
        } else if (cat == "files") {
            match = !msg.value("file_name").toString().isEmpty()
                || !msg.value("file_path").toString().isEmpty()
                || msg.value("kind").toString() == "file";
        } else if (cat == "links") {
            match = !msg.value("link_url").toString().isEmpty();
        }
        if (match) {
            QVariantMap item;
            item.insert("image_url", msg.value("image_url"));
            item.insert("file_path", msg.value("file_path"));
            item.insert("file_name", msg.value("file_name"));
            item.insert("file_mime", msg.value("file_mime"));
            item.insert("is_video", msg.value("is_video"));
            item.insert("file_size_label", msg.value("file_size_label"));
            item.insert("link_url", msg.value("link_url"));
            item.insert("link_title", msg.value("link_title"));
            item.insert("sender_name", msg.value("is_self").toBool() ? QString("You") : msg.value("sender_name").toString());
            item.insert("timeLabel", msg.value("timeLabel"));
            out.append(item);
        }
    }
    return out;
}

QVariantList Backend::searchActiveMessages(const QString &query) const
{
    QVariantList out;
    const QString q = query.trimmed();
    if (q.isEmpty()) {
        return out;
    }
    for (int i = 0; i < m_rawMessages.size() && out.size() < 40; ++i) {
        const QVariantMap &msg = m_rawMessages.at(i);
        const QString text = msg.value("text").toString();
        const QString fileName = msg.value("file_name").toString();
        const QString linkTitle = msg.value("link_title").toString();
        const QString linkUrl = msg.value("link_url").toString();
        const QString sender = msg.value("is_self").toBool() ? QString("You") : msg.value("sender_name").toString();
        if (text.contains(q, Qt::CaseInsensitive)
            || fileName.contains(q, Qt::CaseInsensitive)
            || linkTitle.contains(q, Qt::CaseInsensitive)
            || linkUrl.contains(q, Qt::CaseInsensitive)
            || sender.contains(q, Qt::CaseInsensitive)) {
            QString snippet = text.trimmed();
            if (snippet.isEmpty()) {
                if (!fileName.isEmpty()) {
                    snippet = "[File] " + fileName;
                } else if (!linkUrl.isEmpty()) {
                    snippet = linkUrl;
                } else if (!msg.value("image_url").toString().isEmpty()) {
                    snippet = "[Photo]";
                }
            }
            QVariantMap item;
            item.insert("text", snippet);
            item.insert("sender_name", sender);
            item.insert("timeLabel", msg.value("timeLabel"));
            item.insert("kind", msg.value("kind"));
            item.insert("image_url", msg.value("image_url"));
            item.insert("file_path", msg.value("file_path"));
            item.insert("file_name", fileName);
            item.insert("file_mime", msg.value("file_mime"));
            item.insert("is_video", msg.value("is_video"));
            item.insert("link_url", linkUrl);
            out.append(item);
        }
    }
    return out;
}

bool Backend::hasMoreHistory() const { return m_hasMoreHistory; }
QString Backend::chatError() const { return m_chatError; }
QString Backend::debugLogs() const { return m_debugLogs; }
bool Backend::callActive() const { return !m_callState.isEmpty(); }
QString Backend::callState() const { return m_callState; }
QString Backend::callCallerName() const { return m_callCallerName; }
QString Backend::callCallerAvatarUrl() const { return m_callCallerAvatarUrl; }
QString Backend::callType() const { return m_callType; }
bool Backend::callMuted() const { return m_callMuted; }
bool Backend::callCameraEnabled() const { return m_callCameraEnabled; }
bool Backend::callSpeaker() const { return m_callSpeaker; }
bool Backend::callMinimized() const { return m_callMinimized; }
bb::cascades::Image Backend::remoteVideoImage() const { return m_remoteVideoImage; }
bool Backend::hasRemoteVideo() const { return m_hasRemoteVideo; }
bb::cascades::Image Backend::localVideoImage() const { return m_localVideoImage; }
bool Backend::hasLocalVideo() const { return m_hasLocalVideo; }
bool Backend::lightMode() const { return m_lightMode; }
QString Backend::pageBg() const { return m_lightMode ? QString("#FFFFFF") : m_darkPageBg; }
QString Backend::surfaceBg() const { return m_lightMode ? QString("#F0F2F5") : QString("#111216"); }
QString Backend::dividerColor() const { return m_lightMode ? QString("#D1D5DB") : QString("#1F2129"); }
QString Backend::primaryText() const { return m_lightMode ? QString("#050505") : QString("#FFFFFF"); }
QString Backend::secondaryText() const { return m_lightMode ? QString("#65676B") : QString("#8E929E"); }
QString Backend::incomingBubbleBg() const { return m_lightMode ? QString("#F0F2F5") : QString("#1E1F24"); }
QString Backend::incomingText() const { return m_lightMode ? QString("#050505") : QString("#F3F4F6"); }
QString Backend::incomingSubCardBg() const { return m_lightMode ? QString("#E4E6EB") : QString("#141519"); }
QString Backend::incomingLinkColor() const { return m_lightMode ? QString("#0066CC") : QString("#64D2FF"); }
QString Backend::composerBarBg() const { return m_lightMode ? QString("#F7F8FA") : QString("#08090C"); }
QString Backend::composerPillBg() const { return m_lightMode ? QString("#F0F2F5") : QString("#181920"); }
QString Backend::replyToId() const { return m_replyToId; }
QString Backend::replyToSender() const { return m_replyToSender; }
QString Backend::replyToText() const { return m_replyToText; }
QString Backend::pendingShareText() const { return m_pendingShareText; }
QString Backend::pendingSharePath() const { return m_pendingSharePath; }
QString Backend::pendingShareLabel() const { return m_pendingShareLabel; }
bool Backend::voiceRecording() const { return m_voiceRecording; }

QString Backend::voiceDurationText() const
{
    int mins = m_voiceSeconds / 60;
    int secs = m_voiceSeconds % 60;
    return QString("%1:%2").arg(mins).arg(secs, 2, 10, QLatin1Char('0'));
}

void Backend::applyTheme()
{
    Application::instance()->themeSupport()->setVisualStyleAndPrimaryColor(
        m_lightMode ? VisualStyle::Bright : VisualStyle::Dark,
        Color::fromARGB(0xff0084ff),
        Color::fromARGB(0xff0066cc));
}

void Backend::setLightMode(bool on)
{
    if (m_lightMode == on) {
        return;
    }
    m_lightMode = on;
    QSettings settings("Nhatu3rn", "Messenger10");
    settings.setValue("ui/lightMode", m_lightMode);
    settings.sync();
    applyTheme();
    emit themeChanged();
}

void Backend::toggleLightMode()
{
    setLightMode(!m_lightMode);
}

bool Backend::compactMode() const
{
    return m_compactMode;
}

void Backend::setCompactMode(bool on)
{
    if (m_compactMode == on) {
        return;
    }
    m_compactMode = on;
    QSettings settings("Nhatu3rn", "Messenger10");
    settings.setValue("ui/compactMode", m_compactMode);
    settings.sync();
    emit compactModeChanged();
}

void Backend::toggleCompactMode()
{
    setCompactMode(!m_compactMode);
    emit toast(m_compactMode ? trKey("toastCompactMode") : trKey("toastStandardView"));
}

int Backend::fontSizeLevel() const
{
    return m_fontSizeLevel;
}

double Backend::chatFontPt() const
{
    static const double kFontSizes[5] = {6.8, 8.0, 9.2, 10.6, 12.0};
    return kFontSizes[qBound(0, m_fontSizeLevel, 4)];
}

void Backend::setFontSizeLevel(int level)
{
    const int clamped = qBound(0, level, 4);
    if (m_fontSizeLevel == clamped) {
        return;
    }
    m_fontSizeLevel = clamped;
    QSettings settings("Nhatu3rn", "Messenger10");
    settings.setValue("ui/fontSizeLevel", m_fontSizeLevel);
    settings.sync();
    emit fontSizeLevelChanged();
}

bool Backend::showArchived() const
{
    return m_showArchived;
}

int Backend::archivedCount() const
{
    return m_archivedThreads.size();
}

void Backend::setShowArchived(bool on)
{
    if (m_showArchived == on) {
        return;
    }
    m_showArchived = on;
    emit archivedChanged();
    rebuildThreadsModel();
}

void Backend::toggleArchiveThread(const QString &threadId)
{
    const QString tid = threadId.trimmed();
    if (tid.isEmpty()) {
        return;
    }
    const bool archiving = !m_archivedThreads.contains(tid);
    if (archiving) {
        m_archivedThreads.insert(tid);
    } else {
        m_archivedThreads.remove(tid);
    }
    QSettings settings("Nhatu3rn", "Messenger10");
    settings.setValue("ui/archivedThreads", QStringList(m_archivedThreads.toList()));
    settings.sync();
    emit archivedChanged();
    rebuildThreadsModel();
    emit toast(trKey(archiving ? "toastArchived" : "toastUnarchived"));
}

void Backend::bulkArchiveThreads(const QStringList &threadIds, bool archive)
{
    int changed = 0;
    for (int i = 0; i < threadIds.size(); ++i) {
        const QString tid = threadIds.at(i).trimmed();
        if (tid.isEmpty()) {
            continue;
        }
        if (archive && !m_archivedThreads.contains(tid)) {
            m_archivedThreads.insert(tid);
            ++changed;
        } else if (!archive && m_archivedThreads.contains(tid)) {
            m_archivedThreads.remove(tid);
            ++changed;
        }
    }
    if (changed == 0) {
        return;
    }
    QSettings settings("Nhatu3rn", "Messenger10");
    settings.setValue("ui/archivedThreads", QStringList(m_archivedThreads.toList()));
    settings.sync();
    emit archivedChanged();
    rebuildThreadsModel();
    emit toast(trKey(archive ? "toastArchived" : "toastUnarchived"));
}

void Backend::bulkMarkReadThreads(const QStringList &threadIds)
{
    QSet<QString> ids;
    for (int i = 0; i < threadIds.size(); ++i) {
        const QString tid = threadIds.at(i).trimmed();
        if (!tid.isEmpty()) {
            ids.insert(tid);
        }
    }
    if (ids.isEmpty()) {
        return;
    }
    for (QSet<QString>::const_iterator it = ids.begin(); it != ids.end(); ++it) {
        QNetworkReply *reply = postJson("/threads/" + *it + "/read", QVariantMap());
        connect(reply, SIGNAL(finished()), reply, SLOT(deleteLater()));
    }
    for (int i = 0; i < m_allThreads.size(); ++i) {
        QVariantMap item = m_allThreads.at(i).toMap();
        if (ids.contains(item.value("id").toString())) {
            item.insert("unread_count", 0);
            item.insert("unread_label", QString());
            m_allThreads.replace(i, item);
        }
    }
    rebuildThreadsModel();
    emit toast(trKey("toastMarkedRead"));
}

bb::cascades::DataModel *Backend::contactsModel() const
{
    return m_contactsModel;
}

QVariantList Backend::allThreadsList() const
{
    return m_allThreads;
}

void Backend::openMetaAI()
{
    if (!m_loggedIn) {
        return;
    }
    emit openThreadRequested(QString("156025504001094"), trKey("metaAI"), false);
}

QString Backend::trKey(const char *key) const
{
    return m_i18n.value(QLatin1String(key)).toString();
}

QString Backend::language() const
{
    return m_language;
}

QVariantMap Backend::i18n() const
{
    return m_i18n;
}

void Backend::setLanguage(const QString &lang)
{
    const QString norm = normalizeLanguageCode(lang);
    if (m_language == norm) {
        return;
    }
    m_language = norm;
    m_i18n = buildI18nMap(m_language);
    QSettings settings("Nhatu3rn", "Messenger10");
    settings.setValue("ui/language", m_language);
    settings.sync();
    emit languageChanged();
}
int Backend::unreadTotal() const { return m_unreadTotal; }
QString Backend::latestThreadName() const { return m_latestThreadName; }
QString Backend::latestThreadSnippet() const { return m_latestThreadSnippet; }
QString Backend::callDurationText() const
{
    if (m_callState != "connected") {
        return QString();
    }
    int mins = m_callSeconds / 60;
    int secs = m_callSeconds % 60;
    return QString("%1:%2").arg(mins, 2, 10, QChar('0')).arg(secs, 2, 10, QChar('0'));
}
QString Backend::savedXs() const { return m_savedXs; }
QString Backend::savedCUser() const { return m_savedCUser; }
QString Backend::savedDatr() const { return m_savedDatr; }
QString Backend::nativeStepType() const { return m_nativeStepType; }
QString Backend::nativeStepId() const { return m_nativeStepId; }
QString Backend::nativeInstructions() const { return m_nativeInstructions; }
bool Backend::nativeCanCancel() const { return m_nativeCanCancel; }
QString Backend::nativeImageUrl() const { return m_nativeImageUrl; }
QString Backend::nativeWebviewUrl() const { return m_nativeWebviewUrl; }
QVariantList Backend::nativeFields() const { return m_nativeFields; }
QString Backend::nativeSelectFieldId() const { return m_nativeSelectFieldId; }
QVariantList Backend::nativeSelectOptions() const { return m_nativeSelectOptions; }
QString Backend::threadFilter() const { return m_threadFilter; }
DataModel *Backend::threadsModel() const { return m_threadsModel; }
DataModel *Backend::messagesModel() const { return m_messagesModel; }

void Backend::setBusy(bool b)
{
    if (m_busy != b) {
        m_busy = b;
        emit busyChanged();
    }
}

QNetworkReply *Backend::getRequest(const QString &path)
{
    QNetworkRequest req(QUrl(m_baseUrl + path));
    const QByteArray tok = readDaemonAuthToken();
    if (!tok.isEmpty()) {
        req.setRawHeader("X-MessengerX-Token", tok);
    }
    return m_nam->get(req);
}

QNetworkReply *Backend::postJson(const QString &path, const QVariantMap &payload)
{
    QByteArray body;
    JsonDataAccess jda;
    jda.saveToBuffer(QVariant(payload), &body);
    QNetworkRequest req(QUrl(m_baseUrl + path));
    req.setHeader(QNetworkRequest::ContentTypeHeader, "application/json");
    const QByteArray tok = readDaemonAuthToken();
    if (!tok.isEmpty()) {
        req.setRawHeader("X-MessengerX-Token", tok);
    }
    return m_nam->post(req, body);
}

QVariant Backend::parseJsonReply(QNetworkReply *reply, QString *errorOut) const
{
    QByteArray data = reply->readAll();
    int statusCode = reply->attribute(QNetworkRequest::HttpStatusCodeAttribute).toInt();

    JsonDataAccess jda;
    QVariant parsed = jda.loadFromBuffer(data);

    if (reply->error() != QNetworkReply::NoError || statusCode >= 400) {
        QString msg;
        if (parsed.type() == QVariant::Map) {
            msg = parsed.toMap().value("error").toString();
        }
        if (msg.isEmpty()) {
            msg = reply->errorString();
        }
        if (errorOut) {
            *errorOut = msg;
        }
        return QVariant();
    }
    if (jda.hasError()) {
        if (errorOut) {
            *errorOut = jda.error().errorMessage();
        }
        return QVariant();
    }
    return parsed;
}

void Backend::probeHealth()
{
    if (m_shuttingDown) {
        return;
    }
    QNetworkReply *reply = getRequest("/health");
    connect(reply, SIGNAL(finished()), this, SLOT(onHealthFinished()));
}

void Backend::onHealthFinished()
{
    QNetworkReply *reply = qobject_cast<QNetworkReply *>(sender());
    if (!reply) {
        return;
    }
    reply->deleteLater();

    QString err;
    QVariant v = parseJsonReply(reply, &err);
    if (!v.isValid() || v.type() != QVariant::Map) {
        if (!m_daemonReady) {
            ++m_healthMissCount;
            if ((m_healthMissCount == 3 || m_healthMissCount == 10 || m_healthMissCount == 18)
                && m_appFullscreen
                && (!m_daemon || m_daemon->state() == QProcess::NotRunning)) {
                invokeHeadlessStart();
            }
            if (m_healthMissCount == 25 && m_daemon && m_daemon->state() == QProcess::NotRunning) {
                qWarning() << "Headless daemon did not respond; starting local fallback daemon";
                startDaemon();
            }
        }
        return;
    }

    m_healthMissCount = 0;
    bool wasReady = m_daemonReady;
    bool wasLoggedIn = m_loggedIn;
    m_daemonReady = true;
    m_healthTimer->stop();

    applyStatusMap(v.toMap());
    if (m_pendingCallAccept) {
        m_pendingCallAccept = false;
        acceptCall();
    }
    if (!wasReady && !m_polling) {
        pollEvents();
    }
    if (!m_loggedIn && !m_autoLoginTried && m_lastError.isEmpty()
        && (!m_savedRaw.isEmpty() || (!m_savedXs.isEmpty() && !m_savedCUser.isEmpty() && !m_savedDatr.isEmpty()))) {
        m_autoLoginTried = true;
        loginBundle(m_savedXs, m_savedCUser, m_savedDatr, m_savedRaw);
    } else if (m_loggedIn && !wasLoggedIn) {
        refreshThreads();
    }
}

void Backend::applyStatusMap(const QVariantMap &m)
{
    bool wasLoggedIn = m_loggedIn;
    m_loggedIn = m.value("logged_in").toBool();
    m_connected = m.value("connected").toBool();
    m_e2eeConnected = m.value("e2ee_connected").toBool();
    m_e2eeStatus = m.value("e2ee_status").toString();
    m_historyEnrolled = m.value("history_enrolled").toBool();
    m_historyStatus = m.value("history_status").toString();
    m_userName = m.value("name").toString();
    m_userId = m.value("user_id").toString();
    m_userEmail = m.value("email").toString();
    m_userAvatarUrl = toFileUri(m.value("avatar_path").toString());
    {
        QStringList parts = m_userName.trimmed().split(' ', QString::SkipEmptyParts);
        if (parts.size() >= 2) {
            m_userInitials = (parts.first().left(1) + parts.last().left(1)).toUpper();
        } else if (parts.size() == 1) {
            m_userInitials = parts.first().left(1).toUpper();
        } else {
            m_userInitials = "?";
        }
    }
    QString lastErr = m.value("last_error").toString();
    if (!lastErr.isEmpty()) {
        m_lastError = lastErr;
        if (!m_loggedIn && (lastErr.contains("no longer valid", Qt::CaseInsensitive)
            || lastErr.contains("checkpoint", Qt::CaseInsensitive)
            || lastErr.contains("challenge", Qt::CaseInsensitive))) {
            m_savedXs.clear();
            m_savedRaw.clear();
            QSettings settings("Nhatu3rn", "Messenger10");
            settings.remove("cookies/xs");
            settings.remove("cookies/raw");
            settings.sync();
        }
    } else if (m_loggedIn && m_connected) {
        m_lastError.clear();
    }

    if (!m_daemonReady) {
        m_statusText = "Starting local Messenger engine...";
    } else if (!m_loggedIn) {
        m_statusText = lastErr.isEmpty() ? "Sign in with Facebook cookies" : ("Error: " + lastErr);
    } else if (m_connected) {
        QString who = m_userName.isEmpty() ? "Connected" : ("Connected as " + m_userName);
        QString e2 = m_e2eeStatus.isEmpty() ? (m_e2eeConnected ? "connected" : "connecting...") : m_e2eeStatus;
        if (m_e2eeConnected && m_historyEnrolled) {
            m_statusText = who + " (E2EE + History)";
        } else {
            m_statusText = who + " (E2EE: " + e2 + ")";
        }
    } else {
        m_statusText = lastErr.isEmpty() ? trKey("connectingCallEllipsis") : trKey("reconnecting");
    }
    emit stateChanged();

    if (m_loggedIn && !wasLoggedIn) {
        refreshThreads();
    }
}

void Backend::login(const QString &xs, const QString &cUser, const QString &datr)
{
    loginBundle(xs, cUser, datr, QString());
}

void Backend::loginBundle(const QString &xs, const QString &cUser, const QString &datr, const QString &rawCookies)
{
    if (!m_daemonReady) {
        m_lastError = trKey("toastStarting");
        emit stateChanged();
        emit toast(m_lastError);
        return;
    }
    QString cleanXs = xs.trimmed();
    QString cleanCUser = cUser.trimmed();
    QString cleanDatr = datr.trimmed();
    QString cleanRaw = rawCookies.trimmed();

    QVariantMap extracted;
    if (!cleanRaw.isEmpty()) {
        extracted = extractCookieFields(cleanRaw);
        if (cleanXs.isEmpty()) {
            cleanXs = extracted.value("xs").toString();
        }
        if (cleanCUser.isEmpty()) {
            cleanCUser = extracted.value("c_user").toString();
        }
        if (cleanDatr.isEmpty()) {
            cleanDatr = extracted.value("datr").toString();
        }
    }

    bool rawHasAll = !extracted.value("xs").toString().isEmpty()
        && !extracted.value("c_user").toString().isEmpty()
        && !extracted.value("datr").toString().isEmpty();

    if (cleanXs.isEmpty() || cleanCUser.isEmpty() || cleanDatr.isEmpty()) {
        m_lastError = trKey("toastCookieRequired");
        emit stateChanged();
        emit toast(m_lastError);
        return;
    }
    m_lastError.clear();
    emit stateChanged();
    setBusy(true);
    m_pendingXs = cleanXs;
    m_pendingCUser = cleanCUser;
    m_pendingDatr = cleanDatr;
    m_pendingRaw = rawHasAll ? cleanRaw : QString();
    QVariantMap body;
    if (rawHasAll) {
        body.insert("raw", cleanRaw);
    } else {
        body.insert("xs", m_pendingXs);
        body.insert("c_user", m_pendingCUser);
        body.insert("datr", m_pendingDatr);
    }
    QNetworkReply *reply = postJson("/login", body);
    connect(reply, SIGNAL(finished()), this, SLOT(onLoginFinished()));
}

void Backend::resetNativeLogin()
{
    bool wasWaitingOrPending = (m_nativeReply != 0) || (m_nativeStepType == "display_and_wait");
    if (m_nativeReply) {
        m_nativeReply->abort();
        m_nativeReply = 0;
    }
    setBusy(false);
    if (wasWaitingOrPending && m_daemonReady) {
        QNetworkReply *cancelReply = postJson("/login/native/cancel", QVariantMap());
        connect(cancelReply, SIGNAL(finished()), cancelReply, SLOT(deleteLater()));
    }
    m_nativeStepType.clear();
    m_nativeStepId.clear();
    m_nativeInstructions.clear();
    m_nativeCanCancel = false;
    m_nativeImageUrl.clear();
    m_nativeWebviewUrl.clear();
    m_nativeFields.clear();
    m_nativeSelectFieldId.clear();
    m_nativeSelectOptions.clear();
    emit nativeLoginChanged();
}

void Backend::startNativeLogin(const QString &platform)
{
    if (!m_daemonReady) {
        m_lastError = trKey("toastStarting");
        emit stateChanged();
        return;
    }
    if (m_nativeReply) {
        m_nativeReply->abort();
        m_nativeReply = 0;
    }
    m_lastError.clear();
    m_nativeStepType.clear();
    m_nativeStepId.clear();
    m_nativeInstructions.clear();
    m_nativeCanCancel = false;
    m_nativeImageUrl.clear();
    m_nativeWebviewUrl.clear();
    m_nativeFields.clear();
    m_nativeSelectFieldId.clear();
    m_nativeSelectOptions.clear();
    emit stateChanged();
    emit nativeLoginChanged();
    setBusy(true);

    QVariantMap body;
    if (!platform.trimmed().isEmpty()) {
        body.insert("platform", platform.trimmed());
    }
    m_nativeReply = postJson("/login/native/start", body);
    connect(m_nativeReply, SIGNAL(finished()), this, SLOT(onNativeLoginFinished()));
}

void Backend::submitNativeLogin(const QVariantMap &inputs, const QString &cookiesRaw)
{
    if (!m_daemonReady) {
        m_lastError = trKey("toastStarting");
        emit stateChanged();
        return;
    }
    if (m_nativeReply) {
        return;
    }
    m_lastError.clear();
    emit stateChanged();
    if (m_nativeStepType != "display_and_wait" || !cookiesRaw.trimmed().isEmpty() || !inputs.isEmpty()) {
        setBusy(true);
    }
    QVariantMap body;
    if (!inputs.isEmpty()) {
        body.insert("inputs", inputs);
    }
    if (!cookiesRaw.trimmed().isEmpty()) {
        body.insert("cookies_raw", cookiesRaw.trimmed());
    }
    m_nativeReply = postJson("/login/native/step", body);
    connect(m_nativeReply, SIGNAL(finished()), this, SLOT(onNativeLoginFinished()));
}

void Backend::cancelNativeLogin()
{
    if (!m_daemonReady) {
        return;
    }
    if (m_nativeReply) {
        m_nativeReply->abort();
        m_nativeReply = 0;
    }
    setBusy(true);
    m_nativeReply = postJson("/login/native/cancel", QVariantMap());
    connect(m_nativeReply, SIGNAL(finished()), this, SLOT(onNativeLoginFinished()));
}

void Backend::onNativeLoginFinished()
{
    QNetworkReply *reply = qobject_cast<QNetworkReply *>(sender());
    if (!reply) {
        return;
    }
    bool isStale = (m_nativeReply != 0 && reply != m_nativeReply);
    if (reply == m_nativeReply) {
        m_nativeReply = 0;
    }
    reply->deleteLater();
    if (isStale || reply->error() == QNetworkReply::OperationCanceledError) {
        return;
    }
    setBusy(false);

    QString err;
    QVariant v = parseJsonReply(reply, &err);
    if (!v.isValid() || v.type() != QVariant::Map) {
        if (!err.isEmpty()) {
            qWarning() << "[login/native] failed:" << err;
        }
        m_lastError = err.isEmpty() ? trKey("toastLoginFailed") : err;
        emit stateChanged();
        emit toast(m_lastError);
        return;
    }

    QVariantMap m = v.toMap();
    if (m.value("completed").toBool()) {
        m_nativeStepType.clear();
        m_nativeStepId.clear();
        m_nativeInstructions.clear();
        m_nativeCanCancel = false;
        m_nativeImageUrl.clear();
        m_nativeFields.clear();
        m_nativeSelectFieldId.clear();
        m_nativeSelectOptions.clear();
        m_savedXs.clear();
        m_savedRaw.clear();
        QSettings settings("Nhatu3rn", "Messenger10");
        settings.remove("cookies/xs");
        settings.remove("cookies/raw");
        settings.sync();
        m_lastError.clear();
        applyStatusMap(m.value("status").toMap());
        emit nativeLoginChanged();
        emit loginSucceeded();
        refreshThreads();
        return;
    }

    m_nativeStepType = m.value("type").toString();
    m_nativeStepId = m.value("step_id").toString();
    m_nativeInstructions = m.value("instructions").toString();
    m_nativeCanCancel = m.value("can_cancel").toBool();
    m_nativeImageUrl = toFileUri(m.value("image_path").toString());
    m_nativeWebviewUrl = m.value("webview_url").toString();
    m_nativeFields.clear();
    m_nativeSelectFieldId.clear();
    m_nativeSelectOptions.clear();

    QVariantList rawFields = m.value("fields").toList();
    for (int i = 0; i < rawFields.size(); ++i) {
        QVariantMap f = rawFields.at(i).toMap();
        if (f.value("type").toString() == "select" && m_nativeSelectFieldId.isEmpty()) {
            m_nativeSelectFieldId = f.value("id").toString();
            QVariantList opts = f.value("options").toList();
            QVariantList labels = f.value("option_labels").toList();
            for (int j = 0; j < opts.size(); ++j) {
                QVariantMap item;
                item.insert("value", opts.at(j).toString());
                item.insert("label", j < labels.size() ? labels.at(j).toString() : opts.at(j).toString());
                m_nativeSelectOptions.append(item);
            }
        } else {
            m_nativeFields.append(f);
        }
    }

    emit nativeLoginChanged();

    if (m_nativeStepType == "display_and_wait") {
        submitNativeLogin(QVariantMap(), QString());
    }
}

QVariantMap Backend::extractCookieFields(const QString &raw) const
{
    QVariantMap out;
    QString s = raw.trimmed();
    if (s.isEmpty()) {
        return out;
    }

    JsonDataAccess jda;
    QVariant parsed = jda.loadFromBuffer(s.toUtf8());
    if (!jda.hasError()) {
        if (parsed.type() == QVariant::List) {
            QVariantList arr = parsed.toList();
            for (int i = 0; i < arr.size(); ++i) {
                QVariantMap item = arr.at(i).toMap();
                QString name = item.value("name").toString().trimmed();
                QString val = item.value("value").toString().trimmed();
                if ((name == "xs" || name == "c_user" || name == "datr") && !val.isEmpty()) {
                    out.insert(name, val);
                }
            }
            if (!out.isEmpty()) {
                return out;
            }
        } else if (parsed.type() == QVariant::Map) {
            QVariantMap obj = parsed.toMap();
            QStringList keys;
            keys << "xs" << "c_user" << "datr";
            for (int i = 0; i < keys.size(); ++i) {
                QString k = keys.at(i);
                QString val = obj.value(k).toString().trimmed();
                if (!val.isEmpty()) {
                    out.insert(k, val);
                }
            }
            if (!out.isEmpty()) {
                return out;
            }
        }
    }

    if (s.startsWith("cookie:", Qt::CaseInsensitive)) {
        s = s.mid(7).trimmed();
    }
    if (s.contains('\n') && !s.contains(';')) {
        QStringList lines = s.split('\n', QString::SkipEmptyParts);
        for (int i = 0; i < lines.size(); ++i) {
            QString line = lines.at(i).trimmed();
            if (line.isEmpty() || line.startsWith('#')) {
                continue;
            }
            QStringList cols = line.split('\t');
            QString name, val;
            if (cols.size() >= 7) {
                name = cols.at(5).trimmed();
                val = cols.at(6).trimmed();
            } else if (cols.size() == 2) {
                name = cols.at(0).trimmed();
                val = cols.at(1).trimmed();
            } else {
                int eq = line.indexOf('=');
                if (eq > 0) {
                    name = line.left(eq).trimmed();
                    val = line.mid(eq + 1).trimmed();
                }
            }
            if ((name == "xs" || name == "c_user" || name == "datr") && !val.isEmpty()) {
                out.insert(name, val);
            }
        }
        return out;
    }

    QStringList parts = s.split(';', QString::SkipEmptyParts);
    for (int i = 0; i < parts.size(); ++i) {
        QString part = parts.at(i).trimmed();
        int eq = part.indexOf('=');
        if (eq > 0) {
            QString name = part.left(eq).trimmed();
            QString val = part.mid(eq + 1).trimmed();
            if ((name == "xs" || name == "c_user" || name == "datr") && !val.isEmpty()) {
                out.insert(name, val);
            }
        }
    }
    return out;
}

void Backend::onLoginFinished()
{
    QNetworkReply *reply = qobject_cast<QNetworkReply *>(sender());
    if (!reply) {
        return;
    }
    reply->deleteLater();
    setBusy(false);

    QString err;
    QVariant v = parseJsonReply(reply, &err);
    if (!v.isValid() || v.type() != QVariant::Map) {
        if (!err.isEmpty()) {
            qWarning() << "[login] failed:" << err;
        }
        m_lastError = trKey("toastLoginFailed");
        emit stateChanged();
        emit toast(m_lastError);
        return;
    }
    if (!m_pendingXs.isEmpty() && !m_pendingCUser.isEmpty() && !m_pendingDatr.isEmpty()) {
        m_savedXs = m_pendingXs;
        m_savedCUser = m_pendingCUser;
        m_savedDatr = m_pendingDatr;
        m_savedRaw = m_pendingRaw;
        QSettings settings("Nhatu3rn", "Messenger10");
        settings.setValue("cookies/xs", m_savedXs);
        settings.setValue("cookies/c_user", m_savedCUser);
        settings.setValue("cookies/datr", m_savedDatr);
        if (!m_savedRaw.isEmpty()) {
            settings.setValue("cookies/raw", m_savedRaw);
        } else {
            settings.remove("cookies/raw");
        }
        settings.sync();
    }
    m_lastError.clear();
    applyStatusMap(v.toMap());
    emit loginSucceeded();
    refreshThreads();
}

void Backend::logout()
{
    setBusy(true);
    QNetworkReply *reply = postJson("/logout", QVariantMap());
    connect(reply, SIGNAL(finished()), this, SLOT(onLogoutFinished()));
}

void Backend::onLogoutFinished()
{
    QNetworkReply *reply = qobject_cast<QNetworkReply *>(sender());
    if (!reply) {
        return;
    }
    reply->deleteLater();
    setBusy(false);

    QString err;
    parseJsonReply(reply, &err);
    m_loggedIn = false;
    m_connected = false;
    m_e2eeConnected = false;
    m_historyEnrolled = false;
    m_historyStatus.clear();
    m_pinError.clear();
    m_userName.clear();
    m_userId.clear();
    m_userEmail.clear();
    m_userAvatarUrl.clear();
    m_userInitials.clear();
    m_lastError.clear();
    m_savedXs.clear();
    m_savedCUser.clear();
    m_savedDatr.clear();
    m_savedRaw.clear();
    QSettings settings("Nhatu3rn", "Messenger10");
    settings.remove("cookies");
    settings.sync();
    if (m_hub) {
        m_hub->clearAllItems();
    }
    m_activeThreadId.clear();
    m_activeThreadName.clear();
    m_activeThreadAvatarUrl.clear();
    m_activeThreadInitials.clear();
    m_activeThreadAvatarBg.clear();
    m_activeThreadOnline = false;
    m_activeThreadLastActiveMs = 0;
    m_activeThreadTypingText.clear();
    m_peerTypingTimer->stop();
    m_activeThreadEncrypted = false;
    m_allThreads.clear();
    m_threadFilter.clear();
    m_threadsModel->clear();
    m_unreadTotal = 0;
    m_latestThreadName.clear();
    m_latestThreadSnippet.clear();
    m_rawMessages.clear();
    m_messagesModel->clear();
    m_messageIds.clear();
    m_statusText = "Signed out";
    emit stateChanged();
    emit threadFilterChanged();
    emit threadsSummaryChanged();
    emit activeThreadChanged();
}

void Backend::refreshThreads()
{
    if (!m_loggedIn) {
        return;
    }
    QNetworkReply *reply = getRequest("/threads");
    connect(reply, SIGNAL(finished()), this, SLOT(onThreadsFinished()));
}

void Backend::onThreadsFinished()
{
    QNetworkReply *reply = qobject_cast<QNetworkReply *>(sender());
    if (!reply) {
        return;
    }
    reply->deleteLater();

    QString err;
    QVariant v = parseJsonReply(reply, &err);
    if (!v.isValid() || v.type() != QVariant::Map) {
        if (!err.isEmpty()) {
            qWarning() << "[threads] failed:" << err;
            emit toast(trKey("toastThreadsFailed"));
        }
        return;
    }
    QVariantList list = v.toMap().value("threads").toList();
    setThreadsList(list);
}

void Backend::loadMoreThreads()
{
    if (!m_loggedIn) {
        return;
    }
    setBusy(true);
    QNetworkReply *reply = postJson("/threads/more", QVariantMap());
    connect(reply, SIGNAL(finished()), this, SLOT(onMoreThreadsFinished()));
}

void Backend::onMoreThreadsFinished()
{
    QNetworkReply *reply = qobject_cast<QNetworkReply *>(sender());
    if (!reply) {
        return;
    }
    reply->deleteLater();
    setBusy(false);

    QString err;
    QVariant v = parseJsonReply(reply, &err);
    if (!v.isValid() || v.type() != QVariant::Map) {
        if (!err.isEmpty()) {
            qWarning() << "[threads/more] failed:" << err;
            emit toast(trKey("toastThreadsFailed"));
        }
        return;
    }
    QVariantList list = v.toMap().value("threads").toList();
    setThreadsList(list);
}

void Backend::setThreadFilter(const QString &filter)
{
    QString clean = filter.trimmed();
    if (clean == m_threadFilter) {
        return;
    }
    m_threadFilter = clean;
    emit threadFilterChanged();
    rebuildThreadsModel();
}

void Backend::setThreadsList(const QVariantList &rawList)
{
    m_allThreads.clear();
    for (int i = 0; i < rawList.size(); ++i) {
        const QVariantMap norm = normalizeThread(rawList.at(i).toMap());
        m_allThreads.append(norm);
        if (m_hub) {
            m_hub->updateThreadTitle(norm.value("id").toString(), norm.value("name").toString());
        }
    }
    rebuildThreadsModel();
    tryOpenPendingThread();
}

void Backend::rebuildThreadsModel()
{
    m_threadsModel->clear();
    QString q = m_threadFilter.toLower();
    QVariantList filtered;
    int totalUnread = 0;
    QString topName;
    QString topSnippet;
    for (int i = 0; i < m_allThreads.size(); ++i) {
        QVariantMap item = m_allThreads.at(i).toMap();
        const QString tid = item.value("id").toString();
        const bool isArchived = m_archivedThreads.contains(tid);
        item.insert("archived", isArchived);
        if (!isArchived) {
            totalUnread += item.value("unread_count").toInt();
            if (topName.isEmpty()) {
                topName = item.value("name").toString();
                topSnippet = item.value("snippet").toString();
            }
        }
        if (isArchived != m_showArchived) {
            continue;
        }
        if (q.isEmpty()
            || item.value("name").toString().toLower().contains(q)
            || item.value("snippet").toString().toLower().contains(q)) {
            filtered.append(item);
        }
    }
    m_threadsModel->append(filtered);

    if (totalUnread != m_unreadTotal || topName != m_latestThreadName || topSnippet != m_latestThreadSnippet) {
        m_unreadTotal = totalUnread;
        m_latestThreadName = topName;
        m_latestThreadSnippet = topSnippet;
        emit threadsSummaryChanged();
    }
}

void Backend::openThread(const QString &threadId, const QString &threadName, bool encrypted)
{
    clearThreadNotification(threadId);
    m_activeThreadId = threadId;
    m_activeThreadName = threadName;
    m_expandedSystemRuns.clear();
    m_activeThreadAvatarUrl.clear();
    m_activeThreadInitials = threadName.trimmed().left(1).toUpper();
    if (m_activeThreadInitials.isEmpty()) {
        m_activeThreadInitials = "?";
    }
    m_activeThreadAvatarBg = "#0084FF";
    m_activeThreadOnline = false;
    m_activeThreadLastActiveMs = 0;
    m_activeThreadTypingText.clear();
    m_peerTypingTimer->stop();
    m_activeThreadEncrypted = encrypted;
    m_activeThreadCanCall = (threadId != QString("156025504001094"));
    for (int i = 0; i < m_allThreads.size(); ++i) {
        QVariantMap t = m_allThreads.at(i).toMap();
        if (t.value("id").toString() == threadId) {
            m_activeThreadCanCall = (threadId != QString("156025504001094")) && t.value("is_one_to_one", true).toBool();
            m_activeThreadOnline = t.value("online").toBool();
            m_activeThreadLastActiveMs = t.value("last_active_ms").toLongLong();
            m_activeThreadAvatarUrl = t.value("avatar_url").toString();
            const QString init = t.value("initials").toString();
            if (!init.isEmpty()) {
                m_activeThreadInitials = init;
            }
            const QString bg = t.value("avatar_bg").toString();
            if (!bg.isEmpty()) {
                m_activeThreadAvatarBg = bg;
            }
            break;
        }
    }
    m_hasMoreHistory = !encrypted || m_historyEnrolled;
    m_chatError.clear();
    m_typingTimer->stop();
    m_typingActive = false;
    clearReplyTarget();
    m_rawMessages.clear();
    m_messagesModel->clear();
    m_messageIds.clear();
    emit activeThreadChanged();

    setBusy(true);
    QNetworkReply *reply = getRequest("/threads/" + threadId + "/messages");
    connect(reply, SIGNAL(finished()), this, SLOT(onMessagesFinished()));

    QNetworkReply *readReply = postJson("/threads/" + threadId + "/read", QVariantMap());
    connect(readReply, SIGNAL(finished()), readReply, SLOT(deleteLater()));
}

void Backend::loadOlderMessages()
{
    if (m_activeThreadId.isEmpty() || m_busy || !m_hasMoreHistory) {
        return;
    }
    m_chatError.clear();
    emit activeThreadChanged();
    setBusy(true);
    QNetworkReply *reply = postJson("/threads/" + m_activeThreadId + "/history", QVariantMap());
    connect(reply, SIGNAL(finished()), this, SLOT(onHistoryFinished()));
}

void Backend::reconnectE2EE()
{
    if (!m_loggedIn) {
        return;
    }
    QNetworkReply *reply = postJson("/e2ee/reconnect", QVariantMap());
    connect(reply, SIGNAL(finished()), reply, SLOT(deleteLater()));
}

void Backend::restoreHistoryPin(const QString &pin)
{
    if (m_busy) {
        return;
    }
    if (!m_loggedIn) {
        m_pinError = trKey("toastLoginFirst");
        emit stateChanged();
        emit toast(m_pinError);
        return;
    }
    if (m_historyEnrolled) {
        emit toast(trKey("e2eeAlreadyUnlocked"));
        return;
    }
    QString trimmed = pin.trimmed();
    if (trimmed.length() != 6) {
        m_pinError = trKey("toastPinLength");
        emit stateChanged();
        emit toast(m_pinError);
        return;
    }
    m_pinError.clear();
    emit stateChanged();
    setBusy(true);
    QVariantMap body;
    body.insert("pin", trimmed);
    QNetworkReply *reply = postJson("/e2ee/pin", body);
    connect(reply, SIGNAL(finished()), this, SLOT(onPinFinished()));
}

void Backend::onPinFinished()
{
    QNetworkReply *reply = qobject_cast<QNetworkReply *>(sender());
    if (!reply) {
        return;
    }
    reply->deleteLater();
    setBusy(false);

    QString err;
    QVariant v = parseJsonReply(reply, &err);
    if (!v.isValid() || v.type() != QVariant::Map) {
        if (!err.isEmpty()) {
            qWarning() << "[e2ee/pin] failed:" << err;
        }
        m_pinError = trKey("toastPinFailed");
        emit stateChanged();
        emit toast(m_pinError);
        return;
    }
    m_pinError.clear();
    applyStatusMap(v.toMap());
    emit pinSucceeded();
    emit toast(trKey("toastE2eeUnlocked"));

    if (!m_activeThreadId.isEmpty() && m_activeThreadEncrypted) {
        openThread(m_activeThreadId, m_activeThreadName, true);
    }
}

void Backend::fetchLogs()
{
    if (!m_daemonReady) {
        return;
    }
    QNetworkReply *reply = getRequest("/logs");
    connect(reply, SIGNAL(finished()), this, SLOT(onLogsFinished()));
}

void Backend::onLogsFinished()
{
    QNetworkReply *reply = qobject_cast<QNetworkReply *>(sender());
    if (!reply) {
        return;
    }
    reply->deleteLater();
    QString err;
    QVariant v = parseJsonReply(reply, &err);
    QString daemonLogs;
    if (!v.isValid() || v.type() != QVariant::Map) {
        daemonLogs = "Failed to fetch logs: " + err;
    } else {
        daemonLogs = v.toMap().value("logs").toString();
        if (daemonLogs.isEmpty()) {
            daemonLogs = "(no logs yet)";
        }
    }

    QString headlessHeader = QString("[Headless] running=%1\n").arg(isHeadlessRunning() ? "true" : "false");
    QFile hf(QDir::homePath() + "/headless.log");
    if (hf.open(QIODevice::ReadOnly | QIODevice::Text)) {
        const qint64 sz = hf.size();
        if (sz > 3072) {
            hf.seek(sz - 3072);
        }
        const QString hTail = QString::fromUtf8(hf.readAll()).trimmed();
        if (!hTail.isEmpty()) {
            headlessHeader += hTail + "\n";
        }
    }
    m_debugLogs = headlessHeader + "\n[Daemon]\n" + daemonLogs;
    emit logsChanged();
}

void Backend::closeThread()
{
    cancelVoiceRecord();
    m_typingTimer->stop();
    if (m_typingActive && !m_activeThreadId.isEmpty()) {
        m_typingActive = false;
        QVariantMap body;
        body.insert("typing", false);
        QNetworkReply *r = postJson("/threads/" + m_activeThreadId + "/typing", body);
        connect(r, SIGNAL(finished()), r, SLOT(deleteLater()));
    }
    clearReplyTarget();
    m_activeThreadId.clear();
    m_activeThreadName.clear();
    m_activeThreadAvatarUrl.clear();
    m_activeThreadInitials.clear();
    m_activeThreadAvatarBg.clear();
    m_activeThreadOnline = false;
    m_activeThreadLastActiveMs = 0;
    m_activeThreadTypingText.clear();
    m_peerTypingTimer->stop();
    m_chatError.clear();
    m_activeThreadEncrypted = false;
    m_activeThreadCanCall = false;
    m_hasMoreHistory = false;
    m_rawMessages.clear();
    m_expandedSystemRuns.clear();
    m_messagesModel->clear();
    m_messageIds.clear();
    emit activeThreadChanged();
}

void Backend::onMessagesFinished()
{
    QNetworkReply *reply = qobject_cast<QNetworkReply *>(sender());
    if (!reply) {
        return;
    }
    reply->deleteLater();
    setBusy(false);

    QString err;
    QVariant v = parseJsonReply(reply, &err);
    if (!v.isValid() || v.type() != QVariant::Map) {
        if (!err.isEmpty()) {
            qWarning() << "[messages] failed:" << err;
            m_chatError = trKey("toastMessagesFailed");
            emit activeThreadChanged();
            emit toast(m_chatError);
        }
        return;
    }
    QVariantMap payload = v.toMap();
    m_hasMoreHistory = payload.value("has_more").toBool();
    emit activeThreadChanged();

    QVariantList list = payload.value("messages").toList();
    bool anyChanged = false;
    for (int i = list.size() - 1; i >= 0; --i) {
        if (insertOrUpdateRawMessage(list.at(i).toMap())) {
            anyChanged = true;
        }
    }
    if (anyChanged) {
        rebuildMessagesModel();
        emit activeThreadChanged();
    }
}

void Backend::onHistoryFinished()
{
    QNetworkReply *reply = qobject_cast<QNetworkReply *>(sender());
    if (!reply) {
        return;
    }
    reply->deleteLater();
    setBusy(false);

    QString err;
    QVariant v = parseJsonReply(reply, &err);
    if (!v.isValid() || v.type() != QVariant::Map) {
        if (!err.isEmpty()) {
            qWarning() << "[history] failed:" << err;
            emit toast(trKey("toastHistoryFailed"));
        }
        return;
    }
    QVariantMap payload = v.toMap();
    m_hasMoreHistory = payload.value("has_more").toBool();
    emit activeThreadChanged();

    int beforeCount = m_rawMessages.size();
    QVariantList list = payload.value("messages").toList();
    bool anyChanged = false;
    for (int i = list.size() - 1; i >= 0; --i) {
        if (insertOrUpdateRawMessage(list.at(i).toMap())) {
            anyChanged = true;
        }
    }
    if (anyChanged) {
        rebuildMessagesModel();
        emit activeThreadChanged();
    }
    if (m_rawMessages.size() == beforeCount && !m_hasMoreHistory) {
        emit toast(trKey("toastNoOlderMessages"));
    }
}

void Backend::sendMessage(const QString &text)
{
    QString trimmed = text.trimmed();
    if (trimmed.isEmpty() || m_activeThreadId.isEmpty()) {
        return;
    }
    m_typingTimer->stop();
    m_typingActive = false;
    m_chatError.clear();
    emit activeThreadChanged();
    QVariantMap body;
    body.insert("text", trimmed);
    if (!m_replyToId.isEmpty()) {
        body.insert("reply_to_id", m_replyToId);
    }
    QNetworkReply *reply = postJson("/threads/" + m_activeThreadId + "/send", body);
    connect(reply, SIGNAL(finished()), this, SLOT(onSendFinished()));
}

void Backend::onSendFinished()
{
    QNetworkReply *reply = qobject_cast<QNetworkReply *>(sender());
    if (!reply) {
        return;
    }
    reply->deleteLater();

    QString err;
    QVariant v = parseJsonReply(reply, &err);
    if (!v.isValid() || v.type() != QVariant::Map) {
        if (!err.isEmpty()) {
            qWarning() << "[send] failed:" << err;
        }
        m_chatError = trKey("toastSendFailed");
        emit activeThreadChanged();
        emit toast(m_chatError);
        return;
    }
    clearReplyTarget();
    QVariantMap sentMsg = v.toMap();
    appendOrPrependMessage(sentMsg, true);
    if (m_hub && !m_activeThreadId.isEmpty()) {
        const QString preview = sentMsg.value("text").toString().trimmed();
        const qint64 ts = sentMsg.value("timestamp_ms").toLongLong();
        m_hub->noteOutgoing(m_activeThreadId, preview.isEmpty() ? QString("Sent a message") : preview, ts);
    }
    emit messageSent();
}

void Backend::sendMedia(const QString &filePath)
{
    const QString path = filePath.trimmed();
    if (path.isEmpty() || m_activeThreadId.isEmpty()) {
        return;
    }
    setBusy(true);
    m_chatError.clear();
    emit activeThreadChanged();
    QVariantMap body;
    body.insert("path", path);
    QNetworkReply *reply = postJson("/threads/" + m_activeThreadId + "/send-media", body);
    connect(reply, SIGNAL(finished()), this, SLOT(onSendMediaFinished()));
}

void Backend::onSendMediaFinished()
{
    QNetworkReply *reply = qobject_cast<QNetworkReply *>(sender());
    if (!reply) {
        return;
    }
    reply->deleteLater();
    setBusy(false);

    if (!m_voiceLastSentPath.isEmpty()) {
        QFile::remove(m_voiceLastSentPath);
        m_voiceLastSentPath.clear();
    }

    QString err;
    QVariant v = parseJsonReply(reply, &err);
    if (!v.isValid() || v.type() != QVariant::Map) {
        if (!err.isEmpty()) {
            qWarning() << "[send-media] failed:" << err;
        }
        m_chatError = trKey("toastSendMediaFailed");
        emit activeThreadChanged();
        emit toast(m_chatError);
        return;
    }
    QVariantMap sentMedia = v.toMap();
    appendOrPrependMessage(sentMedia, true);
    if (m_hub && !m_activeThreadId.isEmpty()) {
        const QString fname = sentMedia.value("file_name").toString().trimmed();
        const QString preview = !sentMedia.value("image_path").toString().isEmpty()
            ? QString("[Photo]")
            : (fname.isEmpty() ? QString("[Attachment]") : (QString("[") + fname + QString("]")));
        m_hub->noteOutgoing(m_activeThreadId, preview, sentMedia.value("timestamp_ms").toLongLong());
    }
    emit toast(trKey("toastSent"));
}

void Backend::setReplyTarget(const QString &msgId, const QString &sender, const QString &text)
{
    const QString id = msgId.trimmed();
    if (id.isEmpty()) {
        return;
    }
    m_replyToId = id;
    m_replyToSender = sender.trimmed();
    QString snippet = text.trimmed();
    if (snippet.isEmpty()) {
        snippet = "[attachment]";
    } else if (snippet.length() > 72) {
        snippet = snippet.left(72) + "...";
    }
    m_replyToText = snippet;
    emit replyChanged();
}

void Backend::clearReplyTarget()
{
    if (m_replyToId.isEmpty() && m_replyToSender.isEmpty() && m_replyToText.isEmpty()) {
        return;
    }
    m_replyToId.clear();
    m_replyToSender.clear();
    m_replyToText.clear();
    emit replyChanged();
}

void Backend::unsendMessage(const QString &msgId)
{
    const QString id = msgId.trimmed();
    if (m_activeThreadId.isEmpty() || id.isEmpty()) {
        return;
    }
    QVariantMap body;
    body.insert("message_id", id);
    QNetworkReply *reply = postJson("/threads/" + m_activeThreadId + "/unsend", body);
    connect(reply, SIGNAL(finished()), this, SLOT(onUnsendFinished()));
}

void Backend::bulkUnsendMessages(const QStringList &messageIds)
{
    if (m_activeThreadId.isEmpty()) {
        return;
    }
    for (int i = 0; i < messageIds.size(); ++i) {
        const QString id = messageIds.at(i).trimmed();
        if (id.isEmpty()) {
            continue;
        }
        QVariantMap body;
        body.insert("message_id", id);
        QNetworkReply *reply = postJson("/threads/" + m_activeThreadId + "/unsend", body);
        connect(reply, SIGNAL(finished()), reply, SLOT(deleteLater()));
    }
}

void Backend::onUnsendFinished()
{
    QNetworkReply *reply = qobject_cast<QNetworkReply *>(sender());
    if (!reply) {
        return;
    }
    reply->deleteLater();
    QString err;
    QVariant v = parseJsonReply(reply, &err);
    if (!v.isValid() && !err.isEmpty()) {
        qWarning() << "[unsend] failed:" << err;
        emit toast(trKey("toastUnsendFailed"));
    }
}

void Backend::notifyTyping(bool hasText)
{
    if (m_activeThreadId.isEmpty() || !m_connected) {
        return;
    }
    if (hasText) {
        if (!m_typingActive) {
            m_typingActive = true;
            QVariantMap body;
            body.insert("typing", true);
            QNetworkReply *reply = postJson("/threads/" + m_activeThreadId + "/typing", body);
            connect(reply, SIGNAL(finished()), reply, SLOT(deleteLater()));
        }
        m_typingTimer->start();
    } else {
        m_typingTimer->stop();
        onTypingTimeout();
    }
}

void Backend::onTypingTimeout()
{
    if (!m_typingActive || m_activeThreadId.isEmpty()) {
        m_typingActive = false;
        return;
    }
    m_typingActive = false;
    QVariantMap body;
    body.insert("typing", false);
    QNetworkReply *reply = postJson("/threads/" + m_activeThreadId + "/typing", body);
    connect(reply, SIGNAL(finished()), reply, SLOT(deleteLater()));
}

void Backend::onPeerTypingTimeout()
{
    if (!m_activeThreadTypingText.isEmpty()) {
        m_activeThreadTypingText.clear();
        emit activeThreadChanged();
    }
}

void Backend::reactMessage(const QString &messageId, const QString &emoji)
{
    if (m_activeThreadId.isEmpty() || messageId.trimmed().isEmpty()) {
        return;
    }
    QVariantMap body;
    body.insert("message_id", messageId.trimmed());
    body.insert("emoji", emoji);
    QNetworkReply *reply = postJson("/threads/" + m_activeThreadId + "/react", body);
    connect(reply, SIGNAL(finished()), this, SLOT(onReactFinished()));
}

void Backend::onReactFinished()
{
    QNetworkReply *reply = qobject_cast<QNetworkReply *>(sender());
    if (!reply) {
        return;
    }
    reply->deleteLater();
    QString err;
    QVariant v = parseJsonReply(reply, &err);
    if (!v.isValid() && !err.isEmpty()) {
        qWarning() << "[react] failed:" << err;
        emit toast(trKey("toastReactFailed"));
    }
}

void Backend::editMessage(const QString &messageId, const QString &text)
{
    const QString mid = messageId.trimmed();
    const QString trimmed = text.trimmed();
    if (m_activeThreadId.isEmpty() || mid.isEmpty() || trimmed.isEmpty()) {
        return;
    }
    QVariantMap body;
    body.insert("message_id", mid);
    body.insert("text", trimmed);
    QNetworkReply *reply = postJson("/threads/" + m_activeThreadId + "/edit", body);
    connect(reply, SIGNAL(finished()), this, SLOT(onEditFinished()));
}

void Backend::onEditFinished()
{
    QNetworkReply *reply = qobject_cast<QNetworkReply *>(sender());
    if (!reply) {
        return;
    }
    reply->deleteLater();
    QString err;
    QVariant v = parseJsonReply(reply, &err);
    if (!v.isValid() && !err.isEmpty()) {
        qWarning() << "[edit] failed:" << err;
        emit toast(trKey("toastEditFailed"));
    }
}

void Backend::forwardMessage(const QString &messageId, const QString &targetThreadId)
{
    const QString mid = messageId.trimmed();
    const QString tid = targetThreadId.trimmed();
    if (m_activeThreadId.isEmpty() || mid.isEmpty() || tid.isEmpty()) {
        return;
    }
    QVariantMap body;
    body.insert("message_id", mid);
    body.insert("target_thread_id", tid);
    QNetworkReply *reply = postJson("/threads/" + m_activeThreadId + "/forward", body);
    connect(reply, SIGNAL(finished()), this, SLOT(onForwardFinished()));
}

void Backend::bulkForwardMessages(const QStringList &messageIds, const QString &targetThreadId)
{
    const QString tid = targetThreadId.trimmed();
    if (m_activeThreadId.isEmpty() || tid.isEmpty()) {
        return;
    }
    int sent = 0;
    for (int i = 0; i < messageIds.size(); ++i) {
        const QString mid = messageIds.at(i).trimmed();
        if (mid.isEmpty()) {
            continue;
        }
        QVariantMap body;
        body.insert("message_id", mid);
        body.insert("target_thread_id", tid);
        QNetworkReply *reply = postJson("/threads/" + m_activeThreadId + "/forward", body);
        connect(reply, SIGNAL(finished()), reply, SLOT(deleteLater()));
        ++sent;
    }
    if (sent > 0) {
        emit toast(trKey("toastForwarded"));
    }
}

void Backend::onForwardFinished()
{
    QNetworkReply *reply = qobject_cast<QNetworkReply *>(sender());
    if (!reply) {
        return;
    }
    reply->deleteLater();
    QString err;
    QVariant v = parseJsonReply(reply, &err);
    if (!v.isValid() && !err.isEmpty()) {
        qWarning() << "[forward] failed:" << err;
        emit toast(trKey("toastForwardFailed"));
    } else {
        emit toast(trKey("toastForwarded"));
    }
}

void Backend::searchContacts(const QString &query)
{
    if (!m_daemonReady || !m_loggedIn) {
        return;
    }
    const QString enc = QString::fromUtf8(QUrl::toPercentEncoding(query.trimmed()));
    QNetworkReply *reply = getRequest("/contacts?q=" + enc);
    connect(reply, SIGNAL(finished()), this, SLOT(onContactsFinished()));
}

void Backend::onContactsFinished()
{
    QNetworkReply *reply = qobject_cast<QNetworkReply *>(sender());
    if (!reply) {
        return;
    }
    reply->deleteLater();
    QString err;
    QVariant v = parseJsonReply(reply, &err);
    if (!v.isValid() || v.type() != QVariant::Map) {
        return;
    }
    const QVariantList list = v.toMap().value("contacts").toList();
    QVariantList rows;
    for (int i = 0; i < list.size(); ++i) {
        const QVariantMap c = list.at(i).toMap();
        const qint64 idVal = c.value("id").toLongLong();
        const QString name = c.value("name").toString().trimmed();
        if (idVal <= 0 || name.isEmpty()) {
            continue;
        }
        QVariantMap item;
        item.insert("id", QString::number(idVal));
        item.insert("name", name);
        item.insert("avatar_url", toFileUri(c.value("avatar_path").toString()));
        item.insert("initials", name.left(1).toUpper());
        item.insert("avatar_bg", "#0084FF");
        rows.append(item);
    }
    m_contactsModel->clear();
    m_contactsModel->append(rows);
}

void Backend::votePoll(const QString &pollId, const QVariantList &selectedOptionIds)
{
    const QString trimmedPollId = pollId.trimmed();
    if (m_activeThreadId.isEmpty() || trimmedPollId.isEmpty()) {
        return;
    }
    QVariantList cleanIds;
    for (int i = 0; i < selectedOptionIds.size(); ++i) {
        const QString oid = selectedOptionIds.at(i).toString().trimmed();
        if (!oid.isEmpty()) {
            cleanIds.append(oid);
        }
    }
    QVariantMap body;
    body.insert("poll_id", trimmedPollId);
    body.insert("selected_options", cleanIds);
    QNetworkReply *reply = postJson("/threads/" + m_activeThreadId + "/poll/vote", body);
    connect(reply, SIGNAL(finished()), this, SLOT(onVotePollFinished()));
}

void Backend::onVotePollFinished()
{
    QNetworkReply *reply = qobject_cast<QNetworkReply *>(sender());
    if (!reply) {
        return;
    }
    reply->deleteLater();
    QString err;
    QVariant v = parseJsonReply(reply, &err);
    if (!v.isValid() && !err.isEmpty()) {
        qWarning() << "[votePoll] failed:" << err;
        emit toast(trKey("toastVoteFailed"));
    }
}

void Backend::expandSystemRun(const QString &runKey)
{
    const QString key = runKey.trimmed();
    if (key.isEmpty() || m_expandedSystemRuns.contains(key)) {
        return;
    }
    m_expandedSystemRuns.insert(key);
    rebuildMessagesModel();
}

void Backend::startCall(const QString &callType)
{
    if (m_activeThreadId.isEmpty() || !m_activeThreadCanCall || callActive()) {
        return;
    }
    const QString ct = (callType.trimmed().toLower() == "video") ? QString("video") : QString("voice");
    m_callMuted = false;
    m_callCameraEnabled = true;
    m_callSpeaker = false;
    m_callMinimized = false;
    m_callSeconds = 0;
    m_callDurationTimer->stop();
    m_callAudio->setMuted(false);
    m_callAudio->setSpeaker(false);
    m_callState = "calling";
    m_callCallerName = m_activeThreadName;
    m_callCallerAvatarUrl = m_activeThreadAvatarUrl;
    m_callType = ct;
    emit callChanged();
    if (ct == "video") {
        m_callVideo->startPreview();
    }

    QVariantMap body;
    body.insert("thread_id", m_activeThreadId);
    body.insert("call_type", ct);
    QNetworkReply *reply = postJson("/call/start", body);
    connect(reply, SIGNAL(finished()), this, SLOT(onStartCallFinished()));
}

void Backend::onStartCallFinished()
{
    QNetworkReply *reply = qobject_cast<QNetworkReply *>(sender());
    if (!reply) {
        return;
    }
    reply->deleteLater();

    QString err;
    QVariant v = parseJsonReply(reply, &err);
    if (!v.isValid() || v.type() != QVariant::Map) {
        if (!err.isEmpty()) {
            qWarning() << "[call/start] failed:" << err;
        }
        stopCallMedia();
        m_callState.clear();
        m_callCallerName.clear();
        m_callCallerAvatarUrl.clear();
        m_callType.clear();
        emit callChanged();
        emit toast(trKey("toastCallFailed"));
        return;
    }

    QVariantMap m = v.toMap();
    QString st = m.value("state").toString();
    if (!st.isEmpty() && m_callState == "calling") {
        m_callState = st;
        emit callChanged();
    }
}

void Backend::acceptCall()
{
    dismissIncomingCallDialog();
    m_callMuted = false;
    m_callCameraEnabled = true;
    m_callSpeaker = false;
    m_callMinimized = false;
    m_callSeconds = 0;
    m_callDurationTimer->stop();
    m_callAudio->setMuted(false);
    m_callAudio->setSpeaker(false);
    m_callState = "connecting";
    emit callChanged();
    QNetworkReply *reply = postJson("/call/accept", QVariantMap());
    connect(reply, SIGNAL(finished()), this, SLOT(onAcceptCallFinished()));
}

void Backend::onAcceptCallFinished()
{
    QNetworkReply *reply = qobject_cast<QNetworkReply *>(sender());
    if (!reply) {
        return;
    }
    reply->deleteLater();

    QString err;
    QVariant v = parseJsonReply(reply, &err);
    if (!v.isValid() || v.type() != QVariant::Map) {
        if (!err.isEmpty()) {
            qWarning() << "[call/accept] failed:" << err;
        }
        stopCallMedia();
        m_callState.clear();
        m_callCallerName.clear();
        m_callCallerAvatarUrl.clear();
        m_callType.clear();
        emit callChanged();
        emit toast(trKey("toastAnswerFailed"));
        return;
    }

    QVariantMap m = v.toMap();
    m_callState = m.value("state").toString();
    if (m_callState.isEmpty()) {
        m_callState = "connected";
    }
    if (m_callCallerName.isEmpty()) {
        m_callCallerName = m.value("caller_name").toString().trimmed();
        if (m_callCallerName.isEmpty()) {
            m_callCallerName = m.value("caller_id").toString().trimmed();
        }
    }
    if (m_callType.isEmpty()) {
        m_callType = m.value("call_type").toString().trimmed();
        if (m_callType.isEmpty()) {
            m_callType = "voice";
        }
    }
    if (m_callState == "connected" && !m_callDurationTimer->isActive()) {
        m_callSeconds = 0;
        m_callDurationTimer->start();
    }
    emit callChanged();
    if (!m_callAudio->isRunning()) {
        m_callAudio->startPlayback("127.0.0.1", 18080);
    }
    if (m_callType == "video" && !m_callVideo->isRunning()) {
        m_callVideo->startVideo("127.0.0.1", 18080);
    }
}

void Backend::hangupCall()
{
    dismissIncomingCallDialog();
    stopCallMedia();
    m_callDurationTimer->stop();
    m_callSeconds = 0;
    m_callMuted = false;
    m_callCameraEnabled = true;
    m_callSpeaker = false;
    m_callMinimized = false;
    m_callAudio->setMuted(false);
    m_callAudio->setSpeaker(false);
    m_callState.clear();
    m_callCallerName.clear();
    m_callCallerAvatarUrl.clear();
    m_callType.clear();
    emit callChanged();
    QNetworkReply *reply = postJson("/call/hangup", QVariantMap());
    connect(reply, SIGNAL(finished()), this, SLOT(onHangupCallFinished()));
}

void Backend::setCallMinimized(bool minimized)
{
    if (m_callMinimized != minimized) {
        m_callMinimized = minimized;
        emit callChanged();
    }
}

void Backend::onCallTick()
{
    if (m_callState == "connected") {
        ++m_callSeconds;
        emit callChanged();
    }
}

void Backend::stopCallMedia()
{
    if (m_callAudio) {
        m_callAudio->stopPlayback();
    }
    if (m_callVideo) {
        m_callVideo->stopVideo();
    }
    if (m_hasRemoteVideo || !m_remoteVideoImage.isNull()) {
        m_remoteVideoImage = bb::cascades::Image();
        m_hasRemoteVideo = false;
        emit remoteVideoChanged();
    }
    if (m_hasLocalVideo || !m_localVideoImage.isNull()) {
        m_localVideoImage = bb::cascades::Image();
        m_hasLocalVideo = false;
        emit localVideoChanged();
    }
}

static bb::cascades::Image makeCallImageFromRgbx(const QByteArray &rgbx, int width, int height)
{
    if (width <= 0 || height <= 0 || width > 1280 || height > 720) {
        return bb::cascades::Image();
    }
    const int rowBytes = width * 4;
    if (rgbx.size() != rowBytes * height) {
        return bb::cascades::Image();
    }
    bb::ImageData imgData(bb::PixelFormat::RGBX, width, height);
    unsigned char *dst = imgData.pixels();
    const int stride = imgData.bytesPerLine();
    const char *src = rgbx.constData();
    for (int y = 0; y < height; ++y) {
        std::memcpy(dst + y * stride, src + y * rowBytes, static_cast<size_t>(rowBytes));
    }
    return bb::cascades::Image(imgData);
}

void Backend::onRemoteVideoFrameReady()
{
    if (!m_callVideo) {
        return;
    }
    QByteArray rgbx;
    int width = 0;
    int height = 0;
    if (!m_callVideo->takeLatestFrame(rgbx, width, height)) {
        return;
    }
    bb::cascades::Image img = makeCallImageFromRgbx(rgbx, width, height);
    if (!img.isNull()) {
        m_remoteVideoImage = img;
        m_hasRemoteVideo = true;
        emit remoteVideoChanged();
    }
}

void Backend::onLocalVideoFrameReady()
{
    if (!m_callVideo || !m_callCameraEnabled) {
        return;
    }
    QByteArray rgbx;
    int width = 0;
    int height = 0;
    if (!m_callVideo->takeLatestLocalFrame(rgbx, width, height)) {
        return;
    }
    bb::cascades::Image img = makeCallImageFromRgbx(rgbx, width, height);
    if (!img.isNull()) {
        m_localVideoImage = img;
        m_hasLocalVideo = true;
        emit localVideoChanged();
    }
}

void Backend::switchCallCamera()
{
    if (m_callVideo) {
        m_callVideo->switchCamera();
    }
}

void Backend::toggleMute()
{
    m_callMuted = !m_callMuted;
    m_callAudio->setMuted(m_callMuted);
    emit callChanged();
    QVariantMap body;
    body.insert("audio_enabled", !m_callMuted);
    QNetworkReply *reply = postJson("/call/media", body);
    connect(reply, SIGNAL(finished()), reply, SLOT(deleteLater()));
}

void Backend::toggleCamera()
{
    m_callCameraEnabled = !m_callCameraEnabled;
    if (m_callVideo) {
        m_callVideo->setCameraEnabled(m_callCameraEnabled);
    }
    if (!m_callCameraEnabled && (m_hasLocalVideo || !m_localVideoImage.isNull())) {
        m_hasLocalVideo = false;
        m_localVideoImage = bb::cascades::Image();
        emit localVideoChanged();
    }
    emit callChanged();
    QVariantMap body;
    body.insert("video_enabled", m_callCameraEnabled);
    QNetworkReply *reply = postJson("/call/media", body);
    connect(reply, SIGNAL(finished()), reply, SLOT(deleteLater()));
}

void Backend::upgradeToVideoCall()
{
    if (m_callState != "connected" || m_callType == "video") {
        return;
    }
    m_callType = "video";
    m_callCameraEnabled = true;
    emit callChanged();
    if (m_callVideo && !m_callVideo->isRunning()) {
        m_callVideo->startVideo("127.0.0.1", 18080);
    }
    QVariantMap body;
    body.insert("video_enabled", true);
    QNetworkReply *reply = postJson("/call/media", body);
    connect(reply, SIGNAL(finished()), reply, SLOT(deleteLater()));
}

void Backend::toggleSpeaker()
{
    m_callSpeaker = !m_callSpeaker;
    m_callAudio->setSpeaker(m_callSpeaker);
    emit callChanged();
}

void Backend::onHangupCallFinished()
{
    QNetworkReply *reply = qobject_cast<QNetworkReply *>(sender());
    if (reply) {
        reply->deleteLater();
    }
}

void Backend::pollEvents()
{
    if (m_shuttingDown || !m_daemonReady || m_polling) {
        return;
    }
    m_polling = true;
    QString path = QString("/events?since=%1&timeout=25").arg(m_sinceSeq);
    m_eventsReply = getRequest(path);
    connect(m_eventsReply, SIGNAL(finished()), this, SLOT(onEventsFinished()));
}

void Backend::onEventsFinished()
{
    QNetworkReply *reply = qobject_cast<QNetworkReply *>(sender());
    if (!reply) {
        return;
    }
    if (m_eventsReply == reply) {
        m_eventsReply = 0;
    }
    reply->deleteLater();
    m_polling = false;

    if (m_shuttingDown) {
        return;
    }

    QString err;
    QVariant v = parseJsonReply(reply, &err);
    if (!v.isValid() || v.type() != QVariant::Map) {
        QTimer::singleShot(1000, this, SLOT(pollEvents()));
        return;
    }

    const bool wasPrimed = m_eventsPrimed;
    m_eventsPrimed = true;
    const bool headlessActive = isHeadlessRunning();

    QVariantMap payload = v.toMap();
    qulonglong seq = payload.value("seq").toULongLong();
    if (seq > m_sinceSeq) {
        m_sinceSeq = seq;
    }

    QVariantList evts = payload.value("events").toList();
    for (int i = 0; i < evts.size(); ++i) {
        QVariantMap ev = evts.at(i).toMap();
        QString type = ev.value("type").toString();
        if (type == "status" && ev.contains("status")) {
            applyStatusMap(ev.value("status").toMap());
        } else if (type == "thread_update" && ev.contains("thread")) {
            upsertThreadMap(ev.value("thread").toMap());
        } else if (type == "message" && ev.contains("message")) {
            QVariantMap msg = ev.value("message").toMap();
            QString tid = QString::number(msg.value("thread_id").toLongLong());
            if (tid == m_activeThreadId) {
                if (!msg.value("is_self").toBool() && !m_activeThreadTypingText.isEmpty()) {
                    m_activeThreadTypingText.clear();
                    m_peerTypingTimer->stop();
                    emit activeThreadChanged();
                }
                appendOrPrependMessage(msg, true);
            }
            const bool shouldNotify = !msg.value("is_self").toBool()
                && (wasPrimed || !headlessActive)
                && ((m_appFullscreen && tid != m_activeThreadId) || (!m_appFullscreen && !headlessActive));
            if (shouldNotify) {
                postMessageNotification(tid, msg);
            }
            refreshThreads();
        } else if (type == "typing" && ev.contains("typing")) {
            QVariantMap tp = ev.value("typing").toMap();
            QString tid = QString::number(tp.value("thread_id").toLongLong());
            if (!m_activeThreadId.isEmpty() && tid == m_activeThreadId) {
                bool isTyping = tp.value("is_typing").toBool();
                if (isTyping) {
                    const QString sender = tp.value("sender_name").toString().trimmed();
                    const QString next = (!m_activeThreadCanCall && !sender.isEmpty())
                        ? (sender + " is typing...")
                        : QString("Typing...");
                    if (m_activeThreadTypingText != next) {
                        m_activeThreadTypingText = next;
                        emit activeThreadChanged();
                    }
                    m_peerTypingTimer->start();
                } else {
                    m_peerTypingTimer->stop();
                    if (!m_activeThreadTypingText.isEmpty()) {
                        m_activeThreadTypingText.clear();
                        emit activeThreadChanged();
                    }
                }
            }
        } else if (type == "call" && ev.contains("call")) {
            QVariantMap c = ev.value("call").toMap();
            QString st = c.value("state").toString();
            if (st == "ringing" || st == "calling" || st == "ringing_out") {
                m_callDurationTimer->stop();
                m_callSeconds = 0;
                m_callMinimized = false;
                m_callState = st;
                m_callCallerName = c.value("caller_name").toString();
                if (m_callCallerName.isEmpty()) {
                    m_callCallerName = c.value("caller_id").toString();
                }
                m_callCallerAvatarUrl = findThreadById(c.value("caller_id").toString()).value("avatar_url").toString();
                if (m_callCallerAvatarUrl.isEmpty() && !m_callCallerName.isEmpty()) {
                    for (int t = 0; t < m_allThreads.size(); ++t) {
                        QVariantMap th = m_allThreads.at(t).toMap();
                        if (th.value("name").toString() == m_callCallerName && !th.value("avatar_url").toString().isEmpty()) {
                            m_callCallerAvatarUrl = th.value("avatar_url").toString();
                            break;
                        }
                    }
                }
                m_callType = c.value("call_type").toString();
                if (m_callType.isEmpty()) {
                    m_callType = "voice";
                }
                emit callChanged();
                if (st == "ringing" && !m_appFullscreen && !headlessActive) {
                    showIncomingCallDialog(m_callCallerName, m_callType);
                }
            } else if (st == "connected") {
                dismissIncomingCallDialog();
                bool callUpgraded = false;
                if (c.value("call_type").toString() == "video" && m_callType != "video") {
                    m_callType = "video";
                    callUpgraded = true;
                }
                if (m_callState != "connected") {
                    m_callState = "connected";
                    m_callSeconds = 0;
                    m_callDurationTimer->start();
                    emit callChanged();
                    if (!m_callAudio->isRunning()) {
                        m_callAudio->startPlayback("127.0.0.1", 18080);
                    }
                    if (m_callType == "video" && !m_callVideo->isRunning()) {
                        m_callVideo->startVideo("127.0.0.1", 18080);
                    }
                } else if (callUpgraded) {
                    emit callChanged();
                    if (!m_callVideo->isRunning()) {
                        m_callVideo->startVideo("127.0.0.1", 18080);
                    }
                }
            } else if (st == "dismissed" || st == "ended") {
                dismissIncomingCallDialog();
                stopCallMedia();
                m_callDurationTimer->stop();
                m_callSeconds = 0;
                m_callMinimized = false;
                m_callMuted = false;
                m_callCameraEnabled = true;
                m_callSpeaker = false;
                m_callAudio->setMuted(false);
                m_callAudio->setSpeaker(false);
                m_callState.clear();
                m_callCallerName.clear();
                m_callCallerAvatarUrl.clear();
                m_callType.clear();
                emit callChanged();
            }
        }
    }

    QTimer::singleShot(50, this, SLOT(pollEvents()));
}

void Backend::upsertThreadMap(const QVariantMap &rawThread)
{
    QVariantMap norm = normalizeThread(rawThread);
    QString id = norm.value("id").toString();
    if (id.isEmpty()) {
        return;
    }
    bool found = false;
    for (int i = 0; i < m_allThreads.size(); ++i) {
        QVariantMap existing = m_allThreads.at(i).toMap();
        if (existing.value("id").toString() == id) {
            qint64 newTs = norm.value("last_activity_ms").toLongLong();
            qint64 oldTs = existing.value("last_activity_ms").toLongLong();
            if (i > 0 && newTs > oldTs) {
                m_allThreads.removeAt(i);
                m_allThreads.insert(0, norm);
            } else {
                m_allThreads.replace(i, norm);
            }
            found = true;
            break;
        }
    }
    if (!found) {
        m_allThreads.insert(0, norm);
    }
    if (m_hub) {
        m_hub->updateThreadTitle(id, norm.value("name").toString());
    }
    if (!m_activeThreadId.isEmpty() && id == m_activeThreadId) {
        const QString newName = norm.value("name").toString();
        const QString newUrl = norm.value("avatar_url").toString();
        const QString newInit = norm.value("initials").toString();
        const QString newBg = norm.value("avatar_bg").toString();
        bool activeChanged = false;
        if (!newName.isEmpty() && newName != m_activeThreadName) {
            m_activeThreadName = newName;
            activeChanged = true;
        }
        if (newUrl != m_activeThreadAvatarUrl) {
            m_activeThreadAvatarUrl = newUrl;
            activeChanged = true;
        }
        if (!newInit.isEmpty() && newInit != m_activeThreadInitials) {
            m_activeThreadInitials = newInit;
            activeChanged = true;
        }
        if (!newBg.isEmpty() && newBg != m_activeThreadAvatarBg) {
            m_activeThreadAvatarBg = newBg;
            activeChanged = true;
        }
        const bool newOnline = norm.value("online").toBool();
        if (newOnline != m_activeThreadOnline) {
            m_activeThreadOnline = newOnline;
            activeChanged = true;
        }
        const qint64 newLastActive = norm.value("last_active_ms").toLongLong();
        if (newLastActive > 0 && newLastActive != m_activeThreadLastActiveMs) {
            m_activeThreadLastActiveMs = newLastActive;
            activeChanged = true;
        }
        if (activeChanged) {
            emit activeThreadChanged();
        }
    }
    rebuildThreadsModel();
}

static QString formatDateHeader(const QDate &d)
{
    if (!d.isValid()) {
        return QString();
    }
    QDate today = QDate::currentDate();
    if (d == today) {
        return "Today";
    }
    if (d == today.addDays(-1)) {
        return "Yesterday";
    }
    if (d.year() == today.year()) {
        return d.toString("dd/MM");
    }
    return d.toString("dd/MM/yyyy");
}

bool Backend::insertOrUpdateRawMessage(const QVariantMap &rawMsg)
{
    QVariantMap norm = normalizeMessage(rawMsg);
    QString id = norm.value("id").toString();
    QString tid = norm.value("thread_id").toString();
    if (id.isEmpty() || tid != m_activeThreadId) {
        return false;
    }
    if (m_messageIds.contains(id)) {
        for (int i = 0; i < m_rawMessages.size(); ++i) {
            QVariantMap cur = m_rawMessages.at(i);
            if (cur.value("id").toString() == id) {
                bool changed = (!norm.value("image_url").toString().isEmpty() && cur.value("image_url").toString().isEmpty())
                    || (!norm.value("link_image_url").toString().isEmpty() && cur.value("link_image_url").toString().isEmpty())
                    || (!norm.value("file_path").toString().isEmpty() && cur.value("file_path").toString().isEmpty())
                    || (norm.value("kind").toString() != cur.value("kind").toString())
                    || (norm.value("link_url").toString() != cur.value("link_url").toString())
                    || (norm.value("link_title").toString() != cur.value("link_title").toString())
                    || (norm.value("link_desc").toString() != cur.value("link_desc").toString())
                    || (norm.value("file_name").toString() != cur.value("file_name").toString())
                    || (norm.value("reactionsText").toString() != cur.value("reactionsText").toString())
                    || (norm.value("poll_id").toString() != cur.value("poll_id").toString())
                    || (norm.value("poll_options") != cur.value("poll_options"))
                    || (norm.value("suggestions") != cur.value("suggestions"))
                    || (norm.value("sender_name").toString() != cur.value("sender_name").toString())
                    || (norm.value("text").toString() != cur.value("text").toString());
                if (changed) {
                    m_rawMessages.replace(i, norm);
                }
                return changed;
            }
        }
        return false;
    }
    m_messageIds.insert(id);
    qint64 newTs = norm.value("timestamp_ms").toLongLong();
    int insertIdx = m_rawMessages.size();
    for (int i = 0; i < m_rawMessages.size(); ++i) {
        qint64 curTs = m_rawMessages.at(i).value("timestamp_ms").toLongLong();
        if (newTs > curTs || (newTs == curTs && id > m_rawMessages.at(i).value("id").toString())) {
            insertIdx = i;
            break;
        }
    }
    m_rawMessages.insert(insertIdx, norm);
    return true;
}

void Backend::rebuildMessagesModel()
{
    static const int kVisibleSystemRun = 3;
    QVariantList rows;
    int n = m_rawMessages.size();
    for (int i = 0; i < n; ++i) {
        QVariantMap item = m_rawMessages.at(i);
        qint64 ts = item.value("timestamp_ms").toLongLong();
        QDate curDate = QDateTime::fromMSecsSinceEpoch(ts).date();
        QString sender = item.value("sender_id").toString();
        QString kind = item.value("kind").toString();

        if (kind == "system") {
            int runEnd = i;
            while (runEnd + 1 < n && m_rawMessages.at(runEnd + 1).value("kind").toString() == "system") {
                ++runEnd;
            }
            const int runLen = runEnd - i + 1;
            const QString runKey = item.value("id").toString();
            const bool collapsed = (runLen > kVisibleSystemRun && !runKey.isEmpty() && !m_expandedSystemRuns.contains(runKey));
            const int emitCount = collapsed ? kVisibleSystemRun : runLen;
            for (int k = 0; k < emitCount; ++k) {
                QVariantMap sysItem = m_rawMessages.at(i + k);
                sysItem.insert("row_type", "system");
                sysItem.insert("grouped_above", false);
                sysItem.insert("grouped_below", false);
                sysItem.insert("show_time", false);
                rows.append(sysItem);
            }
            if (collapsed) {
                QVariantMap toggleRow;
                toggleRow.insert("id", QString("sys-toggle-") + runKey);
                toggleRow.insert("row_type", "system_toggle");
                toggleRow.insert("run_key", runKey);
                toggleRow.insert("label", trKey("showAll") + " (" + QString::number(runLen - kVisibleSystemRun) + ")");
                rows.append(toggleRow);
            }
            const QDate endDate = QDateTime::fromMSecsSinceEpoch(m_rawMessages.at(runEnd).value("timestamp_ms").toLongLong()).date();
            bool needSysDateHeader = (runEnd == n - 1);
            if (!needSysDateHeader && runEnd + 1 < n) {
                qint64 olderTs = m_rawMessages.at(runEnd + 1).value("timestamp_ms").toLongLong();
                if (endDate != QDateTime::fromMSecsSinceEpoch(olderTs).date()) {
                    needSysDateHeader = true;
                }
            }
            if (needSysDateHeader && endDate.isValid()) {
                QVariantMap hdr;
                hdr.insert("row_type", "date");
                hdr.insert("date_label", formatDateHeader(endDate));
                rows.append(hdr);
            }
            i = runEnd;
            continue;
        }

        bool groupedAbove = false;
        if (i + 1 < n) {
            QVariantMap older = m_rawMessages.at(i + 1);
            qint64 olderTs = older.value("timestamp_ms").toLongLong();
            QDate olderDate = QDateTime::fromMSecsSinceEpoch(olderTs).date();
            const QString olderKind = older.value("kind").toString();
            if (curDate == olderDate
                && !sender.isEmpty() && sender == older.value("sender_id").toString()
                && (ts - olderTs) <= 180000
                && kind != "call" && kind != "system" && kind != "poll"
                && olderKind != "call" && olderKind != "system" && olderKind != "poll") {
                groupedAbove = true;
            }
        }

        bool groupedBelow = false;
        if (i - 1 >= 0) {
            QVariantMap newer = m_rawMessages.at(i - 1);
            qint64 newerTs = newer.value("timestamp_ms").toLongLong();
            QDate newerDate = QDateTime::fromMSecsSinceEpoch(newerTs).date();
            const QString newerKind = newer.value("kind").toString();
            if (curDate == newerDate
                && !sender.isEmpty() && sender == newer.value("sender_id").toString()
                && (newerTs - ts) <= 180000
                && kind != "call" && kind != "system" && kind != "poll"
                && newerKind != "call" && newerKind != "system" && newerKind != "poll") {
                groupedBelow = true;
            }
        }

        if (kind == "poll") {
            groupedAbove = false;
            groupedBelow = false;
            item.insert("row_type", "poll");
            item.insert("show_time", true);
        } else {
            item.insert("row_type", "msg");
            item.insert("show_time", !groupedBelow);
        }
        item.insert("grouped_above", groupedAbove);
        item.insert("grouped_below", groupedBelow);
        rows.append(item);

        bool needDateHeader = (i == n - 1);
        if (!needDateHeader && i + 1 < n) {
            qint64 olderTs = m_rawMessages.at(i + 1).value("timestamp_ms").toLongLong();
            if (curDate != QDateTime::fromMSecsSinceEpoch(olderTs).date()) {
                needDateHeader = true;
            }
        }
        if (needDateHeader && curDate.isValid()) {
            QVariantMap hdr;
            hdr.insert("row_type", "date");
            hdr.insert("date_label", formatDateHeader(curDate));
            rows.append(hdr);
        }
    }
    int oldSize = m_messagesModel->size();
    int newSize = rows.size();
    QString oldFirstId = (oldSize > 0) ? m_messagesModel->value(0).toMap().value("id").toString() : QString();
    QString newFirstId = (newSize > 0) ? rows.at(0).toMap().value("id").toString() : QString();

    // Update in place when the newest row is unchanged so BottomToTop ListView keeps its scroll offset on older-message loads.
    if (oldSize > 0 && newSize > 0 && !oldFirstId.isEmpty() && oldFirstId == newFirstId) {
        int common = qMin(oldSize, newSize);
        for (int i = 0; i < common; ++i) {
            if (m_messagesModel->value(i).toMap() != rows.at(i).toMap()) {
                m_messagesModel->replace(i, rows.at(i));
            }
        }
        if (newSize > oldSize) {
            m_messagesModel->append(rows.mid(oldSize));
        } else if (newSize < oldSize) {
            for (int i = oldSize - 1; i >= newSize; --i) {
                m_messagesModel->removeAt(i);
            }
        }
        return;
    }

    m_messagesModel->clear();
    m_messagesModel->append(rows);
}

void Backend::appendOrPrependMessage(const QVariantMap &rawMsg, bool)
{
    if (insertOrUpdateRawMessage(rawMsg)) {
        rebuildMessagesModel();
    }
}

static QString toFileUri(const QString &path)
{
    if (path.isEmpty()) {
        return QString();
    }
    if (path.startsWith("file://")) {
        return path;
    }
    return "file://" + path;
}

static QString threadInitials(const QString &name)
{
    QString s = name.trimmed();
    if (s.isEmpty()) {
        return "?";
    }
    return s.left(1).toUpper();
}

static QString threadColorHex(qint64 id)
{
    static const char *const kPalette[] = {
        "#0084FF", "#7646FF", "#00A884", "#FA3C4C", "#FF7E29", "#0099CC"
    };
    qint64 idx = (id < 0 ? -id : id) % 6;
    return QString::fromLatin1(kPalette[idx]);
}

QVariantMap Backend::normalizeThread(const QVariantMap &raw) const
{
    QVariantMap out;
    bool encrypted = raw.value("encrypted").toBool();
    QString name = raw.value("name").toString().trimmed();
    if (name.endsWith(" [E2EE]")) {
        name = name.left(name.length() - 7).trimmed();
    }
    qint64 rawId = raw.value("id").toLongLong();
    qint64 ts = raw.value("last_activity_ms").toLongLong();
    int unread = raw.value("unread_count").toInt();
    out.insert("id", QString::number(rawId));
    out.insert("name", name);
    out.insert("initials", threadInitials(name));
    out.insert("avatar_bg", threadColorHex(rawId));
    out.insert("snippet", raw.value("snippet").toString());
    out.insert("unread_count", unread);
    out.insert("unread_label", unread > 99 ? QString("99+") : (unread > 0 ? QString::number(unread) : QString()));
    qint64 tt = raw.value("thread_type").toLongLong();
    bool oneToOne = (tt == 0 || tt == 1 || tt == 7 || tt == 10 || tt == 13 || tt == 15);
    out.insert("encrypted", encrypted);
    out.insert("online", raw.value("online").toBool());
    out.insert("last_active_ms", raw.value("last_active_ms").toLongLong());
    out.insert("is_one_to_one", oneToOne);
    out.insert("avatar_url", toFileUri(raw.value("avatar_path").toString()));
    out.insert("last_activity_ms", ts);
    out.insert("timeLabel", formatTimestamp(ts, true));
    return out;
}

static bool isPollAdminText(const QString &text)
{
    const QString lower = text.trimmed().toLower();
    if (lower.isEmpty() || lower.startsWith("[poll]")) {
        return false;
    }
    return lower.contains(" voted for ")
        || lower.contains(" removed their vote")
        || lower.contains(" created a poll")
        || lower.contains(" added an option")
        || lower.contains(QString::fromUtf8(" bình chọn"))
        || lower.contains(QString::fromUtf8(" bỏ phiếu"))
        || lower.contains(QString::fromUtf8(" tạo cuộc thăm dò"));
}

static QString formatReactions(const QVariantMap &reactionsMap)
{
    if (reactionsMap.isEmpty()) {
        return QString();
    }
    QStringList order;
    QMap<QString, int> counts;
    for (QVariantMap::const_iterator it = reactionsMap.constBegin(); it != reactionsMap.constEnd(); ++it) {
        QString emoji = it.value().toString();
        if (emoji.isEmpty()) {
            continue;
        }
        if (!counts.contains(emoji)) {
            order.append(emoji);
            counts.insert(emoji, 1);
        } else {
            counts[emoji] = counts[emoji] + 1;
        }
    }
    QStringList parts;
    for (int i = 0; i < order.size(); ++i) {
        QString emoji = order.at(i);
        int cnt = counts.value(emoji);
        if (cnt > 1) {
            parts.append(emoji + " " + QString::number(cnt));
        } else {
            parts.append(emoji);
        }
    }
    return parts.join("  ");
}

static QString formatFileSize(qint64 bytes)
{
    if (bytes <= 0) {
        return QString();
    }
    if (bytes < 1024) {
        return QString::number(bytes) + " B";
    }
    if (bytes < 1024 * 1024) {
        return QString::number((bytes + 512) / 1024) + " KB";
    }
    return QString::number(static_cast<double>(bytes) / (1024.0 * 1024.0), 'f', 1) + " MB";
}

static bool readImageDimensions(const QString &filePath, int *wOut, int *hOut)
{
    QString local = filePath.trimmed();
    if (local.startsWith("file://")) {
        local = local.mid(7);
    }
    if (local.isEmpty()) {
        return false;
    }
    QFile f(local);
    if (!f.open(QIODevice::ReadOnly)) {
        return false;
    }
    const QByteArray buf = f.read(65536);
    const int len = buf.size();
    const unsigned char *b = reinterpret_cast<const unsigned char *>(buf.constData());

    // PNG: 8-byte signature + IHDR width/height at offsets 16..23
    if (len >= 24 && b[0] == 0x89 && b[1] == 'P' && b[2] == 'N' && b[3] == 'G') {
        int w = (b[16] << 24) | (b[17] << 16) | (b[18] << 8) | b[19];
        int h = (b[20] << 24) | (b[21] << 16) | (b[22] << 8) | b[23];
        if (w > 0 && h > 0) {
            *wOut = w;
            *hOut = h;
            return true;
        }
        return false;
    }

    // GIF: GIF87a / GIF89a little-endian uint16 at offsets 6..9
    if (len >= 10 && b[0] == 'G' && b[1] == 'I' && b[2] == 'F' && b[3] == '8') {
        int w = b[6] | (b[7] << 8);
        int h = b[8] | (b[9] << 8);
        if (w > 0 && h > 0) {
            *wOut = w;
            *hOut = h;
            return true;
        }
        return false;
    }

    // JPEG: scan markers for EXIF Orientation (APP1) and SOF0..SOF15 frame size
    if (len >= 4 && b[0] == 0xFF && b[1] == 0xD8) {
        int pos = 2;
        bool swapWH = false;
        while (pos + 1 < len) {
            while (pos < len && b[pos] == 0xFF) {
                ++pos;
            }
            if (pos >= len) {
                break;
            }
            const unsigned char marker = b[pos++];
            if (marker == 0xD9 || marker == 0xDA) {
                break;
            }
            if (marker == 0x00 || marker == 0x01 || (marker >= 0xD0 && marker <= 0xD8)) {
                continue;
            }
            if (pos + 1 >= len) {
                break;
            }
            const int segLen = (b[pos] << 8) | b[pos + 1];
            if (segLen < 2 || pos + segLen > len) {
                break;
            }
            if (marker == 0xE1 && segLen >= 16
                && b[pos + 2] == 'E' && b[pos + 3] == 'x' && b[pos + 4] == 'i'
                && b[pos + 5] == 'f' && b[pos + 6] == 0 && b[pos + 7] == 0) {
                const int tiff = pos + 8;
                const bool little = (b[tiff] == 'I' && b[tiff + 1] == 'I');
                const bool big = (b[tiff] == 'M' && b[tiff + 1] == 'M');
                if ((little || big) && tiff + 8 <= pos + segLen) {
                    const unsigned int ifdOff = little
                        ? (b[tiff + 4] | (b[tiff + 5] << 8) | (b[tiff + 6] << 16) | (b[tiff + 7] << 24))
                        : ((b[tiff + 4] << 24) | (b[tiff + 5] << 16) | (b[tiff + 6] << 8) | b[tiff + 7]);
                    const int ifd = tiff + static_cast<int>(ifdOff);
                    if (ifd >= tiff && ifd + 2 <= pos + segLen) {
                        const int entries = little ? (b[ifd] | (b[ifd + 1] << 8)) : ((b[ifd] << 8) | b[ifd + 1]);
                        for (int i = 0; i < entries; ++i) {
                            const int e = ifd + 2 + i * 12;
                            if (e + 12 > pos + segLen) {
                                break;
                            }
                            const int tag = little ? (b[e] | (b[e + 1] << 8)) : ((b[e] << 8) | b[e + 1]);
                            if (tag == 0x0112) {
                                const int orient = little ? (b[e + 8] | (b[e + 9] << 8)) : ((b[e + 8] << 8) | b[e + 9]);
                                if (orient >= 5 && orient <= 8) {
                                    swapWH = true;
                                }
                                break;
                            }
                        }
                    }
                }
            }
            const bool isSof = (marker >= 0xC0 && marker <= 0xC3)
                || (marker >= 0xC5 && marker <= 0xC7)
                || (marker >= 0xC9 && marker <= 0xCB)
                || (marker >= 0xCD && marker <= 0xCF);
            if (isSof && segLen >= 7) {
                int h = (b[pos + 3] << 8) | b[pos + 4];
                int w = (b[pos + 5] << 8) | b[pos + 6];
                if (w > 0 && h > 0) {
                    if (swapWH) {
                        *wOut = h;
                        *hOut = w;
                    } else {
                        *wOut = w;
                        *hOut = h;
                    }
                    return true;
                }
                return false;
            }
            pos += segLen;
        }
    }
    return false;
}

QVariantMap Backend::normalizeMessage(const QVariantMap &raw) const
{
    QVariantMap out;
    qint64 ts = raw.value("timestamp_ms").toLongLong();
    qint64 fileSize = raw.value("file_size").toLongLong();
    const QString imgPath = raw.value("image_path").toString();
    int imgW = 0;
    int imgH = 0;
    if (!imgPath.isEmpty()) {
        readImageDimensions(imgPath, &imgW, &imgH);
    }
    const QString textVal = raw.value("text").toString();
    QString kindVal = raw.value("kind").toString();
    if (kindVal.isEmpty() && isPollAdminText(textVal)) {
        kindVal = QString("system");
    }
    const QString replyVal = raw.value("reply_to_text").toString();
    const QString linkUrl = raw.value("link_url").toString();
    const QString linkTitle = raw.value("link_title").toString();
    const QString fileNameVal = raw.value("file_name").toString();
    const QString fileMimeVal = raw.value("file_mime").toString();
    const QString filePathVal = raw.value("file_path").toString();
    const QString lowerName = fileNameVal.toLower();
    const QString lowerPath = filePathVal.toLower();
    const bool isVideo = fileMimeVal.startsWith("video/", Qt::CaseInsensitive)
        || lowerName.endsWith(".mp4") || lowerName.endsWith(".mov")
        || lowerName.endsWith(".m4v") || lowerName.endsWith(".3gp")
        || lowerName.endsWith(".webm") || lowerName.endsWith(".mkv")
        || lowerPath.endsWith(".mp4") || lowerPath.endsWith(".mov")
        || lowerPath.endsWith(".m4v") || lowerPath.endsWith(".3gp")
        || lowerPath.endsWith(".webm") || lowerPath.endsWith(".mkv");
    const bool photoOnly = !imgPath.isEmpty()
        && !isVideo
        && textVal.trimmed().isEmpty()
        && replyVal.isEmpty()
        && linkUrl.isEmpty()
        && linkTitle.isEmpty()
        && raw.value("suggestions").toList().isEmpty()
        && kindVal != "call"
        && kindVal != "file"
        && kindVal != "poll"
        && kindVal != "system";

    const qint64 pollIdVal = raw.value("poll_id").toLongLong();
    QVariantList pollOptions;
    QStringList pollOptLines;
    const QVariantList rawOpts = raw.value("poll_options").toList();
    for (int i = 0; i < rawOpts.size(); ++i) {
        const QVariantMap opt = rawOpts.at(i).toMap();
        const qint64 optId = opt.value("id").toLongLong();
        const QString optText = opt.value("text").toString().trimmed();
        const int optVotes = opt.value("votes").toInt();
        const bool optSelected = opt.value("selected").toBool();
        if (optId <= 0 || optText.isEmpty()) {
            continue;
        }
        QVariantMap normOpt;
        normOpt.insert("id", QString::number(optId));
        normOpt.insert("text", optText);
        normOpt.insert("votes", optVotes);
        normOpt.insert("selected", optSelected);
        pollOptions.append(normOpt);

        QString line = (optSelected ? QString::fromUtf8("✓ ") : QString::fromUtf8("• ")) + optText;
        if (optVotes > 0) {
            line += " (" + QString::number(optVotes) + ")";
        }
        pollOptLines.append(line);
    }

    out.insert("id", raw.value("id").toString());
    out.insert("thread_id", QString::number(raw.value("thread_id").toLongLong()));
    out.insert("sender_id", QString::number(raw.value("sender_id").toLongLong()));
    out.insert("sender_name", raw.value("sender_name").toString());
    out.insert("text", textVal);
    out.insert("kind", kindVal);
    out.insert("call_type", raw.value("call_type").toString());
    out.insert("call_missed", raw.value("call_missed").toBool());
    out.insert("poll_id", pollIdVal > 0 ? QString::number(pollIdVal) : QString());
    out.insert("poll_question", raw.value("poll_question").toString());
    out.insert("poll_options", pollOptions);
    out.insert("poll_options_summary", pollOptLines.join("\n"));
    out.insert("file_name", fileNameVal);
    out.insert("file_size", fileSize);
    out.insert("file_size_label", formatFileSize(fileSize));
    out.insert("file_mime", fileMimeVal);
    out.insert("file_path", filePathVal);
    out.insert("is_video", isVideo);
    out.insert("image_url", toFileUri(imgPath));
    out.insert("image_w", imgW);
    out.insert("image_h", imgH);
    out.insert("photo_only", photoOnly);
    out.insert("link_url", linkUrl);
    out.insert("link_title", linkTitle);
    out.insert("link_desc", raw.value("link_desc").toString());
    out.insert("link_image_url", toFileUri(raw.value("link_image_path").toString()));
    out.insert("reply_to_id", raw.value("reply_to_id").toString());
    out.insert("reply_to_sender", raw.value("reply_to_sender").toString());
    out.insert("reply_to_text", replyVal);
    out.insert("suggestions", raw.value("suggestions").toList());
    out.insert("reactionsText", formatReactions(raw.value("reactions").toMap()));
    out.insert("is_self", raw.value("is_self").toBool());
    out.insert("timestamp_ms", ts);
    out.insert("timeLabel", formatTimestamp(ts, false));
    return out;
}

void Backend::openUrl(const QString &url)
{
    QString trimmed = url.trimmed();
    if (trimmed.isEmpty()) {
        return;
    }
    QUrl target = QUrl::fromUserInput(trimmed);
    if (!target.isValid() || (target.scheme() != "http" && target.scheme() != "https")) {
        emit toast(trKey("toastInvalidLink"));
        return;
    }
    bb::system::InvokeRequest req;
    req.setTarget("sys.browser");
    req.setAction("bb.action.OPEN");
    req.setUri(target);
    m_invoke->invoke(req);
}

void Backend::openFile(const QString &path, const QString &fileName, const QString &mimeType)
{
    QString localPath = path.trimmed();
    if (localPath.startsWith("file://")) {
        localPath = localPath.mid(7);
    }
    if (localPath.isEmpty()) {
        emit toast(trKey("toastFileNotDownloaded"));
        return;
    }
    QFileInfo srcInfo(localPath);
    if (!srcInfo.exists() || !srcInfo.isFile()) {
        emit toast(trKey("toastFileNotFound"));
        return;
    }

    QByteArray header;
    {
        QFile f(localPath);
        if (f.open(QIODevice::ReadOnly)) {
            header = f.read(16);
            f.close();
        }
    }

    QString cleanMime = mimeType.section(';', 0, 0).trimmed().toLower();
    if (cleanMime.isEmpty() && header.size() >= 8 && header.mid(4, 4) == "ftyp") {
        cleanMime = "video/mp4";
    }

    QString safeName = QFileInfo(fileName.trimmed()).fileName();
    for (int i = 0; i < safeName.size(); ++i) {
        const QChar c = safeName.at(i);
        if (c == ':' || c == '*' || c == '?' || c == '"' || c == '<' || c == '>' || c == '|') {
            safeName[i] = '_';
        }
    }
    if (safeName.isEmpty() || safeName == "." || safeName == "..") {
        safeName = srcInfo.fileName();
    }

    QString inferredExt;
    if (cleanMime == "video/mp4") inferredExt = "mp4";
    else if (cleanMime == "video/quicktime") inferredExt = "mov";
    else if (cleanMime == "video/webm") inferredExt = "webm";
    else if (cleanMime == "video/3gpp") inferredExt = "3gp";
    else if (cleanMime == "audio/mp4" || cleanMime == "audio/x-m4a" || cleanMime == "audio/m4a") inferredExt = "m4a";
    else if (cleanMime == "audio/mpeg") inferredExt = "mp3";
    else if (cleanMime == "audio/ogg" || cleanMime == "application/ogg") inferredExt = "ogg";
    else if (cleanMime == "application/pdf") inferredExt = "pdf";

    QString curSuffix = QFileInfo(safeName).suffix().trimmed().toLower();
    if (curSuffix.isEmpty() || curSuffix == "bin") {
        QString useExt = !inferredExt.isEmpty() ? inferredExt : srcInfo.suffix().trimmed().toLower();
        if (!useExt.isEmpty() && useExt != "bin") {
            if (curSuffix == "bin" && safeName.endsWith(".bin", Qt::CaseInsensitive)) {
                safeName = safeName.left(safeName.length() - 4);
            }
            safeName += "." + useExt;
        }
    }

    QString invokePath = localPath;
    QString sharedDir = "/accounts/1000/shared/downloads/MessengerX";
    if (QDir().mkpath(sharedDir)) {
        ::chmod(sharedDir.toUtf8().constData(), 0755);
        QString destPath = sharedDir + "/" + safeName;
        QFileInfo destInfo(destPath);
        if (!destInfo.exists() || destInfo.size() != srcInfo.size()) {
            QFile::remove(destPath);
            if (QFile::copy(localPath, destPath)) {
                invokePath = destPath;
            }
        } else {
            invokePath = destPath;
        }
        if (invokePath == destPath) {
            ::chmod(destPath.toUtf8().constData(), 0644);
            QFile::setPermissions(destPath, QFile::ReadOwner | QFile::WriteOwner | QFile::ReadGroup | QFile::ReadOther);
        }
    }

    qWarning() << "[openFile] size=" << srcInfo.size()
               << "mime=" << cleanMime
               << "path=" << invokePath
               << "hdr=" << QString::fromLatin1(header.left(12).toHex());

    bb::system::InvokeRequest req;
    req.setAction(cleanMime.startsWith("video/") ? "bb.action.VIEW" : "bb.action.OPEN");
    if (!cleanMime.isEmpty()) {
        req.setMimeType(cleanMime);
    }
    req.setUri(QUrl::fromLocalFile(invokePath));
    if (invokePath == localPath) {
        req.setFileTransferMode(bb::system::FileTransferMode::CopyReadOnly);
    }
    m_invoke->invoke(req);
}

void Backend::saveImage(const QString &path)
{
    QString localPath = path.trimmed();
    if (localPath.startsWith("file://")) {
        localPath = localPath.mid(7);
    }
    if (localPath.isEmpty()) {
        emit toast(trKey("toastFileNotDownloaded"));
        return;
    }
    QFileInfo srcInfo(localPath);
    if (!srcInfo.exists() || !srcInfo.isFile()) {
        emit toast(trKey("toastFileNotFound"));
        return;
    }

    QString targetDir = "/accounts/1000/shared/photos/MessengerX";
    if (!QDir().mkpath(targetDir)) {
        targetDir = "/accounts/1000/shared/downloads/MessengerX";
        if (!QDir().mkpath(targetDir)) {
            emit toast(trKey("toastPhotoSaveFailed"));
            return;
        }
    }
    ::chmod(targetDir.toUtf8().constData(), 0755);

    QString ext = srcInfo.suffix().trimmed().toLower();
    if (ext.isEmpty()) {
        ext = "jpg";
    }
    QString stamp = QDateTime::currentDateTime().toString("yyyyMMdd_HHmmss");
    QString baseName = "MessengerX_" + stamp;
    QString destPath = targetDir + "/" + baseName + "." + ext;
    int idx = 1;
    while (QFile::exists(destPath)) {
        destPath = targetDir + "/" + baseName + "_" + QString::number(idx++) + "." + ext;
    }

    if (!QFile::copy(localPath, destPath)) {
        emit toast(trKey("toastPhotoSaveFailed"));
        return;
    }
    ::chmod(destPath.toUtf8().constData(), 0644);
    emit toast(trKey("toastPhotoSaved"));
}

void Backend::copyText(const QString &text)
{
    if (text.isEmpty()) {
        return;
    }
    bb::system::Clipboard clipboard;
    clipboard.clear();
    clipboard.insert("text/plain", text.toUtf8());
    emit toast(trKey("toastCopied"));
}

static QString notifKeyForThread(const QString &threadId)
{
    QString key = "msg_";
    for (int i = 0; i < threadId.length(); ++i) {
        QChar ch = threadId.at(i);
        if (ch.isLetterOrNumber() || ch == QLatin1Char('_')) {
            key.append(ch);
        } else {
            key.append(QLatin1Char('_'));
        }
    }
    return key;
}

QVariantMap Backend::findThreadById(const QString &threadId) const
{
    for (int i = 0; i < m_allThreads.size(); ++i) {
        QVariantMap t = m_allThreads.at(i).toMap();
        if (t.value("id").toString() == threadId) {
            return t;
        }
    }
    return QVariantMap();
}

void Backend::postMessageNotification(const QString &threadId, const QVariantMap &msg)
{
    if (threadId.isEmpty() || m_mutedThreads.contains(threadId)) {
        return;
    }
    QVariantMap thread = findThreadById(threadId);
    QString title = thread.value("name").toString().trimmed();
    QString sender = msg.value("sender_name").toString().trimmed();
    if (HubIntegration::isPlaceholderTitle(title)) {
        title.clear();
    }
    if (HubIntegration::isPlaceholderTitle(sender)) {
        sender.clear();
    }
    if (title.isEmpty()) {
        title = sender.isEmpty() ? QString("MessengerX") : sender;
    } else if (!thread.value("is_one_to_one", true).toBool() && !sender.isEmpty()) {
        title = sender + " in " + title;
    }

    QString body = msg.value("text").toString().trimmed();
    if (body.isEmpty()) {
        QString kind = msg.value("kind").toString();
        if (kind == "image") {
            body = "[Photo]";
        } else if (kind == "audio") {
            body = "[Voice message]";
        } else if (kind == "file") {
            body = "[File]";
        } else {
            body = "New message";
        }
    }

    const qint64 ts = msg.value("timestamp_ms").toLongLong();
    if (m_hub && m_hub->upsertThreadItem(threadId, title, body, ts, true)) {
        return;
    }

    bb::system::InvokeRequest req;
    req.setTarget("com.NhatLee.MessengerX");
    req.setAction("bb.action.OPEN");
    req.setMimeType("text/plain");
    req.setData(threadId.toUtf8());

    bb::platform::Notification notif(notifKeyForThread(threadId));
    notif.setTitle(title);
    notif.setBody(body);
    notif.setInvokeRequest(req);
    notif.notify();
}

void Backend::clearThreadNotification(const QString &threadId)
{
    if (threadId.isEmpty()) {
        return;
    }
    if (m_hub) {
        m_hub->markThreadRead(threadId);
    }
    const QString key = notifKeyForThread(threadId);
    bb::platform::Notification::clearEffects(key);
    bb::platform::Notification::deleteFromInbox(key);
}

void Backend::dismissIncomingCallDialog()
{
    if (!m_callNotifDialog) {
        m_callNotifAcceptBtn = 0;
        m_callNotifDeclineBtn = 0;
        return;
    }
    bb::platform::NotificationDialog *dlg = m_callNotifDialog;
    m_callNotifDialog = 0;
    m_callNotifAcceptBtn = 0;
    m_callNotifDeclineBtn = 0;
    dlg->disconnect(this);
    dlg->cancel();
    dlg->deleteLater();
}

void Backend::showIncomingCallDialog(const QString &callerName, const QString &callType)
{
    dismissIncomingCallDialog();
    m_callNotifDialog = new bb::platform::NotificationDialog(this);
    m_callNotifDialog->setTitle(callType == "video"
        ? QString("Incoming video call \u2014 MessengerX")
        : QString("Incoming voice call \u2014 MessengerX"));
    m_callNotifDialog->setBody(callerName.trimmed().isEmpty() ? QString("Messenger call") : callerName.trimmed());
    m_callNotifDialog->setRepeat(true);

    m_callNotifAcceptBtn = new bb::system::SystemUiButton("Answer");
    m_callNotifDeclineBtn = new bb::system::SystemUiButton("Decline");

    bb::system::InvokeRequest acceptReq;
    acceptReq.setTarget("com.NhatLee.MessengerX");
    acceptReq.setAction("bb.action.OPEN");
    acceptReq.setMimeType("text/plain");
    acceptReq.setData(QByteArray("call_accept"));

    m_callNotifDialog->appendButton(m_callNotifAcceptBtn, acceptReq);
    m_callNotifDialog->appendButton(m_callNotifDeclineBtn);

    connect(m_callNotifDialog, SIGNAL(finished(bb::platform::NotificationResult::Type)),
            this, SLOT(onIncomingCallDialogFinished(bb::platform::NotificationResult::Type)));
    m_callNotifDialog->show();
}

void Backend::onIncomingCallDialogFinished(bb::platform::NotificationResult::Type result)
{
    if (!m_callNotifDialog) {
        return;
    }
    bb::system::SystemUiButton *sel = m_callNotifDialog->buttonSelection();
    bool wasAccept = (m_callNotifAcceptBtn && sel == m_callNotifAcceptBtn);
    bool wasDecline = (m_callNotifDeclineBtn && sel == m_callNotifDeclineBtn);
    dismissIncomingCallDialog();

    if (result == bb::platform::NotificationResult::Error) {
        return;
    }
    if (wasDecline && m_callState == "ringing") {
        hangupCall();
        return;
    }
    if (wasAccept && m_callState == "ringing") {
        acceptCall();
    }
}

void Backend::acquireUiForegroundLock()
{
    if (m_uiFgLockFd >= 0) {
        return;
    }
    const QByteArray path = (QDir::homePath() + "/ui_fg.lock").toLocal8Bit();
    int fd = ::open(path.constData(), O_RDWR | O_CREAT, 0600);
    if (fd < 0) {
        return;
    }
    struct flock fl;
    std::memset(&fl, 0, sizeof(fl));
    fl.l_type = F_WRLCK;
    fl.l_whence = SEEK_SET;
    fl.l_start = 0;
    fl.l_len = 0;
    if (::fcntl(fd, F_SETLK, &fl) == -1) {
        ::close(fd);
        return;
    }
    m_uiFgLockFd = fd;
}

void Backend::releaseUiForegroundLock()
{
    if (m_uiFgLockFd >= 0) {
        ::close(m_uiFgLockFd);
        m_uiFgLockFd = -1;
    }
}

bool Backend::isHeadlessRunning() const
{
    const QByteArray path = (QDir::homePath() + "/headless.lock").toLocal8Bit();
    int fd = ::open(path.constData(), O_RDONLY);
    if (fd < 0) {
        return false;
    }
    struct flock fl;
    std::memset(&fl, 0, sizeof(fl));
    fl.l_type = F_WRLCK;
    fl.l_whence = SEEK_SET;
    fl.l_start = 0;
    fl.l_len = 0;
    bool locked = false;
    if (::fcntl(fd, F_GETLK, &fl) == 0 && fl.l_type != F_UNLCK) {
        locked = true;
    }
    ::close(fd);
    return locked;
}

void Backend::invokeHeadlessStart()
{
    if (isHeadlessRunning()) {
        return;
    }
    if (m_daemon && m_daemon->state() != QProcess::NotRunning) {
        return;
    }
    bb::system::InvokeRequest req;
    req.setTarget("com.NhatLee.MessengerX.service");
    req.setAction("com.NhatLee.MessengerX.service.START");
    req.setMimeType("*");
    req.setUri(QUrl("data://local"));
    bb::system::InvokeTargetReply *reply = m_invoke->invoke(req);
    if (reply) {
        connect(reply, SIGNAL(finished()), this, SLOT(onHeadlessInvokeFinished()));
    }
}

void Backend::onHeadlessInvokeFinished()
{
    bb::system::InvokeTargetReply *reply = qobject_cast<bb::system::InvokeTargetReply *>(sender());
    if (!reply) {
        return;
    }
    if (reply->error() != bb::system::InvokeReplyError::None) {
        qWarning() << "[Headless] invoke error=" << reply->error();
    } else {
        qDebug() << "[Headless] invoke START succeeded";
    }
    reply->deleteLater();
}

void Backend::onAppFullscreen()
{
    m_appFullscreen = true;
    acquireUiForegroundLock();
    dismissIncomingCallDialog();
    if (!m_daemonReady && !isHeadlessRunning()) {
        invokeHeadlessStart();
    }
    if (!m_activeThreadId.isEmpty()) {
        clearThreadNotification(m_activeThreadId);
    }
}

void Backend::onAppBackgrounded()
{
    m_appFullscreen = false;
    releaseUiForegroundLock();
}

void Backend::tryOpenPendingThread()
{
    if (m_pendingOpenThreadId.isEmpty() || !m_loggedIn || m_allThreads.isEmpty()) {
        return;
    }
    const QString tid = m_pendingOpenThreadId;
    m_pendingOpenThreadId.clear();
    QVariantMap thread = findThreadById(tid);
    const QString name = thread.value("name").toString().isEmpty() ? QString("Chat") : thread.value("name").toString();
    const bool enc = thread.value("encrypted").toBool();
    clearThreadNotification(tid);
    emit openThreadRequested(tid, name, enc);
}

static QString extractThreadIdFromInvoke(const bb::system::InvokeRequest &req)
{
    const QString raw = QString::fromUtf8(req.data()).trimmed();
    if (raw.startsWith(QLatin1Char('{'))) {
        JsonDataAccess jda;
        const QVariantMap root = jda.loadFromBuffer(req.data()).toMap();
        const QVariantMap attrs = root.value("attributes").toMap();
        QString tid = attrs.value("sourceId").toString().trimmed();
        if (tid.isEmpty()) {
            tid = attrs.value("messageid").toString().trimmed();
        }
        return tid;
    }
    return raw;
}

void Backend::onInvoked(const bb::system::InvokeRequest &req)
{
    const QString action = req.action();
    if (action == QLatin1String(HubIntegration::ACTION_MARK_READ)) {
        const QString tid = extractThreadIdFromInvoke(req);
        if (!tid.isEmpty()) {
            clearThreadNotification(tid);
            if (m_loggedIn) {
                QNetworkReply *readReply = postJson("/threads/" + tid + "/read", QVariantMap());
                connect(readReply, SIGNAL(finished()), readReply, SLOT(deleteLater()));
            }
        }
        return;
    }
    if (action == QLatin1String(HubIntegration::ACTION_MARK_UNREAD)) {
        const QString tid = extractThreadIdFromInvoke(req);
        if (!tid.isEmpty() && m_hub) {
            m_hub->markThreadUnread(tid);
        }
        return;
    }
    if (action == QLatin1String(HubIntegration::ACTION_DELETE)) {
        const QString tid = extractThreadIdFromInvoke(req);
        if (!tid.isEmpty() && m_hub) {
            m_hub->removeThreadItem(tid);
        }
        return;
    }
    if (action == "bb.action.OPEN" || action == "bb.action.VIEW") {
        const QString tid = extractThreadIdFromInvoke(req);
        if (tid == QLatin1String("call_accept")) {
            if (m_daemonReady) {
                if (m_callState.isEmpty() || m_callState == "ringing") {
                    acceptCall();
                }
            } else {
                m_pendingCallAccept = true;
            }
            return;
        }
        if (tid.isEmpty()) {
            return;
        }
        if (m_loggedIn && !m_allThreads.isEmpty()) {
            QVariantMap thread = findThreadById(tid);
            const QString name = thread.value("name").toString().isEmpty() ? QString("Chat") : thread.value("name").toString();
            const bool enc = thread.value("encrypted").toBool();
            clearThreadNotification(tid);
            emit openThreadRequested(tid, name, enc);
        } else {
            m_pendingOpenThreadId = tid;
        }
        return;
    }
    if (action == "bb.action.SHARE") {
        QString path;
        QString text;
        if (req.mimeType().startsWith("filelist/")) {
            JsonDataAccess jda;
            const QVariantList list = jda.loadFromBuffer(req.data()).toList();
            for (int i = 0; i < list.size(); ++i) {
                const QString uri = list.at(i).toMap().value("uri").toString();
                if (uri.startsWith("file://")) {
                    path = QUrl::fromPercentEncoding(uri.mid(7).toUtf8());
                    break;
                }
            }
        } else if (req.uri().scheme() == "file") {
            path = req.uri().toLocalFile();
        } else {
            text = QString::fromUtf8(req.data()).trimmed();
            if (text.isEmpty() && req.uri().isValid()) {
                text = req.uri().toString().trimmed();
            }
        }

        if (path.isEmpty() && text.isEmpty()) {
            return;
        }
        m_pendingSharePath = path;
        m_pendingShareText = text;
        if (!path.isEmpty()) {
            m_pendingShareLabel = QFileInfo(path).fileName();
            if (m_pendingShareLabel.isEmpty()) {
                m_pendingShareLabel = path;
            }
        } else {
            m_pendingShareLabel = text.length() > 48 ? (text.left(48) + "...") : text;
        }
        emit shareChanged();
    }
}

void Backend::clearPendingShare()
{
    if (m_pendingSharePath.isEmpty() && m_pendingShareText.isEmpty() && m_pendingShareLabel.isEmpty()) {
        return;
    }
    m_pendingSharePath.clear();
    m_pendingShareText.clear();
    m_pendingShareLabel.clear();
    emit shareChanged();
}

void Backend::sendPendingShareToActiveThread()
{
    if (m_activeThreadId.isEmpty()) {
        return;
    }
    const QString path = m_pendingSharePath;
    const QString text = m_pendingShareText;
    clearPendingShare();
    if (!path.isEmpty()) {
        sendMedia(path);
    } else if (!text.isEmpty()) {
        sendMessage(text);
    }
}

void Backend::startVoiceRecord()
{
    if (m_activeThreadId.isEmpty() || !m_connected || m_voiceRecording) {
        return;
    }
    if (!m_callState.isEmpty()) {
        emit toast(trKey("toastFinishCallFirst"));
        return;
    }
    m_voiceFilePath = QDir::tempPath() + "/m10_voice_" + QString::number(QDateTime::currentMSecsSinceEpoch()) + ".ogg";
    m_voiceSeconds = 0;
    m_voiceRecording = true;
    m_voiceRecorder->startRecording(m_voiceFilePath);
    m_voiceTimer->start();
    emit voiceChanged();
}

void Backend::stopAndSendVoice()
{
    if (!m_voiceRecording) {
        return;
    }
    m_voiceRecording = false;
    m_voiceTimer->stop();
    m_voiceRecorder->stopRecording();
    emit voiceChanged();

    const QString recErr = m_voiceRecorder->lastError();
    const int durMs = m_voiceRecorder->durationMs();
    const QString path = m_voiceFilePath;
    m_voiceFilePath.clear();

    if (!recErr.isEmpty()) {
        if (!path.isEmpty()) {
            QFile::remove(path);
        }
        emit toast(recErr);
        return;
    }
    QFileInfo fi(path);
    if (durMs < 300 || !fi.exists() || fi.size() <= 0) {
        if (!path.isEmpty()) {
            QFile::remove(path);
        }
        emit toast(trKey("toastVoiceTooShort"));
        return;
    }
    if (m_activeThreadId.isEmpty()) {
        QFile::remove(path);
        return;
    }

    m_voiceLastSentPath = path;
    setBusy(true);
    m_chatError.clear();
    emit activeThreadChanged();
    QVariantMap body;
    body.insert("path", path);
    body.insert("is_voice", true);
    body.insert("duration_ms", durMs);
    QNetworkReply *reply = postJson("/threads/" + m_activeThreadId + "/send-media", body);
    connect(reply, SIGNAL(finished()), this, SLOT(onSendMediaFinished()));
}

void Backend::cancelVoiceRecord()
{
    if (!m_voiceRecording && m_voiceFilePath.isEmpty()) {
        return;
    }
    m_voiceRecording = false;
    m_voiceTimer->stop();
    if (m_voiceRecorder) {
        m_voiceRecorder->stopRecording();
    }
    if (!m_voiceFilePath.isEmpty()) {
        QFile::remove(m_voiceFilePath);
        m_voiceFilePath.clear();
    }
    m_voiceSeconds = 0;
    emit voiceChanged();
}

void Backend::onVoiceTick()
{
    if (m_voiceRecording) {
        ++m_voiceSeconds;
        emit voiceChanged();
    }
}

class BpsGeoLocator : public QObject, public bb::AbstractBpsEventHandler
{
public:
    explicit BpsGeoLocator(Backend *owner)
        : QObject(owner), m_owner(owner), m_active(false) {}

    virtual ~BpsGeoLocator() {
        stop();
    }

    bool start() {
        if (m_active) {
            return true;
        }
        geolocation_set_period(1);
        geolocation_set_last_known(true);
        if (geolocation_request_events(0) != BPS_SUCCESS) {
            return false;
        }
        subscribe(geolocation_get_domain());
        m_active = true;
        return true;
    }

    void stop() {
        if (!m_active) {
            return;
        }
        unsubscribe(geolocation_get_domain());
        geolocation_stop_events(0);
        m_active = false;
    }

    virtual void event(bps_event_t *event) {
        if (!m_active || !event || !m_owner) {
            return;
        }
        if (bps_event_get_domain(event) != geolocation_get_domain()) {
            return;
        }
        const int code = bps_event_get_code(event);
        if (code == GEOLOCATION_INFO) {
            if (geolocation_event_is_latitude_valid(event) && geolocation_event_is_longitude_valid(event)) {
                const double lat = geolocation_event_get_latitude(event);
                const double lon = geolocation_event_get_longitude(event);
                stop();
                m_owner->onGeoFix(lat, lon);
            }
        } else if (code == GEOLOCATION_ERROR) {
            stop();
            m_owner->onGeoError("Location service error");
        }
    }

private:
    Backend *m_owner;
    bool m_active;
};

void Backend::captureCameraPhoto()
{
    if (!m_connected || m_activeThreadId.isEmpty()) {
        return;
    }
    bb::system::InvokeRequest req;
    req.setTarget("sys.camera.card");
    req.setAction("bb.action.CAPTURE");
    req.setData("photo");
    m_waitingCameraPhoto = true;
    m_invoke->invoke(req);
}

void Backend::onChildCardDone(const bb::system::CardDoneMessage &message)
{
    if (!m_waitingCameraPhoto) {
        return;
    }
    QString path = message.data();
    if (path.startsWith("file://")) {
        path = path.mid(7);
    }
    const QString lower = path.toLower();
    const bool isImage = lower.endsWith(".jpg") || lower.endsWith(".jpeg") || lower.endsWith(".png");
    if (path.isEmpty() || !isImage || !QFile::exists(path)) {
        if (message.reason() != "save") {
            m_waitingCameraPhoto = false;
        }
        return;
    }
    m_waitingCameraPhoto = false;
    sendMedia(path);
}

void Backend::sendCurrentLocation()
{
    if (!m_connected || m_activeThreadId.isEmpty()) {
        return;
    }
    if (!m_geoLocator) {
        m_geoLocator = new BpsGeoLocator(this);
    }
    if (!m_geoTimeout) {
        m_geoTimeout = new QTimer(this);
        m_geoTimeout->setSingleShot(true);
        connect(m_geoTimeout, SIGNAL(timeout()), this, SLOT(onGeoTimeout()));
    }
    if (!m_geoLocator->start()) {
        emit toast(trKey("toastLocationUnavailable"));
        return;
    }
    emit toast(trKey("toastGettingLocation"));
    m_geoTimeout->start(12000);
}

void Backend::onGeoFix(double lat, double lon)
{
    if (m_geoTimeout) {
        m_geoTimeout->stop();
    }
    const QString url = QString::fromLatin1("https://maps.google.com/?q=%1,%2")
                            .arg(lat, 0, 'f', 6)
                            .arg(lon, 0, 'f', 6);
    sendMessage(url);
}

void Backend::onGeoError(const QString &err)
{
    if (m_geoTimeout) {
        m_geoTimeout->stop();
    }
    emit toast(err);
}

void Backend::onGeoTimeout()
{
    if (m_geoLocator) {
        m_geoLocator->stop();
    }
    emit toast(trKey("toastGpsTimeout"));
}

QString Backend::formatTimestamp(qint64 ms, bool dateIfOlder) const
{
    if (ms <= 0) {
        return QString();
    }
    QDateTime dt = QDateTime::fromMSecsSinceEpoch(ms);
    if (dateIfOlder && dt.date() != QDate::currentDate()) {
        return dt.toString("dd/MM");
    }
    return dt.toString("HH:mm");
}
