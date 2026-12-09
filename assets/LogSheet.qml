import bb.cascades 1.4

Sheet {
    id: logSheet

    onCreationCompleted: {
        backend.fetchLogs();
    }

    onClosed: {
        logSheet.destroy();
    }

    Page {
        titleBar: TitleBar {
            title: backend.i18n.logsTitle
            dismissAction: ActionItem {
                title: backend.i18n.close
                onTriggered: {
                    logSheet.close();
                }
            }
            acceptAction: ActionItem {
                title: backend.i18n.refresh
                onTriggered: {
                    backend.fetchLogs();
                }
            }
        }

        Container {
            horizontalAlignment: HorizontalAlignment.Fill
            verticalAlignment: VerticalAlignment.Fill
            background: Color.create(backend.pageBg)

            ScrollView {
                scrollRole: ScrollRole.Main
                scrollViewProperties.scrollMode: ScrollMode.Vertical
                horizontalAlignment: HorizontalAlignment.Fill
                verticalAlignment: VerticalAlignment.Fill

                Container {
                    horizontalAlignment: HorizontalAlignment.Fill
                    background: Color.create(backend.pageBg)
                    leftPadding: ui.du(1.8)
                    rightPadding: ui.du(1.8)
                    topPadding: ui.du(1.6)
                    bottomPadding: ui.du(2)

                    Label {
                        text: backend.debugLogs
                        multiline: true
                        textStyle {
                            fontSize: FontSize.XXSmall
                            color: Color.create(backend.primaryText)
                        }
                    }
                }
            }
        }
    }
}
