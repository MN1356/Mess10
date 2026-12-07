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
            title: backend.i18n.settingsTitle
            dismissAction: ActionItem {
                title: backend.i18n.close
                onTriggered: {
                    settingsSheet.close();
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
                    bottomPadding: ui.du(3.0)

                    Container {
                        horizontalAlignment: HorizontalAlignment.Fill
                        leftMargin: ui.du(2.0)
                        rightMargin: ui.du(2.0)
                        topMargin: ui.du(1.8)
                        bottomMargin: ui.du(0.8)
                        leftPadding: ui.du(2.0)
                        rightPadding: ui.du(2.0)
                        topPadding: ui.du(1.8)
                        bottomPadding: ui.du(1.8)
                        background: Color.create(backend.surfaceBg)
                        layout: StackLayout {
                            orientation: LayoutOrientation.LeftToRight
                        }
                        gestureHandlers: [
                            TapHandler {
                                onTapped: {
                                    if (!backend.loggedIn) {
                                        settingsSheet.close();
                                        settingsSheet.openLoginRequested();
                                    }
                                }
                            }
                        ]

                        Container {
                            verticalAlignment: VerticalAlignment.Center
                            rightMargin: ui.du(1.8)
                            preferredWidth: ui.du(9.0)
                            preferredHeight: ui.du(9.0)
                            layout: DockLayout {
                            }

                            Container {
                                visible: !backend.loggedIn || backend.userAvatarUrl.length == 0
                                horizontalAlignment: HorizontalAlignment.Fill
                                verticalAlignment: VerticalAlignment.Fill
                                layout: DockLayout {
                                }
                                ImageView {
                                    imageSource: "asset:///icons/circle.png"
                                    filterColor: Color.create(backend.loggedIn ? "#0084FF" : "#6B7280")
                                    loadEffect: ImageViewLoadEffect.None
                                    horizontalAlignment: HorizontalAlignment.Fill
                                    verticalAlignment: VerticalAlignment.Fill
                                }
                                Label {
                                    horizontalAlignment: HorizontalAlignment.Center
                                    verticalAlignment: VerticalAlignment.Center
                                    text: backend.loggedIn ? backend.userInitials : "?"
                                    textStyle {
                                        fontSize: FontSize.Large
                                        fontWeight: FontWeight.Bold
                                        color: Color.White
                                    }
                                }
                            }

                            ImageView {
                                visible: backend.loggedIn && backend.userAvatarUrl.length > 0
                                imageSource: backend.userAvatarUrl
                                loadEffect: ImageViewLoadEffect.None
                                scalingMethod: ScalingMethod.AspectFit
                                horizontalAlignment: HorizontalAlignment.Fill
                                verticalAlignment: VerticalAlignment.Fill
                            }

                            ImageView {
                                visible: backend.lightMode && backend.loggedIn && backend.userAvatarUrl.length > 0
                                imageSource: "asset:///icons/avatar_ring.png"
                                filterColor: Color.create("#D1D5DB")
                                loadEffect: ImageViewLoadEffect.None
                                horizontalAlignment: HorizontalAlignment.Fill
                                verticalAlignment: VerticalAlignment.Fill
                            }

                            Container {
                                visible: backend.loggedIn && backend.connected
                                horizontalAlignment: HorizontalAlignment.Right
                                verticalAlignment: VerticalAlignment.Bottom
                                preferredWidth: ui.du(2.4)
                                preferredHeight: ui.du(2.4)
                                layout: DockLayout {
                                }
                                ImageView {
                                    imageSource: "asset:///icons/circle.png"
                                    filterColor: Color.create(backend.surfaceBg)
                                    loadEffect: ImageViewLoadEffect.None
                                    horizontalAlignment: HorizontalAlignment.Fill
                                    verticalAlignment: VerticalAlignment.Fill
                                }
                                ImageView {
                                    imageSource: "asset:///icons/circle.png"
                                    filterColor: Color.create("#22C55E")
                                    loadEffect: ImageViewLoadEffect.None
                                    horizontalAlignment: HorizontalAlignment.Fill
                                    verticalAlignment: VerticalAlignment.Fill
                                    leftMargin: ui.px(2)
                                    rightMargin: ui.px(2)
                                    topMargin: ui.px(2)
                                    bottomMargin: ui.px(2)
                                }
                            }
                        }

                        Container {
                            layoutProperties: StackLayoutProperties {
                                spaceQuota: 1
                            }
                            verticalAlignment: VerticalAlignment.Center
                            layout: StackLayout {
                                orientation: LayoutOrientation.TopToBottom
                            }
                            Label {
                                text: backend.loggedIn && backend.userName.length > 0 ? backend.userName : backend.i18n.notSignedIn
                                topMargin: 0
                                bottomMargin: 0
                                textStyle {
                                    base: SystemDefaults.TextStyles.TitleText
                                    fontWeight: FontWeight.Bold
                                    color: Color.create(backend.primaryText)
                                }
                            }
                            Label {
                                visible: backend.loggedIn && (backend.userEmail.length > 0 || backend.userId.length > 0)
                                text: backend.userEmail.length > 0 ? backend.userEmail : ("ID: " + backend.userId)
                                topMargin: ui.du(0.2)
                                bottomMargin: 0
                                textStyle {
                                    base: SystemDefaults.TextStyles.SmallText
                                    color: Color.create(backend.secondaryText)
                                }
                            }
                            Label {
                                text: backend.loggedIn ? (backend.connected ? (backend.e2eeConnected ? (backend.historyEnrolled ? (backend.i18n.e2eeConnected + " \u00B7 " + backend.i18n.e2eeUnlocked) : backend.i18n.e2eeConnected) : backend.statusText) : backend.statusText) : backend.i18n.signInOrCookies
                                multiline: true
                                topMargin: ui.du(0.3)
                                bottomMargin: 0
                                textStyle {
                                    base: SystemDefaults.TextStyles.SmallText
                                    color: Color.create(backend.loggedIn && backend.connected ? "#22C55E" : backend.secondaryText)
                                }
                            }
                        }
                    }

                    Header {
                        title: backend.i18n.secGeneral
                    }

                    Container {
                        horizontalAlignment: HorizontalAlignment.Fill
                        leftPadding: ui.du(2.2)
                        rightPadding: ui.du(2.2)
                        topPadding: ui.du(1.4)
                        bottomPadding: ui.du(1.2)

                        DropDown {
                            id: langDropDown
                            title: backend.i18n.language
                            horizontalAlignment: HorizontalAlignment.Fill
                            Option {
                                text: "English"
                                value: "en"
                                selected: backend.language == "en"
                            }
                            Option {
                                text: "Ti\u1EBFng Vi\u1EC7t"
                                value: "vi"
                                selected: backend.language == "vi"
                            }
                            Option {
                                text: "Espa\u00F1ol"
                                value: "es"
                                selected: backend.language == "es"
                            }
                            Option {
                                text: "Fran\u00E7ais"
                                value: "fr"
                                selected: backend.language == "fr"
                            }
                            Option {
                                text: "Deutsch"
                                value: "de"
                                selected: backend.language == "de"
                            }
                            Option {
                                text: "Portugu\u00EAs"
                                value: "pt"
                                selected: backend.language == "pt"
                            }
                            Option {
                                text: "Polski"
                                value: "pl"
                                selected: backend.language == "pl"
                            }
                            Option {
                                text: "Bahasa Indonesia"
                                value: "id"
                                selected: backend.language == "id"
                            }
                            Option {
                                text: "\u0420\u0443\u0441\u0441\u043A\u0438\u0439"
                                value: "ru"
                                selected: backend.language == "ru"
                            }
                            Option {
                                text: "\u7B80\u4F53\u4E2D\u6587"
                                value: "zh"
                                selected: backend.language == "zh"
                            }
                            Option {
                                text: "\u65E5\u672C\u8A9E"
                                value: "ja"
                                selected: backend.language == "ja"
                            }
                            Option {
                                text: "\uD55C\uAD6D\uC5B4"
                                value: "ko"
                                selected: backend.language == "ko"
                            }
                            onSelectedValueChanged: {
                                if (selectedValue && selectedValue != backend.language) {
                                    backend.setLanguage(selectedValue);
                                }
                            }
                        }
                    }

                    Container {
                        horizontalAlignment: HorizontalAlignment.Fill
                        leftMargin: ui.du(2.2)
                        rightMargin: ui.du(2.2)
                        preferredHeight: ui.px(1)
                        background: Color.create(backend.dividerColor)
                    }

                    Container {
                        horizontalAlignment: HorizontalAlignment.Fill
                        leftPadding: ui.du(2.2)
                        rightPadding: ui.du(2.2)
                        topPadding: ui.du(1.5)
                        bottomPadding: ui.du(1.5)
                        layout: StackLayout {
                            orientation: LayoutOrientation.LeftToRight
                        }

                        Container {
                            layoutProperties: StackLayoutProperties {
                                spaceQuota: 1
                            }
                            verticalAlignment: VerticalAlignment.Center
                            rightPadding: ui.du(1.5)
                            layout: StackLayout {
                                orientation: LayoutOrientation.TopToBottom
                            }
                            Label {
                                text: backend.i18n.lightMode
                                topMargin: 0
                                bottomMargin: 0
                                textStyle {
                                    base: SystemDefaults.TextStyles.TitleText
                                    color: Color.create(backend.primaryText)
                                }
                            }
                            Label {
                                text: backend.i18n.lightModeDesc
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
                        leftMargin: ui.du(2.2)
                        rightMargin: ui.du(2.2)
                        preferredHeight: ui.px(1)
                        background: Color.create(backend.dividerColor)
                    }

                    Container {
                        horizontalAlignment: HorizontalAlignment.Fill
                        leftPadding: ui.du(2.2)
                        rightPadding: ui.du(2.2)
                        topPadding: ui.du(1.5)
                        bottomPadding: ui.du(1.5)
                        layout: StackLayout {
                            orientation: LayoutOrientation.LeftToRight
                        }

                        Container {
                            layoutProperties: StackLayoutProperties {
                                spaceQuota: 1
                            }
                            verticalAlignment: VerticalAlignment.Center
                            rightPadding: ui.du(1.5)
                            layout: StackLayout {
                                orientation: LayoutOrientation.TopToBottom
                            }
                            Label {
                                text: backend.i18n.compactMode
                                topMargin: 0
                                bottomMargin: 0
                                textStyle {
                                    base: SystemDefaults.TextStyles.TitleText
                                    color: Color.create(backend.primaryText)
                                }
                            }
                            Label {
                                text: backend.i18n.compactModeDesc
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
                        title: backend.i18n.secAccountSecurity
                    }

                    Container {
                        horizontalAlignment: HorizontalAlignment.Fill
                        leftPadding: ui.du(2.2)
                        rightPadding: ui.du(2.2)
                        topPadding: ui.du(1.5)
                        bottomPadding: ui.du(1.5)
                        opacity: (backend.loggedIn && backend.e2eeConnected && !backend.historyEnrolled) ? 1.0 : 0.55
                        layout: StackLayout {
                            orientation: LayoutOrientation.TopToBottom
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

                        Label {
                            text: backend.i18n.unlockE2ee
                            topMargin: 0
                            bottomMargin: 0
                            textStyle {
                                base: SystemDefaults.TextStyles.TitleText
                                color: Color.create(backend.primaryText)
                            }
                        }
                        Label {
                            text: backend.historyEnrolled ? backend.i18n.e2eeUnlocked : backend.i18n.e2eePinDesc
                            multiline: true
                            topMargin: ui.du(0.3)
                            bottomMargin: 0
                            textStyle {
                                base: SystemDefaults.TextStyles.SmallText
                                color: Color.create(backend.secondaryText)
                            }
                        }
                    }

                    Container {
                        horizontalAlignment: HorizontalAlignment.Fill
                        leftMargin: ui.du(2.2)
                        rightMargin: ui.du(2.2)
                        preferredHeight: ui.px(1)
                        background: Color.create(backend.dividerColor)
                    }

                    Container {
                        horizontalAlignment: HorizontalAlignment.Fill
                        leftPadding: ui.du(2.2)
                        rightPadding: ui.du(2.2)
                        topPadding: ui.du(1.5)
                        bottomPadding: ui.du(1.5)
                        opacity: backend.loggedIn ? 1.0 : 0.45
                        layout: StackLayout {
                            orientation: LayoutOrientation.TopToBottom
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

                        Label {
                            text: backend.i18n.retryE2ee
                            topMargin: 0
                            bottomMargin: 0
                            textStyle {
                                base: SystemDefaults.TextStyles.TitleText
                                color: Color.create(backend.primaryText)
                            }
                        }
                        Label {
                            text: backend.e2eeStatus.length > 0 ? backend.e2eeStatus : (backend.e2eeConnected ? backend.i18n.e2eeConnected : backend.i18n.e2eeTapReconnect)
                            multiline: true
                            topMargin: ui.du(0.3)
                            bottomMargin: 0
                            textStyle {
                                base: SystemDefaults.TextStyles.SmallText
                                color: Color.create(backend.secondaryText)
                            }
                        }
                    }

                    Container {
                        horizontalAlignment: HorizontalAlignment.Fill
                        leftMargin: ui.du(2.2)
                        rightMargin: ui.du(2.2)
                        preferredHeight: ui.px(1)
                        background: Color.create(backend.dividerColor)
                    }

                    Container {
                        horizontalAlignment: HorizontalAlignment.Fill
                        leftPadding: ui.du(2.2)
                        rightPadding: ui.du(2.2)
                        topPadding: ui.du(1.5)
                        bottomPadding: ui.du(1.5)
                        opacity: backend.loggedIn ? 1.0 : 0.45
                        layout: StackLayout {
                            orientation: LayoutOrientation.TopToBottom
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

                        Label {
                            text: backend.i18n.signOut
                            topMargin: 0
                            bottomMargin: 0
                            textStyle {
                                base: SystemDefaults.TextStyles.TitleText
                                color: Color.create("#EF4444")
                            }
                        }
                        Label {
                            text: backend.i18n.signOutDesc
                            multiline: true
                            topMargin: ui.du(0.3)
                            bottomMargin: 0
                            textStyle {
                                base: SystemDefaults.TextStyles.SmallText
                                color: Color.create(backend.secondaryText)
                            }
                        }
                    }

                    Header {
                        title: backend.i18n.secSystem
                    }

                    Container {
                        horizontalAlignment: HorizontalAlignment.Fill
                        leftPadding: ui.du(2.2)
                        rightPadding: ui.du(2.2)
                        topPadding: ui.du(1.5)
                        bottomPadding: ui.du(1.5)
                        opacity: memoryPatch.busy ? 0.6 : 1.0
                        layout: StackLayout {
                            orientation: LayoutOrientation.TopToBottom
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

                        Label {
                            text: backend.i18n.headlessPatchTitle
                            topMargin: 0
                            bottomMargin: 0
                            textStyle {
                                base: SystemDefaults.TextStyles.TitleText
                                color: Color.create(backend.primaryText)
                            }
                        }
                        Label {
                            text: memoryPatch.busy
                                ? backend.i18n.headlessPatchInstalling
                                : (memoryPatch.headline.length > 0
                                    ? memoryPatch.headline
                                    : (memoryPatch.installed
                                        ? backend.i18n.headlessPatchInstalled
                                        : (memoryPatch.rootAvailable
                                            ? backend.i18n.headlessPatchStock
                                            : backend.i18n.headlessPatchNoRoot)))
                            multiline: true
                            topMargin: ui.du(0.3)
                            bottomMargin: 0
                            textStyle {
                                base: SystemDefaults.TextStyles.SmallText
                                color: (!memoryPatch.busy && memoryPatch.headline.length == 0 && memoryPatch.installed)
                                    ? Color.create("#22C55E")
                                    : Color.create(backend.secondaryText)
                            }
                        }
                    }

                    Button {
                        text: backend.i18n.closeToApply
                        visible: memoryPatch.installed && memoryPatch.rootAvailable && !memoryPatch.busy
                        horizontalAlignment: HorizontalAlignment.Fill
                        leftMargin: ui.du(2.2)
                        rightMargin: ui.du(2.2)
                        topMargin: 0
                        bottomMargin: ui.du(1.2)
                        onClicked: {
                            memoryPatch.closeAll();
                        }
                    }

                    Container {
                        horizontalAlignment: HorizontalAlignment.Fill
                        leftMargin: ui.du(2.2)
                        rightMargin: ui.du(2.2)
                        preferredHeight: ui.px(1)
                        background: Color.create(backend.dividerColor)
                    }

                    Container {
                        horizontalAlignment: HorizontalAlignment.Fill
                        leftPadding: ui.du(2.2)
                        rightPadding: ui.du(2.2)
                        topPadding: ui.du(1.5)
                        bottomPadding: ui.du(1.5)
                        layout: StackLayout {
                            orientation: LayoutOrientation.TopToBottom
                        }
                        gestureHandlers: [
                            TapHandler {
                                onTapped: {
                                    settingsSheet.close();
                                    settingsSheet.openLogsRequested();
                                }
                            }
                        ]

                        Label {
                            text: backend.i18n.diagnosticsLogs
                            topMargin: 0
                            bottomMargin: 0
                            textStyle {
                                base: SystemDefaults.TextStyles.TitleText
                                color: Color.create(backend.primaryText)
                            }
                        }
                        Label {
                            text: backend.i18n.diagnosticsLogsDesc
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
            }
        }
    }
}
