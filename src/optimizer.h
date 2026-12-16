#pragma once

#include <QStringList>

class QDialog;

namespace optimizer {
constexpr auto program = "/usr/local/Kobo/nickelite-optimize";
constexpr int refreshFailed = 5; // Saved successfully, but Nickel's list is stale.
bool available();
bool isCloudDownload(const QString &path);
QString eligiblePath(const void *volume);
int run(const QStringList &arguments, QDialog *progress);
}
