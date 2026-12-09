import bb.cascades 1.4

Page {
    id: systemPage
    property variant sheet

    titleBar: TitleBar {
        title: backend.i18n.secSystem
    }

    ScrollView {
        scrollRole: ScrollRole.Main
        scrollViewProperties.scrollMode: ScrollMode.Vertical
        horizontalAlignment: HorizontalAlignment.Fill
        verticalAlignment: VerticalAlignment.Fill

        Container {
            horizontalAlignment: HorizontalAlignment.Fill
            bottomPadding: ui.du(2.5)

            StandardListItem {
                imageSource: "asset:///icons/ic_settings.png"
                title: backend.i18n.headlessPatchTitle
                description: memoryPatch.busy
                    ? backend.i18n.headlessPatchInstalling
                    : (memoryPatch.headline.length > 0
                        ? memoryPatch.headline
                        : (memoryPatch.installed
                            ? backend.i18n.headlessPatchInstalled
                            : (memoryPatch.rootAvailable
                                ? backend.i18n.headlessPatchStock
                                : backend.i18n.headlessPatchNoRoot)))
                enabled: !memoryPatch.busy
                gestureHandlers: [
                    TapHandler {
                        onTapped: {
                            if (!memoryPatch.busy) {
                                memoryPatch.install();
                            }
                        }
                    }
                ]
            }

            Container {
                visible: memoryPatch.installed && memoryPatch.rootAvailable && !memoryPatch.busy
                horizontalAlignment: HorizontalAlignment.Fill
                topPadding: ui.du(1.0)
                bottomPadding: ui.du(1.0)
                leftPadding: ui.du(2.0)
                rightPadding: ui.du(2.0)
                Button {
                    text: backend.i18n.closeToApply
                    horizontalAlignment: HorizontalAlignment.Fill
                    onClicked: {
                        memoryPatch.closeAll();
                    }
                }
            }

            StandardListItem {
                imageSource: "asset:///icons/ic_logs.png"
                title: backend.i18n.diagnosticsLogs
                description: backend.i18n.diagnosticsLogsDesc
                gestureHandlers: [
                    TapHandler {
                        onTapped: {
                            if (systemPage.sheet) {
                                systemPage.sheet.close();
                                systemPage.sheet.openLogsRequested();
                            }
                        }
                    }
                ]
            }
        }
    }
}