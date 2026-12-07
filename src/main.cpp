#include <bb/cascades/AbstractPane>
#include <bb/cascades/Application>
#include <bb/cascades/QmlDocument>
#include <QDeclarativeContext>
#include <QDeclarativeEngine>
#include <QDir>
#include <QFile>
#include <QMutex>
#include <QMutexLocker>
#include <QTextCodec>
#include <QtDeclarative>
#include <cstdio>

#include "backend.h"
#include "memory_patch.h"

using namespace bb::cascades;

static QFile *g_logFile = 0;
static QMutex *g_logMutex = 0;

static void msgHandler(QtMsgType type, const char *msg)
{
    const char *tag = "D";
    if (type == QtWarningMsg) {
        tag = "W";
    } else if (type == QtCriticalMsg) {
        tag = "C";
    } else if (type == QtFatalMsg) {
        tag = "F";
    }
    if (g_logMutex) {
        QMutexLocker lock(g_logMutex);
        if (g_logFile && g_logFile->isOpen()) {
            g_logFile->write("[");
            g_logFile->write(tag);
            g_logFile->write("] ");
            g_logFile->write(msg);
            g_logFile->write("\n");
            g_logFile->flush();
        }
    }
    std::fprintf(stderr, "[%s] %s\n", tag, msg);
}

static bool loaded(QmlDocument *document, const char *name)
{
    if (!document->hasErrors()) {
        return true;
    }
    QFile log(QDir::homePath() + "/messenger10-qml-errors.log");
    if (log.open(QIODevice::WriteOnly | QIODevice::Append)) {
        foreach (const QDeclarativeError &error, document->errors()) {
            log.write(QString("%1: %2\n").arg(name, error.toString()).toUtf8());
        }
        log.flush();
    }
    return false;
}

Q_DECL_EXPORT int main(int argc, char **argv)
{
    Application app(argc, argv);
    QTextCodec::setCodecForTr(QTextCodec::codecForName("UTF-8"));
    QTextCodec::setCodecForCStrings(QTextCodec::codecForName("UTF-8"));

    QMutex logMutex;
    QFile logFile(QDir::homePath() + "/messenger10.log");
    if (logFile.open(QIODevice::WriteOnly | QIODevice::Append)) {
        g_logMutex = &logMutex;
        g_logFile = &logFile;
        qInstallMsgHandler(msgHandler);
    }

    Backend backend(&app);
    QObject::connect(&app, SIGNAL(aboutToQuit()), &backend, SLOT(shutdown()));
    MemoryPatch memoryPatch(&app);

    QmlDocument::defaultDeclarativeEngine()->rootContext()->setContextProperty("backend", &backend);
    QmlDocument::defaultDeclarativeEngine()->rootContext()->setContextProperty("memoryPatch", &memoryPatch);

    QmlDocument *document = QmlDocument::create("asset:///main.qml").parent(&app);
    if (!loaded(document, "main.qml")) {
        qInstallMsgHandler(0);
        g_logFile = 0;
        g_logMutex = 0;
        return 1;
    }
    AbstractPane *root = document->createRootObject<AbstractPane>();
    if (!root) {
        qInstallMsgHandler(0);
        g_logFile = 0;
        g_logMutex = 0;
        return 1;
    }
    app.setScene(root);
    int rc = Application::exec();
    qInstallMsgHandler(0);
    g_logFile = 0;
    g_logMutex = 0;
    return rc;
}
