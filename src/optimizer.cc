#include "optimizer.h"
#include "compat.h"
#include <NickelHook.h>
#include "util.h"
#include <QApplication>
#include <QDialog>
#include <QEventLoop>
#include <QFileInfo>
#include <QPointer>
#include <QProcess>
#include <QTimer>
#include <QScopeGuard>

namespace optimizer {
namespace {
// This ABI is only used on the pinned Qt 6 builds. getVolumeFilePath is a
// static method. Copy the path; never retain Nickel's borrowed Volume.
template<typename T> T resolve(const char *name) {
    return reinterpret_cast<T>(nm_resolve(name));
}
using Test = bool (*)(const void *);
using Instance = QObject *(*)();
using Scan = void (*)(QObject *);
struct Methods {
    Test local = resolve<Test>("_ZNK7Content12isSideLoadedEv");
    Test adobe = resolve<Test>("_ZNK7Content10isAdobeDrmEv");
    Test lcp = resolve<Test>("_ZNK7Content9isLcpEpubEv");
    Test epub = resolve<Test>("_ZNK6Volume6isEpubEv");
    Test kepub = resolve<Test>("_ZNK6Volume7isKepubEv");
    using Path = QString (*)(const void *);
    Path path = resolve<Path>("_ZN13VolumeManager17getVolumeFilePathERK6Volume");
    Path contentId = resolve<Path>("_ZNK10BookWidget12getContentIdEv");
    const void *(*device)() = resolve<decltype(device)>("_ZN6Device16getCurrentDeviceEv");
    const QString &(*dbName)(const void *) = resolve<decltype(dbName)>("_ZNK6Device9getDbNameEv");
    void *(*refreshShelves)(const QString &) = resolve<decltype(refreshShelves)>(
        "_ZN10Repository12refreshCacheI12ShelfContentEEP5CacheIT_ERK7QString");
    Instance manager = resolve<Instance>("_ZN19PlugWorkflowManager14sharedInstanceEv");
    Scan scan = resolve<Scan>("_ZN19PlugWorkflowManager4syncEv");
    Instance fs = resolve<Instance>("_ZN15N3FSSyncManager14sharedInstanceEv");
    Test scanning = resolve<Test>("_ZNK13FSSyncManager9isSyncingEv");
};
const Methods &methods() { static const Methods m; return m; }

// Keep the event loop alive for repaint and Nickel's importer. Nickel may
// raise its own progress overlay, so block input to that window as well.
class Busy final : public QObject {
public:
    Busy() { qApp->installEventFilter(this); }
    bool eventFilter(QObject *, QEvent *e) override {
        return e->isInputEvent() || e->type() == QEvent::Gesture || e->type() == QEvent::Shortcut;
    }
};

// LibrarySyncProxy can defer the second refresh after two quick imports.
// Ask the active My Books or collection controller to reload after commit.
// The request itself isn't proof: Nickel populates the page asynchronously.
bool refreshLibrary(const QString &path) {
    // The helper committed ShelfContent outside Nickel. Reloading the view
    // alone would reuse its cached memberships and omit the replacement.
    const auto &m = methods();
    const auto *device = m.device();
    const bool shelvesReady = device && m.refreshShelves(m.dbName(device));
    const QString original = QStringLiteral("file://") + path;
    for (auto *view : QApplication::allWidgets()) {
        if (!view->isVisible() || !view->inherits("GenericVolumeLibraryView")) continue;
        for (auto *child : view->children())
            if (child->inherits("AbstractLibraryQObject"))
                QMetaObject::invokeMethod(child, "reload", Qt::QueuedConnection);
    }

    QEventLoop loop;
    QTimer check, deadline;
    deadline.setSingleShot(true);
    QObject::connect(&check, &QTimer::timeout, &loop, [&] {
        for (auto *row : QApplication::allWidgets()) {
            // Pooled rows can still be marked visible, parked above the page.
            if (row->isVisible() && row->inherits("BookWidget") && !row->visibleRegion().isEmpty()
                && m.contentId(row) == original) return;
        }
        loop.exit(1);
    });
    QObject::connect(&deadline, &QTimer::timeout, &loop, &QEventLoop::quit);
    deadline.start(30000);
    check.start(100);
    return loop.exec() == 1 && shelvesReady;
}
}

bool available() {
    const auto &m = methods();
    const QFileInfo file(QString::fromLatin1(program));
    return m.epub && m.kepub && m.path && m.contentId && m.local && m.adobe && m.lcp && m.manager && m.scan
        && m.device && m.dbName && m.refreshShelves
        && m.fs && m.scanning && file.isFile() && file.isExecutable() && !file.isSymLink();
}

bool isCloudDownload(const QString &path) {
    return path.startsWith(QStringLiteral("/mnt/onboard/.kobo/google_drive/"))
        || path.startsWith(QStringLiteral("/mnt/onboard/.kobo/dropbox/"));
}

QString eligiblePath(const void *volume) {
    const auto &m = methods();
    if (!volume || !available() || !m.epub(volume) || m.kepub(volume)
        || m.adobe(volume) || m.lcp(volume)) return {};
    const QString path = m.path(volume);
    const bool cloud = isCloudDownload(path);
    if (!cloud && !m.local(volume)) return {};
    // Mirror the helper's local output, never a sibling in a sync folder.
    const auto local = cloud ? QStringLiteral("/mnt/onboard/Nickelite/")
        + path.mid(QStringLiteral("/mnt/onboard/.kobo/").size()) : path;
    const QFileInfo source(path);
    if (!local.startsWith(QStringLiteral("/mnt/onboard/")) || local.contains(QStringLiteral("/."))
        || !path.endsWith(QStringLiteral(".epub"), Qt::CaseInsensitive)
        || path.endsWith(QStringLiteral(".kepub.epub"), Qt::CaseInsensitive)
        || !source.isFile() || source.canonicalFilePath() != path
        || QFileInfo::exists(local.chopped(5) + QStringLiteral(".kepub.epub"))) return {};
    return path;
}

int run(const QStringList &arguments, QDialog *progress) {
    if (!progress) return 1;
    QPointer<QDialog> dialog(progress);
    const auto cleanup = qScopeGuard([&] { if (dialog) dialog->deleteLater(); });
    progress->setAttribute(Qt::WA_DeleteOnClose, false);
    const auto &m = methods();
    auto *manager = m.manager();
    auto *fs = m.fs();
    if (!manager || !fs || m.scanning(fs)) return 1;
    int result = 2; // An interrupted dialog is not a successful migration.
    Busy busy;
    QEventLoop loop;
    QProcess worker;
    QTimer watchdog, settled;
    watchdog.setSingleShot(true);
    settled.setSingleShot(true);
    settled.setInterval(450);
    bool waiting = false;
    if (!QObject::connect(fs, SIGNAL(finished()), &settled, SLOT(start()))) return 1;
    QObject::connect(&settled, &QTimer::timeout, &busy, [&] {
        if (!waiting || m.scanning(fs)) return;
        waiting = false;
        NM_LOG("book optimization: import finished");
        worker.write("done\n");
    });
    QObject::connect(&worker, &QProcess::readyReadStandardOutput, &busy, [&] {
        while (worker.canReadLine()) {
            if (worker.readLine() != "scan\n" || waiting || m.scanning(fs)) {
                worker.write("busy\n");
                continue;
            }
            NM_LOG("book optimization: requesting import");
            settled.stop();
            waiting = true;
            m.scan(manager);
        }
    });
    QObject::connect(&watchdog, &QTimer::timeout, &worker, &QProcess::kill);
    QObject::connect(&worker, &QProcess::errorOccurred, &busy, [&](QProcess::ProcessError error) {
        if (error == QProcess::FailedToStart) {
            result = 1;
            loop.quit();
        }
    });
    QObject::connect(&worker, &QProcess::finished, &busy, [&](int rc, QProcess::ExitStatus status) {
        NM_LOG("book optimization: helper exit %d, status %d", rc, int(status));
        if (status == QProcess::NormalExit) result = rc;
        loop.quit();
    });
    QTimer::singleShot(0, &busy, [&] {
        watchdog.start(6 * 60 * 1000);
        worker.start(QString::fromLatin1(program), arguments);
    });
    progress->open();
    loop.exec();
    // Keep both the input filter and progress dialog until the old row is gone.
    // Restore and delete run from Settings and use two arguments, not a path.
    if (!result && arguments.size() == 1) {
        if (!refreshLibrary(arguments.first())) result = refreshFailed;
        NM_LOG("book optimization: library refresh %s", result ? "unconfirmed" : "complete");
    }
    if (dialog) dialog->hide();
    return result;
}
}
