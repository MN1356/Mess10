import bb.cascades 1.4
import bb.system 1.2

NavigationPane {
    id: nav
    property variant emojiStyle: emojiFontDef.style

    Menu.definition: MenuDefinition {
        helpAction: HelpActionItem {
            title: backend.i18n.info
            imageSource: "asset:///icons/ic_info.png"
            onTriggered: {
                rootPage.openInfo();
            }
        }
        actions: [
            ActionItem {
                title: backend.i18n.logs
                imageSource: "asset:///icons/ic_logs.png"
                onTriggered: {
                    rootPage.openLogs();
                }
            }
        ]
        settingsAction: SettingsActionItem {
            title: backend.i18n.settings
            imageSource: "asset:///icons/ic_settings.png"
            onTriggered: {
                rootPage.openSettings();
            }
        }
    }

    onCreationCompleted: {
        backend.toast.connect(rootPage.showToast);
        backend.callChanged.connect(rootPage.syncCallSheet);
        backend.openThreadRequested.connect(rootPage.openThreadFromNotification);
        Application.setCover(coverDef.createObject());
    }

    onPopTransitionEnded: {
        if (page.boundThreadId == backend.activeThreadId) {
            backend.closeThread();
        }
        page.destroy();
    }

    Page {
        id: rootPage
        property bool searchOpen: false
        property bool callSheetOpen: false

        function showToast(msg) {
            toast.body = msg;
            toast.show();
        }

        function syncCallSheet() {
            if (backend.callActive && !backend.callMinimized && !callSheetOpen) {
                callSheetOpen = true;
                var sheet = callSheetDef.createObject();
                sheet.closed.connect(rootPage.onCallSheetClosed);
                sheet.open();
            }
        }

        function onCallSheetClosed() {
            callSheetOpen = false;
        }

        function openSettings() {
            var sheet = settingsSheetDef.createObject();
            sheet.openLoginRequested.connect(rootPage.openNativeLoginShortcut);
            sheet.openPinRequested.connect(rootPage.openPin);
            sheet.openLogsRequested.connect(rootPage.openLogs);
            sheet.logoutRequested.connect(logoutDialog.show);
            sheet.open();
        }

        function openNativeLoginShortcut() {
            rootPage.openLogin("native");
        }

        function openLogin(mode) {
            var sheet = loginSheetDef.createObject();
            sheet.initMode(mode && mode.length > 0 ? mode : "native");
            sheet.open();
        }

        function openLogs() {
            var sheet = logSheetDef.createObject();
            sheet.open();
        }

        function openInfo() {
            var sheet = aboutSheetDef.createObject();
            sheet.open();
        }

        function openPin() {
            if (backend.historyEnrolled) {
                showToast(backend.i18n.e2eeAlreadyUnlocked);
                return;
            }
            var sheet = pinSheetDef.createObject();
            sheet.open();
        }

        function toggleSearch() {
            searchOpen = !searchOpen;
            if (searchOpen) {
                searchField.requestFocus();
            } else {
                searchField.text = "";
                backend.setThreadFilter("");
            }
        }

        function popChat() {
            nav.pop();
        }

        function openThreadFromNotification(tid, tname, enc) {
            if (!tid || tid.length == 0) {
                return;
            }
            if (nav.top != rootPage) {
                if (backend.activeThreadId == tid) {
                    return;
                }
                nav.pop();
            }
            backend.openThread(tid, tname, enc);
            var page = chatPageDef.createObject();
            page.emojiStyle = nav.emojiStyle;
            page.boundThreadId = tid;
            page.backRequested.connect(rootPage.popChat);
            nav.push(page);
        }

        titleBar: TitleBar {
            title: backend.loggedIn ? (backend.userName.length > 0 ? backend.userName : backend.i18n.chats) : "MessengerX"
            scrollBehavior: TitleBarScrollBehavior.Sticky
        }

        shortcuts: [
            Shortcut {
                key: "s"
                enabled: backend.loggedIn && !rootPage.searchOpen && backend.activeThreadId.length == 0 && nav.top == rootPage
                onTriggered: {
                    rootPage.toggleSearch();
                }
            },
            Shortcut {
                key: "r"
                enabled: backend.loggedIn && !rootPage.searchOpen && backend.activeThreadId.length == 0 && nav.top == rootPage
                onTriggered: {
                    backend.refreshThreads();
                }
            },
            Shortcut {
                key: "t"
                enabled: backend.loggedIn && !rootPage.searchOpen && backend.activeThreadId.length == 0 && nav.top == rootPage
                onTriggered: {
                    threadList.scrollToPosition(ScrollPosition.Beginning, ScrollAnimation.Smooth);
                }
            },
            Shortcut {
                key: "b"
                enabled: backend.loggedIn && !rootPage.searchOpen && backend.activeThreadId.length == 0 && nav.top == rootPage
                onTriggered: {
                    threadList.scrollToPosition(ScrollPosition.End, ScrollAnimation.Smooth);
                }
            }
        ]

        Container {
            horizontalAlignment: HorizontalAlignment.Fill
            verticalAlignment: VerticalAlignment.Fill
            background: Color.create(backend.pageBg)
            layout: StackLayout {
                orientation: LayoutOrientation.TopToBottom
            }

            Container {
                visible: !backend.daemonReady || (backend.loggedIn && (!backend.connected || !backend.e2eeConnected || backend.lastError.length > 0))
                horizontalAlignment: HorizontalAlignment.Fill
                background: backend.lastError.length > 0 ? Color.create(backend.lightMode ? "#FEE2E2" : "#3D1515") : Color.create(backend.surfaceBg)
                leftPadding: ui.du(2)
                rightPadding: ui.du(2)
                topPadding: ui.du(1)
                bottomPadding: ui.du(1)
                layout: StackLayout {
                    orientation: LayoutOrientation.LeftToRight
                }

                ActivityIndicator {
                    running: !backend.daemonReady || (backend.loggedIn && !backend.connected) || (backend.loggedIn && backend.connected && !backend.e2eeConnected)
                    preferredWidth: ui.du(3.4)
                    preferredHeight: ui.du(3.4)
                    verticalAlignment: VerticalAlignment.Center
                }

                Label {
                    leftMargin: ui.du(1)
                    text: backend.statusText
                    multiline: true
                    verticalAlignment: VerticalAlignment.Center
                    layoutProperties: StackLayoutProperties {
                        spaceQuota: 1
                    }
                    textStyle {
                        fontSize: FontSize.XSmall
                        color: backend.lastError.length > 0 ? Color.create(backend.lightMode ? "#B91C1C" : "#FF9E9E") : Color.create(backend.secondaryText)
                    }
                }
            }

            CallBanner {
            }

            Container {
                visible: backend.pendingShareLabel.length > 0 && backend.loggedIn
                horizontalAlignment: HorizontalAlignment.Fill
                background: Color.create(backend.lightMode ? "#E0F2FE" : "#0C2D48")
                leftPadding: ui.du(1.6)
                rightPadding: ui.du(1.4)
                topPadding: ui.du(0.9)
                bottomPadding: ui.du(0.9)
                layout: StackLayout {
                    orientation: LayoutOrientation.LeftToRight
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
                        text: backend.i18n.sharePrefix + backend.pendingShareLabel
                        textFormat: TextFormat.Plain
                        textStyle {
                            fontSize: FontSize.XSmall
                            fontWeight: FontWeight.Bold
                            color: Color.create(backend.primaryText)
                        }
                    }
                    Label {
                        text: backend.i18n.shareToChat
                        textStyle {
                            fontSize: FontSize.XXSmall
                            color: Color.create(backend.secondaryText)
                        }
                    }
                }

                Container {
                    leftPadding: ui.du(1.0)
                    verticalAlignment: VerticalAlignment.Center
                    Button {
                        text: backend.i18n.cancel
                        focusPolicy: FocusPolicy.None
                        onClicked: {
                            backend.clearPendingShare();
                        }
                    }
                }
            }

            Container {
                visible: rootPage.searchOpen && backend.loggedIn
                horizontalAlignment: HorizontalAlignment.Fill
                background: Color.create(backend.surfaceBg)
                leftPadding: ui.du(1.5)
                rightPadding: ui.du(1.5)
                topPadding: ui.du(1)
                bottomPadding: ui.du(1)
                layout: StackLayout {
                    orientation: LayoutOrientation.LeftToRight
                }

                TextField {
                    id: searchField
                    hintText: backend.i18n.searchHint
                    verticalAlignment: VerticalAlignment.Center
                    layoutProperties: StackLayoutProperties {
                        spaceQuota: 1
                    }
                    input {
                        submitKey: SubmitKey.Search
                        flags: TextInputFlag.AutoCorrectionOff | TextInputFlag.PredictionOff
                    }
                    onTextChanging: {
                        backend.setThreadFilter(text);
                    }
                }

                Container {
                    leftPadding: ui.du(1)
                    verticalAlignment: VerticalAlignment.Center
                    Button {
                        text: backend.i18n.done
                        onClicked: {
                            rootPage.toggleSearch();
                        }
                    }
                }
            }

            // Option 4A Welcome screen with direct Sign in & Cookies buttons
            Container {
                visible: backend.daemonReady && !backend.loggedIn
                horizontalAlignment: HorizontalAlignment.Fill
                layoutProperties: StackLayoutProperties {
                    spaceQuota: 1
                }
                leftPadding: ui.du(4)
                rightPadding: ui.du(4)
                topPadding: ui.du(4)
                layout: StackLayout {
                    orientation: LayoutOrientation.TopToBottom
                }

                ImageView {
                    imageSource: "asset:///icons/logo.png"
                    loadEffect: ImageViewLoadEffect.None
                    horizontalAlignment: HorizontalAlignment.Center
                    preferredWidth: ui.du(12)
                    preferredHeight: ui.du(12)
                }

                Label {
                    topMargin: ui.du(1.8)
                    text: "MessengerX"
                    horizontalAlignment: HorizontalAlignment.Center
                    textStyle {
                        fontSize: FontSize.XLarge
                        fontWeight: FontWeight.Bold
                        color: Color.create(backend.primaryText)
                    }
                }

                Label {
                    topMargin: ui.du(0.8)
                    text: backend.i18n.welcomeDesc
                    multiline: true
                    horizontalAlignment: HorizontalAlignment.Center
                    textStyle {
                        fontSize: FontSize.Small
                        color: Color.create(backend.secondaryText)
                    }
                }

                Container {
                    visible: backend.lastError.length > 0
                    horizontalAlignment: HorizontalAlignment.Fill
                    topMargin: ui.du(1.6)
                    leftPadding: ui.du(1.5)
                    rightPadding: ui.du(1.5)
                    topPadding: ui.du(0.9)
                    bottomPadding: ui.du(0.9)
                    background: Color.create(backend.lightMode ? "#FEE2E2" : "#3D1515")
                    Label {
                        text: backend.lastError
                        multiline: true
                        textStyle {
                            fontSize: FontSize.XSmall
                            color: Color.create(backend.lightMode ? "#B91C1C" : "#FF9E9E")
                        }
                    }
                }

                Container {
                    topPadding: ui.du(2.5)
                    horizontalAlignment: HorizontalAlignment.Fill
                    Button {
                        horizontalAlignment: HorizontalAlignment.Fill
                        text: backend.i18n.signIn
                        appearance: ControlAppearance.Primary
                        onClicked: {
                            rootPage.openLogin("native");
                        }
                    }
                }

                Container {
                    topPadding: ui.du(1.0)
                    horizontalAlignment: HorizontalAlignment.Fill
                    Button {
                        horizontalAlignment: HorizontalAlignment.Fill
                        text: backend.i18n.signInCookies
                        onClicked: {
                            rootPage.openLogin("cookies");
                        }
                    }
                }
            }

            // Option 1A Chats list
            Container {
                visible: backend.loggedIn
                horizontalAlignment: HorizontalAlignment.Fill
                layoutProperties: StackLayoutProperties {
                    spaceQuota: 1
                }

                ListView {
                    id: threadList
                    property variant emojiStyle: nav.emojiStyle
                    horizontalAlignment: HorizontalAlignment.Fill
                    verticalAlignment: VerticalAlignment.Fill
                    dataModel: backend.threadsModel

                    listItemComponents: [
                        ListItemComponent {
                            type: ""
                            Container {
                                id: threadRow
                                horizontalAlignment: HorizontalAlignment.Fill
                                preferredHeight: backend.compactMode ? ui.du(9.4) : ui.du(15.6)
                                minHeight: backend.compactMode ? ui.du(9.4) : ui.du(15.6)
                                layout: DockLayout {
                                }

                                Container {
                                    horizontalAlignment: HorizontalAlignment.Fill
                                    verticalAlignment: VerticalAlignment.Fill
                                    leftPadding: backend.compactMode ? ui.du(1.4) : ui.du(2.0)
                                    rightPadding: backend.compactMode ? ui.du(1.4) : ui.du(2.0)
                                    layout: StackLayout {
                                        orientation: LayoutOrientation.LeftToRight
                                    }

                                    Container {
                                        preferredWidth: backend.compactMode ? ui.du(6.8) : ui.du(10.2)
                                        preferredHeight: backend.compactMode ? ui.du(6.8) : ui.du(10.2)
                                        minWidth: backend.compactMode ? ui.du(6.8) : ui.du(10.2)
                                        minHeight: backend.compactMode ? ui.du(6.8) : ui.du(10.2)
                                        verticalAlignment: VerticalAlignment.Center
                                        layout: DockLayout {
                                        }

                                        Container {
                                            visible: !ListItemData.avatar_url || ListItemData.avatar_url.length == 0
                                            horizontalAlignment: HorizontalAlignment.Fill
                                            verticalAlignment: VerticalAlignment.Fill
                                            layout: DockLayout {
                                            }
                                            ImageView {
                                                imageSource: "asset:///icons/circle.png"
                                                filterColor: ListItemData.avatar_bg ? Color.create(ListItemData.avatar_bg) : Color.create("#0084FF")
                                                loadEffect: ImageViewLoadEffect.None
                                                horizontalAlignment: HorizontalAlignment.Fill
                                                verticalAlignment: VerticalAlignment.Fill
                                            }
                                            Label {
                                                horizontalAlignment: HorizontalAlignment.Center
                                                verticalAlignment: VerticalAlignment.Center
                                                text: ListItemData.initials
                                                textStyle {
                                                    fontSize: backend.compactMode ? FontSize.Medium : FontSize.XLarge
                                                    fontWeight: FontWeight.Bold
                                                    color: Color.White
                                                }
                                            }
                                        }

                                        ImageView {
                                            visible: ListItemData.avatar_url && ListItemData.avatar_url.length > 0
                                            imageSource: ListItemData.avatar_url
                                            loadEffect: ImageViewLoadEffect.None
                                            scalingMethod: ScalingMethod.AspectFit
                                            horizontalAlignment: HorizontalAlignment.Fill
                                            verticalAlignment: VerticalAlignment.Fill
                                        }

                                        ImageView {
                                            visible: backend.lightMode
                                            imageSource: "asset:///icons/avatar_ring.png"
                                            filterColor: Color.create("#D1D5DB")
                                            loadEffect: ImageViewLoadEffect.None
                                            horizontalAlignment: HorizontalAlignment.Fill
                                            verticalAlignment: VerticalAlignment.Fill
                                        }

                                        Container {
                                            visible: ListItemData.online
                                            horizontalAlignment: HorizontalAlignment.Right
                                            verticalAlignment: VerticalAlignment.Bottom
                                            preferredWidth: backend.compactMode ? ui.du(2.0) : ui.du(2.8)
                                            preferredHeight: backend.compactMode ? ui.du(2.0) : ui.du(2.8)
                                            layout: DockLayout {
                                            }
                                            ImageView {
                                                imageSource: "asset:///icons/circle.png"
                                                filterColor: Color.create(backend.pageBg)
                                                loadEffect: ImageViewLoadEffect.None
                                                horizontalAlignment: HorizontalAlignment.Fill
                                                verticalAlignment: VerticalAlignment.Fill
                                            }
                                            ImageView {
                                                imageSource: "asset:///icons/circle.png"
                                                filterColor: Color.create("#22C55E")
                                                loadEffect: ImageViewLoadEffect.None
                                                preferredWidth: backend.compactMode ? ui.du(1.4) : ui.du(1.9)
                                                preferredHeight: backend.compactMode ? ui.du(1.4) : ui.du(1.9)
                                                horizontalAlignment: HorizontalAlignment.Center
                                                verticalAlignment: VerticalAlignment.Center
                                            }
                                        }
                                    }

                                    Container {
                                        leftMargin: backend.compactMode ? ui.du(1.4) : ui.du(1.8)
                                        verticalAlignment: VerticalAlignment.Center
                                        layoutProperties: StackLayoutProperties {
                                            spaceQuota: 1
                                        }
                                        layout: StackLayout {
                                            orientation: LayoutOrientation.TopToBottom
                                        }

                                        Container {
                                            horizontalAlignment: HorizontalAlignment.Fill
                                            layout: StackLayout {
                                                orientation: LayoutOrientation.LeftToRight
                                            }

                                            Label {
                                                text: ListItemData.name
                                                multiline: false
                                                topMargin: 0
                                                bottomMargin: 0
                                                rightMargin: ui.du(1.0)
                                                verticalAlignment: VerticalAlignment.Center
                                                layoutProperties: StackLayoutProperties {
                                                    spaceQuota: 1
                                                }
                                                textStyle {
                                                    base: threadRow.ListItem.view.emojiStyle
                                                    fontSize: backend.compactMode ? FontSize.Small : FontSize.Default
                                                    fontWeight: ListItemData.unread_count > 0 ? FontWeight.Bold : FontWeight.Normal
                                                    color: Color.create(backend.primaryText)
                                                }
                                            }

                                            Container {
                                                visible: ListItemData.encrypted
                                                rightMargin: ui.du(0.6)
                                                verticalAlignment: VerticalAlignment.Center
                                                ImageView {
                                                    imageSource: "asset:///icons/ic_lock.png"
                                                    filterColor: Color.create(backend.secondaryText)
                                                    loadEffect: ImageViewLoadEffect.None
                                                    preferredWidth: ui.du(2.2)
                                                    preferredHeight: ui.du(2.2)
                                                }
                                            }

                                            Label {
                                                text: ListItemData.timeLabel
                                                topMargin: 0
                                                bottomMargin: 0
                                                verticalAlignment: VerticalAlignment.Center
                                                textStyle {
                                                    base: SystemDefaults.TextStyles.SubtitleText
                                                    fontSize: backend.compactMode ? FontSize.XXSmall : FontSize.XSmall
                                                    fontWeight: ListItemData.unread_count > 0 ? FontWeight.Bold : FontWeight.Normal
                                                    color: ListItemData.unread_count > 0 ? Color.create("#0084FF") : Color.create(backend.secondaryText)
                                                }
                                            }
                                        }

                                        Container {
                                            topMargin: backend.compactMode ? ui.du(0.25) : ui.du(1.1)
                                            horizontalAlignment: HorizontalAlignment.Fill
                                            layout: StackLayout {
                                                orientation: LayoutOrientation.LeftToRight
                                            }

                                            Label {
                                                text: ListItemData.snippet
                                                multiline: false
                                                topMargin: 0
                                                bottomMargin: 0
                                                verticalAlignment: VerticalAlignment.Center
                                                layoutProperties: StackLayoutProperties {
                                                    spaceQuota: 1
                                                }
                                                textStyle {
                                                    base: threadRow.ListItem.view.emojiStyle
                                                    fontSize: backend.compactMode ? FontSize.XSmall : FontSize.Small
                                                    fontWeight: ListItemData.unread_count > 0 ? FontWeight.Bold : FontWeight.Normal
                                                    color: ListItemData.unread_count > 0 ? Color.create(backend.primaryText) : Color.create(backend.secondaryText)
                                                }
                                            }

                                            Container {
                                                visible: ListItemData.unread_label && ListItemData.unread_label.length > 0
                                                leftMargin: ui.du(0.8)
                                                verticalAlignment: VerticalAlignment.Center
                                                preferredWidth: (ListItemData.unread_label && ListItemData.unread_label.length > 1) ? ui.du(4.6) : ui.du(3.6)
                                                preferredHeight: ui.du(3.6)
                                                layout: DockLayout {
                                                }
                                                ImageView {
                                                    imageSource: (ListItemData.unread_label && ListItemData.unread_label.length > 1) ? "asset:///icons/bubble.amd" : "asset:///icons/circle.png"
                                                    filterColor: Color.create("#0084FF")
                                                    loadEffect: ImageViewLoadEffect.None
                                                    horizontalAlignment: HorizontalAlignment.Fill
                                                    verticalAlignment: VerticalAlignment.Fill
                                                }
                                                Label {
                                                    text: ListItemData.unread_label
                                                    horizontalAlignment: HorizontalAlignment.Center
                                                    verticalAlignment: VerticalAlignment.Center
                                                    topMargin: 0
                                                    bottomMargin: 0
                                                    leftMargin: 0
                                                    rightMargin: 0
                                                    textStyle {
                                                        fontSize: FontSize.XXSmall
                                                        fontWeight: FontWeight.Bold
                                                        textAlign: TextAlign.Center
                                                        color: Color.White
                                                    }
                                                }
                                            }
                                        }
                                    }
                                }

                                Container {
                                    horizontalAlignment: HorizontalAlignment.Fill
                                    verticalAlignment: VerticalAlignment.Bottom
                                    leftMargin: backend.compactMode ? ui.du(9.6) : ui.du(14.0)
                                    rightMargin: backend.compactMode ? ui.du(1.4) : ui.du(2.0)
                                    preferredHeight: ui.px(1)
                                    background: Color.create(backend.dividerColor)
                                }
                            }
                        }
                    ]

                    onTriggered: {
                        var item = dataModel.data(indexPath);
                        if (item) {
                            backend.openThread(item.id, item.name, item.encrypted);
                            var page = chatPageDef.createObject();
                            page.emojiStyle = nav.emojiStyle;
                            page.boundThreadId = item.id;
                            page.backRequested.connect(rootPage.popChat);
                            nav.push(page);
                            if (backend.pendingShareLabel.length > 0) {
                                backend.sendPendingShareToActiveThread();
                            }
                        }
                    }
                }
            }
        }

        actions: [
            ActionItem {
                title: backend.i18n.refresh
                imageSource: "asset:///icons/ic_refresh.png"
                ActionBar.placement: ActionBarPlacement.OnBar
                enabled: backend.loggedIn
                onTriggered: {
                    backend.refreshThreads();
                }
            },
            ActionItem {
                title: backend.i18n.search
                imageSource: "asset:///icons/ic_search.png"
                ActionBar.placement: ActionBarPlacement.Signature
                enabled: backend.loggedIn
                onTriggered: {
                    rootPage.toggleSearch();
                }
            },
            ActionItem {
                title: backend.i18n.loadMore
                imageSource: "asset:///icons/ic_history.png"
                ActionBar.placement: ActionBarPlacement.OnBar
                enabled: backend.loggedIn && !backend.busy
                onTriggered: {
                    backend.loadMoreThreads();
                }
            }
        ]
    }

    attachedObjects: [
        SystemToast {
            id: toast
        },
        SystemDialog {
            id: logoutDialog
            title: backend.i18n.logoutTitle
            body: backend.i18n.logoutBody
            confirmButton.label: backend.i18n.logoutTitle
            cancelButton.label: backend.i18n.cancel
            onFinished: {
                if (result == SystemUiResult.ConfirmButtonSelection) {
                    backend.logout();
                }
            }
        },
        ComponentDefinition {
            id: coverDef
            source: "AppCover.qml"
        },
        ComponentDefinition {
            id: callSheetDef
            source: "CallSheet.qml"
        },
        ComponentDefinition {
            id: loginSheetDef
            source: "LoginSheet.qml"
        },
        ComponentDefinition {
            id: chatPageDef
            source: "ChatPage.qml"
        },
        ComponentDefinition {
            id: logSheetDef
            source: "LogSheet.qml"
        },
        ComponentDefinition {
            id: pinSheetDef
            source: "PinSheet.qml"
        },
        ComponentDefinition {
            id: settingsSheetDef
            source: "SettingsSheet.qml"
        },
        ComponentDefinition {
            id: aboutSheetDef
            source: "AboutSheet.qml"
        },
        TextStyleDefinition {
            id: emojiFontDef
            fontFamily: "MessengerEmoji, sans-serif"
            rules: FontFaceRule {
                source: "asset:///fonts/MessengerEmoji.ttf"
                fontFamily: "MessengerEmoji"
            }
        }
    ]
}
