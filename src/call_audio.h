#ifndef CALL_AUDIO_H
#define CALL_AUDIO_H

#include <QByteArray>
#include <QMutex>
#include <QQueue>
#include <QString>
#include <QThread>

class CallAudioPlayer : public QThread
{
    Q_OBJECT
public:
    explicit CallAudioPlayer(QObject *parent = 0);
    ~CallAudioPlayer();

    void startPlayback(const QString &host, int port);
    void stopPlayback();

    void setMuted(bool muted);
    void setSpeaker(bool speaker);

protected:
    void run();

private:
    class RxReader : public QThread
    {
    public:
        explicit RxReader(CallAudioPlayer *owner) : m_owner(owner) {}
    protected:
        void run() { m_owner->rxLoop(); }
    private:
        CallAudioPlayer *m_owner;
    };

    void rxLoop();

    QMutex m_mu;
    QString m_host;
    int m_port;
    int m_sockFd;
    int m_txSockFd;
    RxReader *m_rxReader;
    QMutex m_rxMu;
    QQueue<QByteArray> m_rxQueue;
    volatile bool m_rxEof;
    volatile bool m_stop;
    volatile bool m_muted;
    volatile bool m_speaker;
    volatile bool m_reopenRequested;
};

#endif
