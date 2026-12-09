#ifndef BACKEND_H
#define BACKEND_H

#include "call_audio.h"
#include "call_video.h"
#include "hub_integration.h"
#include "voice_recorder.h"

#include <bb/cascades/ArrayDataModel>
#include <bb/cascades/DataModel>
#include <bb/cascades/Image>
#include <bb/platform/NotificationResult>
#include <QNetworkAccessManager>
#include <QNetworkReply>
#include <QObject>
#include <QProcess>
#include <QSet>
#include <QTimer>
#include <QVariantMap>

namespace bb {
namespace platform {
class NotificationDialog;
}
namespace system {
class CardDoneMessage;
class InvokeManager;
class InvokeRequest;
class SystemUiButton;
}
}

class BpsGeoLocator;

class Backend : public QObject
{
    Q_OBJECT
    Q_PROPERTY(bool daemonReady READ daemonReady NOTIFY stateChanged)
    Q_PROPERTY(bool loggedIn READ loggedIn NOTIFY stateChanged)
    Q_PROPERTY(bool connected READ connected NOTIFY stateChanged)
    Q_PROPERTY(bool e2eeConnected READ e2eeConnected NOTIFY stateChanged)
    Q_PROPERTY(QString e2eeStatus READ e2eeStatus NOTIFY stateChanged)
    Q_PROPERTY(bool historyEnrolled READ historyEnrolled NOTIFY stateChanged)
    Q_PROPERTY(QString historyStatus READ historyStatus NOTIFY stateChanged)
    Q_PROPERTY(QString pinError READ pinError NOTIFY stateChanged)
    Q_PROPERTY(bool busy READ busy NOTIFY busyChanged)
    Q_PROPERTY(QString userName READ userName NOTIFY stateChanged)
    Q_PROPERTY(QString userId READ userId NOTIFY stateChanged)
    Q_PROPERTY(QString userEmail READ userEmail NOTIFY stateChanged)
    Q_PROPERTY(QString userAvatarUrl READ userAvatarUrl NOTIFY stateChanged)
    Q_PROPERTY(QString userInitials READ userInitials NOTIFY stateChanged)
    Q_PROPERTY(QString statusText READ statusText NOTIFY stateChanged)
    Q_PROPERTY(QString lastError READ lastError NOTIFY stateChanged)
    Q_PROPERTY(QString activeThreadId READ activeThreadId NOTIFY activeThreadChanged)
    Q_PROPERTY(QString activeThreadName READ activeThreadName NOTIFY activeThreadChanged)
    Q_PROPERTY(QString activeThreadAvatarUrl READ activeThreadAvatarUrl NOTIFY activeThreadChanged)
    Q_PROPERTY(QString activeThreadInitials READ activeThreadInitials NOTIFY activeThreadChanged)
    Q_PROPERTY(QString activeThreadAvatarBg READ activeThreadAvatarBg NOTIFY activeThreadChanged)
    Q_PROPERTY(bool activeThreadOnline READ activeThreadOnline NOTIFY activeThreadChanged)
    Q_PROPERTY(QString activeThreadTypingText READ activeThreadTypingText NOTIFY activeThreadChanged)
    Q_PROPERTY(QString activeThreadStatusText READ activeThreadStatusText NOTIFY activeThreadChanged)
    Q_PROPERTY(bool activeThreadEncrypted READ activeThreadEncrypted NOTIFY activeThreadChanged)
    Q_PROPERTY(bool activeThreadCanCall READ activeThreadCanCall NOTIFY activeThreadChanged)
    Q_PROPERTY(bool activeThreadMuted READ activeThreadMuted NOTIFY activeThreadChanged)
    Q_PROPERTY(QString activeThreadMediaSummary READ activeThreadMediaSummary NOTIFY activeThreadChanged)
    Q_PROPERTY(bool hasMoreHistory READ hasMoreHistory NOTIFY activeThreadChanged)
    Q_PROPERTY(QString chatError READ chatError NOTIFY activeThreadChanged)
    Q_PROPERTY(QString debugLogs READ debugLogs NOTIFY logsChanged)
    Q_PROPERTY(bool callActive READ callActive NOTIFY callChanged)
    Q_PROPERTY(QString callState READ callState NOTIFY callChanged)
    Q_PROPERTY(QString callCallerName READ callCallerName NOTIFY callChanged)
    Q_PROPERTY(QString callCallerAvatarUrl READ callCallerAvatarUrl NOTIFY callChanged)
    Q_PROPERTY(QString callType READ callType NOTIFY callChanged)
    Q_PROPERTY(bool callMuted READ callMuted NOTIFY callChanged)
    Q_PROPERTY(bool callCameraEnabled READ callCameraEnabled NOTIFY callChanged)
    Q_PROPERTY(bool callSpeaker READ callSpeaker NOTIFY callChanged)
    Q_PROPERTY(QString callDurationText READ callDurationText NOTIFY callChanged)
    Q_PROPERTY(bool callMinimized READ callMinimized WRITE setCallMinimized NOTIFY callChanged)
    Q_PROPERTY(bb::cascades::Image remoteVideoImage READ remoteVideoImage NOTIFY remoteVideoChanged)
    Q_PROPERTY(bool hasRemoteVideo READ hasRemoteVideo NOTIFY remoteVideoChanged)
    Q_PROPERTY(bb::cascades::Image localVideoImage READ localVideoImage NOTIFY localVideoChanged)
    Q_PROPERTY(bool hasLocalVideo READ hasLocalVideo NOTIFY localVideoChanged)
    Q_PROPERTY(bool lightMode READ lightMode WRITE setLightMode NOTIFY themeChanged)
    Q_PROPERTY(bool compactMode READ compactMode WRITE setCompactMode NOTIFY compactModeChanged)
    Q_PROPERTY(int fontSizeLevel READ fontSizeLevel WRITE setFontSizeLevel NOTIFY fontSizeLevelChanged)
    Q_PROPERTY(double chatFontPt READ chatFontPt NOTIFY fontSizeLevelChanged)
    Q_PROPERTY(bool showArchived READ showArchived WRITE setShowArchived NOTIFY archivedChanged)
    Q_PROPERTY(int archivedCount READ archivedCount NOTIFY archivedChanged)
    Q_PROPERTY(bb::cascades::DataModel *contactsModel READ contactsModel CONSTANT)
    Q_PROPERTY(QString language READ language WRITE setLanguage NOTIFY languageChanged)
    Q_PROPERTY(QVariantMap i18n READ i18n NOTIFY languageChanged)
    Q_PROPERTY(QString pageBg READ pageBg NOTIFY themeChanged)
    Q_PROPERTY(QString surfaceBg READ surfaceBg NOTIFY themeChanged)
    Q_PROPERTY(QString dividerColor READ dividerColor NOTIFY themeChanged)
    Q_PROPERTY(QString primaryText READ primaryText NOTIFY themeChanged)
    Q_PROPERTY(QString secondaryText READ secondaryText NOTIFY themeChanged)
    Q_PROPERTY(QString incomingBubbleBg READ incomingBubbleBg NOTIFY themeChanged)
    Q_PROPERTY(QString incomingText READ incomingText NOTIFY themeChanged)
    Q_PROPERTY(QString incomingSubCardBg READ incomingSubCardBg NOTIFY themeChanged)
    Q_PROPERTY(QString incomingLinkColor READ incomingLinkColor NOTIFY themeChanged)
    Q_PROPERTY(QString composerBarBg READ composerBarBg NOTIFY themeChanged)
    Q_PROPERTY(QString composerPillBg READ composerPillBg NOTIFY themeChanged)
    Q_PROPERTY(QString replyToId READ replyToId NOTIFY replyChanged)
    Q_PROPERTY(QString replyToSender READ replyToSender NOTIFY replyChanged)
    Q_PROPERTY(QString replyToText READ replyToText NOTIFY replyChanged)
    Q_PROPERTY(QString pendingShareText READ pendingShareText NOTIFY shareChanged)
    Q_PROPERTY(QString pendingSharePath READ pendingSharePath NOTIFY shareChanged)
    Q_PROPERTY(QString pendingShareLabel READ pendingShareLabel NOTIFY shareChanged)
    Q_PROPERTY(bool voiceRecording READ voiceRecording NOTIFY voiceChanged)
    Q_PROPERTY(QString voiceDurationText READ voiceDurationText NOTIFY voiceChanged)
    Q_PROPERTY(int unreadTotal READ unreadTotal NOTIFY threadsSummaryChanged)
    Q_PROPERTY(QString latestThreadName READ latestThreadName NOTIFY threadsSummaryChanged)
    Q_PROPERTY(QString latestThreadSnippet READ latestThreadSnippet NOTIFY threadsSummaryChanged)
    Q_PROPERTY(QString savedXs READ savedXs NOTIFY stateChanged)
    Q_PROPERTY(QString savedCUser READ savedCUser NOTIFY stateChanged)
    Q_PROPERTY(QString savedDatr READ savedDatr NOTIFY stateChanged)
    Q_PROPERTY(QString nativeStepType READ nativeStepType NOTIFY nativeLoginChanged)
    Q_PROPERTY(QString nativeStepId READ nativeStepId NOTIFY nativeLoginChanged)
    Q_PROPERTY(QString nativeInstructions READ nativeInstructions NOTIFY nativeLoginChanged)
    Q_PROPERTY(bool nativeCanCancel READ nativeCanCancel NOTIFY nativeLoginChanged)
    Q_PROPERTY(QString nativeImageUrl READ nativeImageUrl NOTIFY nativeLoginChanged)
    Q_PROPERTY(QString nativeWebviewUrl READ nativeWebviewUrl NOTIFY nativeLoginChanged)
    Q_PROPERTY(QVariantList nativeFields READ nativeFields NOTIFY nativeLoginChanged)
    Q_PROPERTY(QString nativeSelectFieldId READ nativeSelectFieldId NOTIFY nativeLoginChanged)
    Q_PROPERTY(QVariantList nativeSelectOptions READ nativeSelectOptions NOTIFY nativeLoginChanged)
    Q_PROPERTY(QString threadFilter READ threadFilter WRITE setThreadFilter NOTIFY threadFilterChanged)
    Q_PROPERTY(QString appVersion READ appVersion CONSTANT)
    Q_PROPERTY(QString deviceModel READ deviceModel CONSTANT)
    Q_PROPERTY(bb::cascades::DataModel *threadsModel READ threadsModel CONSTANT)
    Q_PROPERTY(bb::cascades::DataModel *messagesModel READ messagesModel CONSTANT)

public:
    explicit Backend(QObject *parent = 0);
    ~Backend();

    bool daemonReady() const;
    bool loggedIn() const;
    bool connected() const;
    bool e2eeConnected() const;
    QString e2eeStatus() const;
    bool historyEnrolled() const;
    QString historyStatus() const;
    QString pinError() const;
    bool busy() const;
    QString userName() const;
    QString userId() const;
    QString userEmail() const;
    QString userAvatarUrl() const;
    QString userInitials() const;
    QString appVersion() const;
    QString deviceModel() const;
    QString statusText() const;
    QString lastError() const;
    QString activeThreadId() const;
    QString activeThreadName() const;
    QString activeThreadAvatarUrl() const;
    QString activeThreadInitials() const;
    QString activeThreadAvatarBg() const;
    bool activeThreadOnline() const;
    QString activeThreadTypingText() const;
    QString activeThreadStatusText() const;
    bool activeThreadEncrypted() const;
    bool activeThreadCanCall() const;
    bool activeThreadMuted() const;
    QString activeThreadMediaSummary() const;
    bool hasMoreHistory() const;
    QString chatError() const;
    QString debugLogs() const;
    bool callActive() const;
    QString callState() const;
    QString callCallerName() const;
    QString callCallerAvatarUrl() const;
    QString callType() const;
    bool callMuted() const;
    bool callCameraEnabled() const;
    bool callSpeaker() const;
    QString callDurationText() const;
    bool callMinimized() const;
    bb::cascades::Image remoteVideoImage() const;
    bool hasRemoteVideo() const;
    bb::cascades::Image localVideoImage() const;
    bool hasLocalVideo() const;
    bool lightMode() const;
    bool compactMode() const;
    int fontSizeLevel() const;
    double chatFontPt() const;
    bool showArchived() const;
    int archivedCount() const;
    bb::cascades::DataModel *contactsModel() const;
    QString language() const;
    QVariantMap i18n() const;
    QString pageBg() const;
    QString surfaceBg() const;
    QString dividerColor() const;
    QString primaryText() const;
    QString secondaryText() const;
    QString incomingBubbleBg() const;
    QString incomingText() const;
    QString incomingSubCardBg() const;
    QString incomingLinkColor() const;
    QString composerBarBg() const;
    QString composerPillBg() const;
    QString replyToId() const;
    QString replyToSender() const;
    QString replyToText() const;
    QString pendingShareText() const;
    QString pendingSharePath() const;
    QString pendingShareLabel() const;
    bool voiceRecording() const;
    QString voiceDurationText() const;
    int unreadTotal() const;
    QString latestThreadName() const;
    QString latestThreadSnippet() const;
    QString savedXs() const;
    QString savedCUser() const;
    QString savedDatr() const;
    QString nativeStepType() const;
    QString nativeStepId() const;
    QString nativeInstructions() const;
    bool nativeCanCancel() const;
    QString nativeImageUrl() const;
    QString nativeWebviewUrl() const;
    QVariantList nativeFields() const;
    QString nativeSelectFieldId() const;
    QVariantList nativeSelectOptions() const;
    QString threadFilter() const;
    bb::cascades::DataModel *threadsModel() const;
    bb::cascades::DataModel *messagesModel() const;

    Q_INVOKABLE void login(const QString &xs, const QString &cUser, const QString &datr);
    Q_INVOKABLE void loginBundle(const QString &xs, const QString &cUser, const QString &datr, const QString &rawCookies);
    Q_INVOKABLE void startNativeLogin(const QString &platform = QString());
    Q_INVOKABLE void submitNativeLogin(const QVariantMap &inputs, const QString &cookiesRaw = QString());
    Q_INVOKABLE void cancelNativeLogin();
    Q_INVOKABLE void resetNativeLogin();
    Q_INVOKABLE QVariantMap extractCookieFields(const QString &raw) const;
    Q_INVOKABLE void logout();
    Q_INVOKABLE void refreshThreads();
    Q_INVOKABLE void loadMoreThreads();
    Q_INVOKABLE void setThreadFilter(const QString &filter);
    Q_INVOKABLE void openThread(const QString &threadId, const QString &threadName, bool encrypted);
    Q_INVOKABLE void loadOlderMessages();
    Q_INVOKABLE void reconnectE2EE();
    Q_INVOKABLE void restoreHistoryPin(const QString &pin);
    Q_INVOKABLE void fetchLogs();
    Q_INVOKABLE void closeThread();
    Q_INVOKABLE void sendMessage(const QString &text);
    Q_INVOKABLE void sendMedia(const QString &filePath);
    Q_INVOKABLE void setReplyTarget(const QString &msgId, const QString &sender, const QString &text);
    Q_INVOKABLE void clearReplyTarget();
    Q_INVOKABLE void unsendMessage(const QString &msgId);
    Q_INVOKABLE void notifyTyping(bool hasText);
    Q_INVOKABLE void reactMessage(const QString &messageId, const QString &emoji);
    Q_INVOKABLE void editMessage(const QString &messageId, const QString &text);
    Q_INVOKABLE void forwardMessage(const QString &messageId, const QString &targetThreadId);
    Q_INVOKABLE void bulkForwardMessages(const QStringList &messageIds, const QString &targetThreadId);
    Q_INVOKABLE void bulkUnsendMessages(const QStringList &messageIds);
    Q_INVOKABLE QVariantList allThreadsList() const;
    Q_INVOKABLE void searchContacts(const QString &query = QString());
    Q_INVOKABLE void openMetaAI();
    Q_INVOKABLE void toggleArchiveThread(const QString &threadId);
    Q_INVOKABLE void bulkArchiveThreads(const QStringList &threadIds, bool archive);
    Q_INVOKABLE void bulkMarkReadThreads(const QStringList &threadIds);
    Q_INVOKABLE void setShowArchived(bool on);
    Q_INVOKABLE void setFontSizeLevel(int level);
    Q_INVOKABLE void votePoll(const QString &pollId, const QVariantList &selectedOptionIds);
    Q_INVOKABLE void expandSystemRun(const QString &runKey);
    Q_INVOKABLE void startCall(const QString &callType = QString("voice"));
    Q_INVOKABLE void acceptCall();
    Q_INVOKABLE void hangupCall();
    Q_INVOKABLE void toggleMute();
    Q_INVOKABLE void toggleCamera();
    Q_INVOKABLE void upgradeToVideoCall();
    Q_INVOKABLE void toggleSpeaker();
    Q_INVOKABLE void switchCallCamera();
    Q_INVOKABLE void setCallMinimized(bool minimized);
    Q_INVOKABLE void setLightMode(bool on);
    Q_INVOKABLE void toggleLightMode();
    Q_INVOKABLE void setCompactMode(bool on);
    Q_INVOKABLE void toggleCompactMode();
    Q_INVOKABLE void setLanguage(const QString &lang);
    Q_INVOKABLE void openUrl(const QString &url);
    Q_INVOKABLE void openFile(const QString &path, const QString &fileName, const QString &mimeType);
    Q_INVOKABLE void saveImage(const QString &path);
    Q_INVOKABLE void copyText(const QString &text);
    Q_INVOKABLE void clearPendingShare();
    Q_INVOKABLE void sendPendingShareToActiveThread();
    Q_INVOKABLE void startVoiceRecord();
    Q_INVOKABLE void stopAndSendVoice();
    Q_INVOKABLE void cancelVoiceRecord();
    Q_INVOKABLE void captureCameraPhoto();
    Q_INVOKABLE void sendCurrentLocation();
    Q_INVOKABLE void toggleActiveThreadMuted();
    Q_INVOKABLE void openActiveThreadProfile();
    Q_INVOKABLE QVariantList activeThreadSharedItems(const QString &category) const;
    Q_INVOKABLE QVariantList searchActiveMessages(const QString &query) const;

public Q_SLOTS:
    void shutdown();

Q_SIGNALS:
    void stateChanged();
    void nativeLoginChanged();
    void threadFilterChanged();
    void threadsSummaryChanged();
    void busyChanged();
    void activeThreadChanged();
    void logsChanged();
    void callChanged();
    void remoteVideoChanged();
    void localVideoChanged();
    void themeChanged();
    void compactModeChanged();
    void fontSizeLevelChanged();
    void archivedChanged();
    void languageChanged();
    void replyChanged();
    void shareChanged();
    void voiceChanged();
    void openThreadRequested(const QString &threadId, const QString &threadName, bool encrypted);
    void toast(const QString &message);
    void loginSucceeded();
    void pinSucceeded();
    void messageSent();

private Q_SLOTS:
    void probeHealth();
    void onHealthFinished();
    void onLoginFinished();
    void onNativeLoginFinished();
    void onLogoutFinished();
    void onPinFinished();
    void onThreadsFinished();
    void onMoreThreadsFinished();
    void onMessagesFinished();
    void onHistoryFinished();
    void onSendFinished();
    void onSendMediaFinished();
    void onReactFinished();
    void onEditFinished();
    void onForwardFinished();
    void onContactsFinished();
    void onVotePollFinished();
    void onUnsendFinished();
    void onTypingTimeout();
    void onPeerTypingTimeout();
    void onStartCallFinished();
    void onAcceptCallFinished();
    void onHangupCallFinished();
    void onLogsFinished();
    void onCallTick();
    void pollEvents();
    void onEventsFinished();
    void onDaemonOutput();
    void onDaemonError(QProcess::ProcessError err);
    void onDaemonFinished(int exitCode, QProcess::ExitStatus exitStatus);
    void onHeadlessInvokeFinished();
    void onAppFullscreen();
    void onAppBackgrounded();
    void onInvoked(const bb::system::InvokeRequest &req);
    void onChildCardDone(const bb::system::CardDoneMessage &message);
    void onGeoTimeout();
    void onIncomingCallDialogFinished(bb::platform::NotificationResult::Type result);
    void onVoiceTick();
    void onRemoteVideoFrameReady();
    void onLocalVideoFrameReady();

public:
    void onGeoFix(double lat, double lon);
    void onGeoError(const QString &err);

private:
    void applyTheme();
    void startDaemon();
    void invokeHeadlessStart();
    void acquireUiForegroundLock();
    void releaseUiForegroundLock();
    bool isHeadlessRunning() const;
    void setBusy(bool b);
    void postMessageNotification(const QString &threadId, const QVariantMap &msg);
    void clearThreadNotification(const QString &threadId);
    void showIncomingCallDialog(const QString &callerName, const QString &callType);
    void dismissIncomingCallDialog();
    void stopCallMedia();
    void tryOpenPendingThread();
    QVariantMap findThreadById(const QString &threadId) const;
    void applyStatusMap(const QVariantMap &m);
    void upsertThreadMap(const QVariantMap &rawThread);
    void setThreadsList(const QVariantList &rawList);
    void rebuildThreadsModel();
    bool insertOrUpdateRawMessage(const QVariantMap &rawMsg);
    void rebuildMessagesModel();
    void appendOrPrependMessage(const QVariantMap &rawMsg, bool prependIfNew);
    QVariantMap normalizeThread(const QVariantMap &raw) const;
    QVariantMap normalizeMessage(const QVariantMap &raw) const;
    QString formatTimestamp(qint64 ms, bool dateIfOlder) const;
    QString trKey(const char *key) const;
    QVariant parseJsonReply(QNetworkReply *reply, QString *errorOut) const;
    QNetworkReply *postJson(const QString &path, const QVariantMap &payload);
    QNetworkReply *getRequest(const QString &path);

    QProcess *m_daemon;
    QNetworkAccessManager *m_nam;
    QTimer *m_healthTimer;
    QNetworkReply *m_eventsReply;
    QNetworkReply *m_nativeReply;
    CallAudioPlayer *m_callAudio;
    CallVideoPlayer *m_callVideo;
    HubIntegration *m_hub;
    bb::system::InvokeManager *m_invoke;
    bb::platform::NotificationDialog *m_callNotifDialog;
    bb::system::SystemUiButton *m_callNotifAcceptBtn;
    bb::system::SystemUiButton *m_callNotifDeclineBtn;

    QString m_callState;
    QString m_callCallerName;
    QString m_callCallerAvatarUrl;
    QString m_callType;
    bb::cascades::Image m_remoteVideoImage;
    bool m_hasRemoteVideo;
    bb::cascades::Image m_localVideoImage;
    bool m_hasLocalVideo;
    bool m_callMuted;
    bool m_callCameraEnabled;
    bool m_callSpeaker;
    bool m_callMinimized;
    int m_callSeconds;
    QTimer *m_callDurationTimer;
    QTimer *m_typingTimer;
    QTimer *m_peerTypingTimer;
    bool m_typingActive;
    bool m_lightMode;
    bool m_compactMode;
    int m_fontSizeLevel;
    bool m_showArchived;
    QString m_darkPageBg;
    QString m_language;
    QVariantMap m_i18n;
    int m_unreadTotal;
    QString m_latestThreadName;
    QString m_latestThreadSnippet;

    bool m_shuttingDown;
    bool m_daemonReady;
    bool m_loggedIn;
    bool m_connected;
    bool m_e2eeConnected;
    bool m_historyEnrolled;
    bool m_busy;
    bool m_polling;
    qulonglong m_sinceSeq;

    QString m_daemonExePath;
    QString m_baseUrl;
    QString m_userName;
    QString m_userId;
    QString m_userEmail;
    QString m_userAvatarUrl;
    QString m_userInitials;
    QString m_appVersion;
    QString m_deviceModel;
    QString m_statusText;
    QString m_lastError;
    QString m_e2eeStatus;
    QString m_historyStatus;
    QString m_pinError;
    QString m_activeThreadId;
    QString m_activeThreadName;
    QString m_activeThreadAvatarUrl;
    QString m_activeThreadInitials;
    QString m_activeThreadAvatarBg;
    bool m_activeThreadOnline;
    qint64 m_activeThreadLastActiveMs;
    QString m_activeThreadTypingText;
    QString m_replyToId;
    QString m_replyToSender;
    QString m_replyToText;
    QString m_pendingShareText;
    QString m_pendingSharePath;
    QString m_pendingShareLabel;
    QString m_pendingOpenThreadId;
    QString m_chatError;
    QString m_debugLogs;
    bool m_activeThreadEncrypted;
    bool m_activeThreadCanCall;
    bool m_hasMoreHistory;
    bool m_autoLoginTried;
    bool m_appFullscreen;
    int m_uiFgLockFd;
    int m_healthMissCount;
    bool m_pendingCallAccept;
    bool m_eventsPrimed;
    VoiceRecorder *m_voiceRecorder;
    QTimer *m_voiceTimer;
    bool m_voiceRecording;
    int m_voiceSeconds;
    QString m_voiceFilePath;
    QString m_voiceLastSentPath;
    bool m_waitingCameraPhoto;
    BpsGeoLocator *m_geoLocator;
    QTimer *m_geoTimeout;

    QString m_savedXs;
    QString m_savedCUser;
    QString m_savedDatr;
    QString m_savedRaw;
    QString m_pendingXs;
    QString m_pendingCUser;
    QString m_pendingDatr;
    QString m_pendingRaw;

    QString m_nativeStepType;
    QString m_nativeStepId;
    QString m_nativeInstructions;
    bool m_nativeCanCancel;
    QString m_nativeImageUrl;
    QString m_nativeWebviewUrl;
    QVariantList m_nativeFields;
    QString m_nativeSelectFieldId;
    QVariantList m_nativeSelectOptions;

    QVariantList m_allThreads;
    QString m_threadFilter;

    bb::cascades::ArrayDataModel *m_threadsModel;
    bb::cascades::ArrayDataModel *m_messagesModel;
    bb::cascades::ArrayDataModel *m_contactsModel;
    QList<QVariantMap> m_rawMessages;
    QSet<QString> m_messageIds;
    QSet<QString> m_expandedSystemRuns;
    QSet<QString> m_mutedThreads;
    QSet<QString> m_archivedThreads;
};

#endif
