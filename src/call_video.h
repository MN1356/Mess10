#ifndef CALL_VIDEO_H
#define CALL_VIDEO_H

#include <QByteArray>
#include <QMutex>
#include <QString>
#include <QThread>

// CallVideoPlayer streams Annex-B H.264 frames from the Go daemon (/call/video/rx),
// decodes them via libq10video.so into RGBX pixels, and notifies the UI thread.
class CallVideoPlayer : public QThread
{
    Q_OBJECT
public:
    explicit CallVideoPlayer(QObject *parent = 0);
    ~CallVideoPlayer();

    void startVideo(const QString &host, int port);
    void stopVideo();
    bool takeLatestFrame(QByteArray &outRgbx, int &outW, int &outH);

signals:
    void frameReady();

protected:
    void run();

private:
    QMutex m_mu;
    QString m_host;
    int m_port;
    int m_sockFd;
    volatile bool m_stop;

    QMutex m_frameMu;
    QByteArray m_latestRgbx;
    int m_latestW;
    int m_latestH;
    bool m_framePending;
};

#endif
