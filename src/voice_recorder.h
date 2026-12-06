#ifndef VOICE_RECORDER_H
#define VOICE_RECORDER_H

#include <QMutex>
#include <QString>
#include <QThread>

class VoiceRecorder : public QThread
{
    Q_OBJECT
public:
    explicit VoiceRecorder(QObject *parent = 0);
    ~VoiceRecorder();

    bool startRecording(const QString &outputPath);
    void stopRecording();

    int durationMs() const;
    QString lastError() const;

protected:
    void run();

private:
    mutable QMutex m_mu;
    QString m_outputPath;
    QString m_lastError;
    volatile bool m_stop;
    int m_durationMs;
};

#endif
