#ifndef I18N_H
#define I18N_H

#include <QString>
#include <QVariantMap>

QString normalizeLanguageCode(const QString &raw);
QVariantMap buildI18nMap(const QString &lang);

#endif
