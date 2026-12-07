import bb.cascades 1.4

Sheet {
    id: settingsSheet

    signal openLoginRequested()
    signal openPinRequested()
    signal openLogsRequested()
    signal logoutRequested()

    onClosed: {
        settingsSheet.destroy();
    }

    Page {
        titleBar: TitleBar {
            title: "Settings"
            dismissAction: ActionItem {
                title: "Close"
                onTriggered: {
                    settingsSheet.close();
                }
            }
        }

        ScrollView {
            scrollRole: ScrollRole.Main
            scrollViewProperties.scrollMode: ScrollMode.Vertical
            horizontalAlignment: HorizontalAlignment.Fill
            verticalAlignment: VerticalAlignment.Fill

            Container {
                horizontalAlignment: HorizontalAlignment.Fill
                background: Color.create(backend.pageBg)

                Header {
                    title: "Appearance"
                }

                Container {
                    horizontalAlignment: HorizontalAlignment.Fill
                    leftPadding: ui.du(2.0)
                    rightPadding: ui.du(2.0)
                    topPadding: ui.du(1.4)
                    bottomPadding: ui.du(1.4)
                    layout: StackLayout {
                        orientation: LayoutOrientation.LeftToRight
                    }

                    ImageView {
                        imageSource: "asset:///icons/ic_theme.png"
                        filterColor: Color.create("#0084FF")
                        loadEffect: ImageViewLoadEffect.None
                        preferredWidth: ui.du(5.4)
                        preferredHeight: ui.du(5.4)
                        verticalAlignment: VerticalAlignment.Center
                    }

                    Container {
                        leftPadding: ui.du(1.6)
                        layoutProperties: StackLayoutProperties {
                            spaceQuota: 1
                        }
                        verticalAlignment: VerticalAlignment.Center
                        rightPadding: ui.du(1.5)
                        layout: StackLayout {
                            orientation: LayoutOrientation.TopToBottom
                        }
                        Label {
                            text: "Light Mode"
                            topMargin: 0
                            bottomMargin: 0
                            textStyle {
                                base: SystemDefaults.TextStyles.TitleText
                                color: Color.create(backend.primaryText)
                            }
                        }
                        Label {
                            text: "Switch between bright theme and dark OLED theme."
                            multiline: true
                            topMargin: ui.du(0.3)
                            bottomMargin: 0
                            textStyle {
                                base: SystemDefaults.TextStyles.SmallText
                                color: Color.create(backend.secondaryText)
                            }
                        }
                    }

                    ToggleButton {
                        verticalAlignment: VerticalAlignment.Center
                        checked: backend.lightMode
                        onCheckedChanged: {
                            if (checked != backend.lightMode) {
                                backend.setLightMode(checked);
                            }
                        }
                    }
                }

                Container {
                    horizontalAlignment: HorizontalAlignment.Fill
                    leftMargin: ui.du(2.0)
                    rightMargin: ui.du(2.0)
                    preferredHeight: ui.px(1)
                    background: Color.create(backend.dividerColor)
                }

                Container {
                    horizontalAlignment: HorizontalAlignment.Fill
                    leftPadding: ui.du(2.0)
                    rightPadding: ui.du(2.0)
                    topPadding: ui.du(1.4)
                    bottomPadding: ui.du(1.4)
                    layout: StackLayout {
                        orientation: LayoutOrientation.LeftToRight
                    }

                    ImageView {
                        imageSource: "asset:///icons/ic_compact.png"
                        filterColor: Color.create("#0084FF")
                        loadEffect: ImageViewLoadEffect.None
                        preferredWidth: ui.du(5.4)
                        preferredHeight: ui.du(5.4)
                        verticalAlignment: VerticalAlignment.Center
                    }

                    Container {
                        leftPadding: ui.du(1.6)
                        layoutProperties: StackLayoutProperties {
                            spaceQuota: 1
                        }
                        verticalAlignment: VerticalAlignment.Center
                        rightPadding: ui.du(1.5)
                        layout: StackLayout {
                            orientation: LayoutOrientation.TopToBottom
                        }
                        Label {
                            text: "Compact Mode"
                            topMargin: 0
                            bottomMargin: 0
                            textStyle {
                                base: SystemDefaults.TextStyles.TitleText
                                color: Color.create(backend.primaryText)
                            }
                        }
                        Label {
                            text: "Fit more conversations per page on 1:1 screens."
                            multiline: true
                            topMargin: ui.du(0.3)
                            bottomMargin: 0
                            textStyle {
                                base: SystemDefaults.TextStyles.SmallText
                                color: Color.create(backend.secondaryText)
                            }
                        }
                    }

                    ToggleButton {
                        verticalAlignment: VerticalAlignment.Center
                        checked: backend.compactMode
                        onCheckedChanged: {
                            if (checked != backend.compactMode) {
                                backend.setCompactMode(checked);
                            }
                        }
                    }
                }

                Header {
                    title: "Security & Sync"
                }

                Container {
                    horizontalAlignment: HorizontalAlignment.Fill
                    leftPadding: ui.du(2.0)
                    rightPadding: ui.du(2.0)
                    topPadding: ui.du(1.4)
                    bottomPadding: ui.du(1.4)
                    opacity: (backend.loggedIn && backend.e2eeConnected && !backend.historyEnrolled) ? 1.0 : 0.55
                    layout: StackLayout {
                        orientation: LayoutOrientation.LeftToRight
                    }
                    gestureHandlers: [
                        TapHandler {
                            onTapped: {
                                if (backend.loggedIn && backend.e2eeConnected && !backend.historyEnrolled) {
                                    settingsSheet.close();
                                    settingsSheet.openPinRequested();
                                }
                            }
                        }
                    ]

                    ImageView {
                        imageSource: "asset:///icons/ic_key.png"
                        filterColor: Color.create("#0084FF")
                        loadEffect: ImageViewLoadEffect.None
                        preferredWidth: ui.du(5.4)
                        preferredHeight: ui.du(5.4)
                        verticalAlignment: VerticalAlignment.Center
                    }

                    Container {
                        leftPadding: ui.du(1.6)
                        verticalAlignment: VerticalAlignment.Center
                        layoutProperties: StackLayoutProperties {
                            spaceQuota: 1
                        }
                        layout: StackLayout {
                            orientation: LayoutOrientation.TopToBottom
                        }
                        Label {
                            text: "Unlock E2EE History"
                            topMargin: 0
                            bottomMargin: 0
                            textStyle {
                                base: SystemDefaults.TextStyles.TitleText
                                color: Color.create(backend.primaryText)
                            }
                        }
                        Label {
                            text: backend.historyEnrolled ? "Encrypted history unlocked" : "Enter 6-digit PIN to restore encrypted messages"
                            multiline: true
                            topMargin: ui.du(0.3)
                            bottomMargin: 0
                            textStyle {
                                base: SystemDefaults.TextStyles.SmallText
                                color: Color.create(backend.secondaryText)
                            }
                        }
                    }
                }

                Container {
                    horizontalAlignment: HorizontalAlignment.Fill
                    leftMargin: ui.du(2.0)
                    rightMargin: ui.du(2.0)
                    preferredHeight: ui.px(1)
                    background: Color.create(backend.dividerColor)
                }

                Container {
                    horizontalAlignment: HorizontalAlignment.Fill
                    leftPadding: ui.du(2.0)
                    rightPadding: ui.du(2.0)
                    topPadding: ui.du(1.4)
                    bottomPadding: ui.du(1.4)
                    opacity: backend.loggedIn ? 1.0 : 0.45
                    layout: StackLayout {
                        orientation: LayoutOrientation.LeftToRight
                    }
                    gestureHandlers: [
                        TapHandler {
                            onTapped: {
                                if (backend.loggedIn) {
                                    backend.reconnectE2EE();
                                }
                            }
                        }
                    ]

                    ImageView {
                        imageSource: "asset:///icons/ic_refresh.png"
                        filterColor: Color.create("#0084FF")
                        loadEffect: ImageViewLoadEffect.None
                        preferredWidth: ui.du(5.4)
                        preferredHeight: ui.du(5.4)
                        verticalAlignment: VerticalAlignment.Center
                    }

                    Container {
                        leftPadding: ui.du(1.6)
                        verticalAlignment: VerticalAlignment.Center
                        layoutProperties: StackLayoutProperties {
                            spaceQuota: 1
                        }
                        layout: StackLayout {
                            orientation: LayoutOrientation.TopToBottom
                        }
                        Label {
                            text: "Retry E2EE Connection"
                            topMargin: 0
                            bottomMargin: 0
                            textStyle {
                                base: SystemDefaults.TextStyles.TitleText
                                color: Color.create(backend.primaryText)
                            }
                        }
                        Label {
                            text: backend.e2eeStatus.length > 0 ? backend.e2eeStatus : (backend.e2eeConnected ? "Connected" : "Tap to reconnect E2EE sync")
                            multiline: true
                            topMargin: ui.du(0.3)
                            bottomMargin: 0
                            textStyle {
                                base: SystemDefaults.TextStyles.SmallText
                                color: Color.create(backend.secondaryText)
                            }
                        }
                    }
                }

                Header {
                    title: "System & Account"
                }

                Container {
                    horizontalAlignment: HorizontalAlignment.Fill
                    leftPadding: ui.du(2.0)
                    rightPadding: ui.du(2.0)
                    topPadding: ui.du(1.4)
                    bottomPadding: ui.du(1.4)
                    opacity: memoryPatch.busy ? 0.6 : 1.0
                    layout: StackLayout {
                        orientation: LayoutOrientation.LeftToRight
                    }
                    gestureHandlers: [
                        TapHandler {
                            onTapped: {
                                if (!memoryPatch.busy) {
                                    memoryPatch.install();
                                }
                            }
                        }
                    ]

                    ImageView {
                        imageSource: "asset:///icons/ic_settings.png"
                        filterColor: Color.create("#0084FF")
                        loadEffect: ImageViewLoadEffect.None
                        preferredWidth: ui.du(5.4)
                        preferredHeight: ui.du(5.4)
                        verticalAlignment: VerticalAlignment.Center
                    }

                    Container {
                        leftPadding: ui.du(1.6)
                        verticalAlignment: VerticalAlignment.Center
                        layoutProperties: StackLayoutProperties {
                            spaceQuota: 1
                        }
                        layout: StackLayout {
                            orientation: LayoutOrientation.TopToBottom
                        }
                        Label {
                            text: "Headless Memory Patch (128 MB)"
                            topMargin: 0
                            bottomMargin: 0
                            textStyle {
                                base: SystemDefaults.TextStyles.TitleText
                                color: Color.create(backend.primaryText)
                            }
                        }
                        Label {
                            text: memoryPatch.busy
                                ? "Installing patch..."
                                : (memoryPatch.headline.length > 0
                                    ? memoryPatch.headline
                                    : (memoryPatch.installed
                                        ? "Installed (128 MB cap). Tap to reinstall or close app below."
                                        : (memoryPatch.rootAvailable
                                            ? "Stock cap is 30 MB. Tap to install 128 MB root patch."
                                            : "Requires AutoRoot v4 (/var/rootdata/use.root).")))
                            multiline: true
                            topMargin: ui.du(0.3)
                            bottomMargin: 0
                            textStyle {
                                base: SystemDefaults.TextStyles.SmallText
                                color: Color.create(backend.secondaryText)
                            }
                        }
                    }
                }

                Button {
                    text: "Close Messenger10 to Apply"
                    visible: memoryPatch.installed && memoryPatch.rootAvailable && !memoryPatch.busy
                    horizontalAlignment: HorizontalAlignment.Fill
                    leftMargin: ui.du(2.0)
                    rightMargin: ui.du(2.0)
                    topMargin: 0
                    bottomMargin: ui.du(1.2)
                    onClicked: {
                        memoryPatch.closeAll();
                    }
                }

                Container {
                    horizontalAlignment: HorizontalAlignment.Fill
                    leftMargin: ui.du(2.0)
                    rightMargin: ui.du(2.0)
                    preferredHeight: ui.px(1)
                    background: Color.create(backend.dividerColor)
                }

                Container {
                    horizontalAlignment: HorizontalAlignment.Fill
                    leftPadding: ui.du(2.0)
                    rightPadding: ui.du(2.0)
                    topPadding: ui.du(1.4)
                    bottomPadding: ui.du(1.4)
                    layout: StackLayout {
                        orientation: LayoutOrientation.LeftToRight
                    }
                    gestureHandlers: [
                        TapHandler {
                            onTapped: {
                                settingsSheet.close();
                                settingsSheet.openLogsRequested();
                            }
                        }
                    ]

                    ImageView {
                        imageSource: "asset:///icons/ic_logs.png"
                        filterColor: Color.create("#0084FF")
                        loadEffect: ImageViewLoadEffect.None
                        preferredWidth: ui.du(5.4)
                        preferredHeight: ui.du(5.4)
                        verticalAlignment: VerticalAlignment.Center
                    }

                    Container {
                        leftPadding: ui.du(1.6)
                        verticalAlignment: VerticalAlignment.Center
                        layoutProperties: StackLayoutProperties {
                            spaceQuota: 1
                        }
                        layout: StackLayout {
                            orientation: LayoutOrientation.TopToBottom
                        }
                        Label {
                            text: "Diagnostics & Logs"
                            topMargin: 0
                            bottomMargin: 0
                            textStyle {
                                base: SystemDefaults.TextStyles.TitleText
                                color: Color.create(backend.primaryText)
                            }
                        }
                        Label {
                            text: "Inspect daemon and connection logs"
                            multiline: true
                            topMargin: ui.du(0.3)
                            bottomMargin: 0
                            textStyle {
                                base: SystemDefaults.TextStyles.SmallText
                                color: Color.create(backend.secondaryText)
                            }
                        }
                    }
                }

                Container {
                    horizontalAlignment: HorizontalAlignment.Fill
                    leftMargin: ui.du(2.0)
                    rightMargin: ui.du(2.0)
                    preferredHeight: ui.px(1)
                    background: Color.create(backend.dividerColor)
                }

                Container {
                    horizontalAlignment: HorizontalAlignment.Fill
                    leftPadding: ui.du(2.0)
                    rightPadding: ui.du(2.0)
                    topPadding: ui.du(1.4)
                    bottomPadding: ui.du(1.4)
                    layout: StackLayout {
                        orientation: LayoutOrientation.LeftToRight
                    }
                    gestureHandlers: [
                        TapHandler {
                            onTapped: {
                                settingsSheet.close();
                                settingsSheet.openLoginRequested();
                            }
                        }
                    ]

                    ImageView {
                        imageSource: "asset:///icons/ic_account.png"
                        filterColor: Color.create("#0084FF")
                        loadEffect: ImageViewLoadEffect.None
                        preferredWidth: ui.du(5.4)
                        preferredHeight: ui.du(5.4)
                        verticalAlignment: VerticalAlignment.Center
                    }

                    Container {
                        leftPadding: ui.du(1.6)
                        verticalAlignment: VerticalAlignment.Center
                        layoutProperties: StackLayoutProperties {
                            spaceQuota: 1
                        }
                        layout: StackLayout {
                            orientation: LayoutOrientation.TopToBottom
                        }
                        Label {
                            text: "Account"
                            topMargin: 0
                            bottomMargin: 0
                            textStyle {
                                base: SystemDefaults.TextStyles.TitleText
                                color: Color.create(backend.primaryText)
                            }
                        }
                        Label {
                            text: backend.loggedIn && backend.userName.length > 0 ? backend.userName : "Sign in or update cookies"
                            multiline: true
                            topMargin: ui.du(0.3)
                            bottomMargin: 0
                            textStyle {
                                base: SystemDefaults.TextStyles.SmallText
                                color: Color.create(backend.secondaryText)
                            }
                        }
                    }
                }

                Container {
                    horizontalAlignment: HorizontalAlignment.Fill
                    leftMargin: ui.du(2.0)
                    rightMargin: ui.du(2.0)
                    preferredHeight: ui.px(1)
                    background: Color.create(backend.dividerColor)
                }

                Container {
                    horizontalAlignment: HorizontalAlignment.Fill
                    leftPadding: ui.du(2.0)
                    rightPadding: ui.du(2.0)
                    topPadding: ui.du(1.4)
                    bottomPadding: ui.du(1.4)
                    opacity: backend.loggedIn ? 1.0 : 0.45
                    layout: StackLayout {
                        orientation: LayoutOrientation.LeftToRight
                    }
                    gestureHandlers: [
                        TapHandler {
                            onTapped: {
                                if (backend.loggedIn) {
                                    settingsSheet.close();
                                    settingsSheet.logoutRequested();
                                }
                            }
                        }
                    ]

                    ImageView {
                        imageSource: "asset:///icons/ic_logout.png"
                        filterColor: Color.create("#EF4444")
                        loadEffect: ImageViewLoadEffect.None
                        preferredWidth: ui.du(5.4)
                        preferredHeight: ui.du(5.4)
                        verticalAlignment: VerticalAlignment.Center
                    }

                    Container {
                        leftPadding: ui.du(1.6)
                        verticalAlignment: VerticalAlignment.Center
                        layoutProperties: StackLayoutProperties {
                            spaceQuota: 1
                        }
                        layout: StackLayout {
                            orientation: LayoutOrientation.TopToBottom
                        }
                        Label {
                            text: "Log out"
                            topMargin: 0
                            bottomMargin: 0
                            textStyle {
                                base: SystemDefaults.TextStyles.TitleText
                                color: Color.create("#EF4444")
                            }
                        }
                        Label {
                            text: "Clear saved credentials on this device"
                            multiline: true
                            topMargin: ui.du(0.3)
                            bottomMargin: 0
                            textStyle {
                                base: SystemDefaults.TextStyles.SmallText
                                color: Color.create(backend.secondaryText)
                            }
                        }
                    }
                }

                Label {
                    text: "Messenger10 v0.1.0"
                    horizontalAlignment: HorizontalAlignment.Center
                    topMargin: ui.du(2.4)
                    bottomMargin: ui.du(2.4)
                    textStyle {
                        fontSize: FontSize.XSmall
                        color: Color.create(backend.secondaryText)
                    }
                }
            }
        }
    }
}
