#ifndef MEMORY_PATCH_H
#define MEMORY_PATCH_H

#include <QObject>
#include <QProcess>
#include <QString>

class MemoryPatch : public QObject
{
    Q_OBJECT
    Q_PROPERTY(bool busy READ busy NOTIFY changed)
    Q_PROPERTY(bool rootAvailable READ rootAvailable CONSTANT)
    Q_PROPERTY(bool installed READ installed NOTIFY changed)
    Q_PROPERTY(QString headline READ headline NOTIFY changed)

public:
    explicit MemoryPatch(QObject *parent = 0);

    bool busy() const { return m_busy; }
    bool rootAvailable() const { return !m_helper.isEmpty(); }
    bool installed() const { return m_installed; }
    QString headline() const { return m_headline; }

    Q_INVOKABLE void install();
    Q_INVOKABLE void closeAll();

Q_SIGNALS:
    void changed();
    void finished(bool ok);

private Q_SLOTS:
    void processFinished(int exitCode, QProcess::ExitStatus status);
    void processError(QProcess::ProcessError error);

private:
    void runRoot(const QString &commands, const QString &zip);
    void fail(const QString &headline);

    QString m_helper;
    QString m_headline;
    bool m_installed;
    bool m_busy;
    bool m_closingAll;
    QProcess m_process;
};

#endif
