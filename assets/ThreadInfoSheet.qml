import bb.cascades 1.4

Sheet {
    id: threadInfoSheet

    signal unlockPinRequested()

    onClosed: {
        threadInfoSheet.destroy();
    }

    Page {
        titleBar: TitleBar {
            title: "Chat Info"
            dismissAction: ActionItem {
                title: "Close"
                onTriggered: {
                    threadInfoSheet.close();
                }
            }
        }

        ScrollView {
            horizontalAlignment: HorizontalAlignment.Fill
            verticalAlignment: VerticalAlignment.Fill

            Container {
                horizontalAlignment: HorizontalAlignment.Fill
                background: Color.create(backend.pageBg)
                leftPadding: ui.du(2.2)
                rightPadding: ui.du(2.2)
                topPadding: ui.du(2.6)
                bottomPadding: ui.du(3.0)
                layout: StackLayout {
                    orientation: LayoutOrientation.TopToBottom
                }

                // Centered Hero Profile Avatar
                Container {
                    horizontalAlignment: HorizontalAlignment.Center
                    preferredWidth: ui.du(14)
                    preferredHeight: ui.du(14)
                    layout: DockLayout {
                    }

                    Container {
                        visible: backend.activeThreadAvatarUrl.length == 0
                        horizontalAlignment: HorizontalAlignment.Fill
                        verticalAlignment: VerticalAlignment.Fill
                        layout: DockLayout {
                        }
                        ImageView {
                            imageSource: "asset:///icons/circle.png"
                            filterColor: backend.activeThreadAvatarBg.length > 0 ? Color.create(backend.activeThreadAvatarBg) : Color.create("#0084FF")
                            loadEffect: ImageViewLoadEffect.None
                            horizontalAlignment: HorizontalAlignment.Fill
                            verticalAlignment: VerticalAlignment.Fill
                        }
                        Label {
                            horizontalAlignment: HorizontalAlignment.Center
                            verticalAlignment: VerticalAlignment.Center
                            text: backend.activeThreadInitials
                            textStyle {
                                fontSize: FontSize.XXLarge
                                fontWeight: FontWeight.Bold
                                color: Color.White
                            }
                        }
                    }

                    Container {
                        visible: backend.activeThreadAvatarUrl.length > 0
                        horizontalAlignment: HorizontalAlignment.Fill
                        verticalAlignment: VerticalAlignment.Fill
                        ImageView {
                            imageSource: backend.activeThreadAvatarUrl
                            loadEffect: ImageViewLoadEffect.None
                            scalingMethod: ScalingMethod.AspectFit
                            horizontalAlignment: HorizontalAlignment.Fill
                            verticalAlignment: VerticalAlignment.Fill
                        }
                    }

                    ImageView {
                        visible: backend.lightMode
                        imageSource: "asset:///icons/avatar_ring.png"
                        filterColor: Color.create("#D1D5DB")
                        loadEffect: ImageViewLoadEffect.None
                        horizontalAlignment: HorizontalAlignment.Fill
                        verticalAlignment: VerticalAlignment.Fill
                    }
                }

                // Thread / Contact Name
                Label {
                    topMargin: ui.du(1.6)
                    horizontalAlignment: HorizontalAlignment.Center
                    text: backend.activeThreadName
                    textFormat: TextFormat.Plain
                    multiline: true
                    textStyle {
                        fontSize: FontSize.XLarge
                        fontWeight: FontWeight.Bold
                        color: Color.create(backend.primaryText)
                    }
                }

                // Encryption / Chat Subtitle
                Container {
                    topMargin: ui.du(0.4)
                    horizontalAlignment: HorizontalAlignment.Center
                    layout: StackLayout {
                        orientation: LayoutOrientation.LeftToRight
                    }

                    Container {
                        visible: backend.activeThreadEncrypted
                        rightPadding: ui.du(0.6)
                        verticalAlignment: VerticalAlignment.Center
                        ImageView {
                            imageSource: "asset:///icons/ic_lock.png"
                            filterColor: Color.create(backend.secondaryText)
                            loadEffect: ImageViewLoadEffect.None
                            preferredWidth: ui.du(2.1)
                            preferredHeight: ui.du(2.1)
                        }
                    }

                    Label {
                        verticalAlignment: VerticalAlignment.Center
                        text: backend.activeThreadEncrypted ? "End-to-end encrypted" : (backend.activeThreadCanCall ? "Messenger Direct Chat" : "Group Conversation")
                        textStyle {
                            fontSize: FontSize.XSmall
                            color: Color.create(backend.secondaryText)
                        }
                    }
                }

                // Quick Actions Row (Messenger style circular buttons)
                Container {
                    topMargin: ui.du(2.4)
                    horizontalAlignment: HorizontalAlignment.Center
                    layout: StackLayout {
                        orientation: LayoutOrientation.LeftToRight
                    }

                    // Call quick action
                    Container {
                        visible: backend.activeThreadCanCall
                        leftPadding: ui.du(1.4)
                        rightPadding: ui.du(1.4)
                        opacity: (backend.connected && !backend.callActive) ? 1.0 : 0.4
                        focusPolicy: FocusPolicy.Key
                        layout: StackLayout {
                            orientation: LayoutOrientation.TopToBottom
                        }
                        gestureHandlers: [
                            TapHandler {
                                onTapped: {
                                    if (backend.connected && !backend.callActive) {
                                        threadInfoSheet.close();
                                        backend.startCall();
                                    }
                                }
                            }
                        ]
                        keyListeners: [
                            KeyListener {
                                onKeyReleased: {
                                    if ((event.key == 13 || event.key == 10) && backend.connected && !backend.callActive) {
                                        threadInfoSheet.close();
                                        backend.startCall();
                                    }
                                }
                            }
                        ]

                        Container {
                            horizontalAlignment: HorizontalAlignment.Center
                            preferredWidth: ui.du(8.2)
                            preferredHeight: ui.du(8.2)
                            layout: DockLayout {
                            }
                            ImageView {
                                imageSource: "asset:///icons/circle.png"
                                filterColor: Color.create("#0084FF")
                                loadEffect: ImageViewLoadEffect.None
                                horizontalAlignment: HorizontalAlignment.Fill
                                verticalAlignment: VerticalAlignment.Fill
                            }
                            ImageView {
                                imageSource: "asset:///icons/ic_call.png"
                                filterColor: Color.White
                                loadEffect: ImageViewLoadEffect.None
                                preferredWidth: ui.du(3.8)
                                preferredHeight: ui.du(3.8)
                                horizontalAlignment: HorizontalAlignment.Center
                                verticalAlignment: VerticalAlignment.Center
                            }
                        }

                        Label {
                            topMargin: ui.du(0.6)
                            horizontalAlignment: HorizontalAlignment.Center
                            text: "Audio"
                            textStyle {
                                fontSize: FontSize.XXSmall
                                color: Color.create(backend.secondaryText)
                            }
                        }
                    }

                    // Load older messages quick action
                    Container {
                        leftPadding: ui.du(1.4)
                        rightPadding: ui.du(1.4)
                        opacity: (!backend.busy && backend.hasMoreHistory) ? 1.0 : 0.4
                        focusPolicy: FocusPolicy.Key
                        layout: StackLayout {
                            orientation: LayoutOrientation.TopToBottom
                        }
                        gestureHandlers: [
                            TapHandler {
                                onTapped: {
                                    if (!backend.busy && backend.hasMoreHistory) {
                                        threadInfoSheet.close();
                                        backend.loadOlderMessages();
                                    }
                                }
                            }
                        ]
                        keyListeners: [
                            KeyListener {
                                onKeyReleased: {
                                    if ((event.key == 13 || event.key == 10) && !backend.busy && backend.hasMoreHistory) {
                                        threadInfoSheet.close();
                                        backend.loadOlderMessages();
                                    }
                                }
                            }
                        ]

                        Container {
                            horizontalAlignment: HorizontalAlignment.Center
                            preferredWidth: ui.du(8.2)
                            preferredHeight: ui.du(8.2)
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
                                imageSource: "asset:///icons/ic_history.png"
                                filterColor: Color.create(backend.primaryText)
                                loadEffect: ImageViewLoadEffect.None
                                preferredWidth: ui.du(3.8)
                                preferredHeight: ui.du(3.8)
                                horizontalAlignment: HorizontalAlignment.Center
                                verticalAlignment: VerticalAlignment.Center
                            }
                        }

                        Label {
                            topMargin: ui.du(0.6)
                            horizontalAlignment: HorizontalAlignment.Center
                            text: "History"
                            textStyle {
                                fontSize: FontSize.XXSmall
                                color: Color.create(backend.secondaryText)
                            }
                        }
                    }

                    // Unlock PIN quick action
                    Container {
                        visible: backend.activeThreadEncrypted && backend.e2eeConnected && !backend.historyEnrolled
                        leftPadding: ui.du(1.4)
                        rightPadding: ui.du(1.4)
                        focusPolicy: FocusPolicy.Key
                        layout: StackLayout {
                            orientation: LayoutOrientation.TopToBottom
                        }
                        gestureHandlers: [
                            TapHandler {
                                onTapped: {
                                    threadInfoSheet.close();
                                    threadInfoSheet.unlockPinRequested();
                                }
                            }
                        ]
                        keyListeners: [
                            KeyListener {
                                onKeyReleased: {
                                    if (event.key == 13 || event.key == 10) {
                                        threadInfoSheet.close();
                                        threadInfoSheet.unlockPinRequested();
                                    }
                                }
                            }
                        ]

                        Container {
                            horizontalAlignment: HorizontalAlignment.Center
                            preferredWidth: ui.du(8.2)
                            preferredHeight: ui.du(8.2)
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
                                imageSource: "asset:///icons/ic_key.png"
                                filterColor: Color.create(backend.primaryText)
                                loadEffect: ImageViewLoadEffect.None
                                preferredWidth: ui.du(3.8)
                                preferredHeight: ui.du(3.8)
                                horizontalAlignment: HorizontalAlignment.Center
                                verticalAlignment: VerticalAlignment.Center
                            }
                        }

                        Label {
                            topMargin: ui.du(0.6)
                            horizontalAlignment: HorizontalAlignment.Center
                            text: "Unlock PIN"
                            textStyle {
                                fontSize: FontSize.XXSmall
                                color: Color.create(backend.secondaryText)
                            }
                        }
                    }
                }

                // Details Card
                Container {
                    topMargin: ui.du(2.6)
                    horizontalAlignment: HorizontalAlignment.Fill
                    layout: DockLayout {
                    }

                    ImageView {
                        imageSource: "asset:///icons/bubble.amd"
                        filterColor: Color.create(backend.surfaceBg)
                        loadEffect: ImageViewLoadEffect.None
                        horizontalAlignment: HorizontalAlignment.Fill
                        verticalAlignment: VerticalAlignment.Fill
                    }

                    Container {
                        horizontalAlignment: HorizontalAlignment.Fill
                        leftPadding: ui.du(1.8)
                        rightPadding: ui.du(1.8)
                        topPadding: ui.du(1.4)
                        bottomPadding: ui.du(1.4)
                        layout: StackLayout {
                            orientation: LayoutOrientation.TopToBottom
                        }

                        // Row 1: Encryption
                        Container {
                            horizontalAlignment: HorizontalAlignment.Fill
                            topPadding: ui.du(0.5)
                            bottomPadding: ui.du(1.0)
                            layout: StackLayout {
                                orientation: LayoutOrientation.LeftToRight
                            }
                            Label {
                                text: "Encryption"
                                layoutProperties: StackLayoutProperties {
                                    spaceQuota: 1
                                }
                                textStyle {
                                    fontSize: FontSize.Small
                                    color: Color.create(backend.primaryText)
                                }
                            }
                            Label {
                                text: backend.activeThreadEncrypted ? (backend.e2eeConnected ? "Active" : (backend.e2eeStatus.length > 0 ? backend.e2eeStatus : "Connecting")) : "Standard"
                                textStyle {
                                    fontSize: FontSize.Small
                                    color: Color.create(backend.secondaryText)
                                }
                            }
                        }

                        Container {
                            horizontalAlignment: HorizontalAlignment.Fill
                            preferredHeight: ui.px(1)
                            background: Color.create(backend.dividerColor)
                        }

                        // Row 2: Chat Type
                        Container {
                            horizontalAlignment: HorizontalAlignment.Fill
                            topPadding: ui.du(1.0)
                            bottomPadding: backend.activeThreadEncrypted ? ui.du(1.0) : ui.du(0.5)
                            layout: StackLayout {
                                orientation: LayoutOrientation.LeftToRight
                            }
                            Label {
                                text: "Conversation"
                                layoutProperties: StackLayoutProperties {
                                    spaceQuota: 1
                                }
                                textStyle {
                                    fontSize: FontSize.Small
                                    color: Color.create(backend.primaryText)
                                }
                            }
                            Label {
                                text: backend.activeThreadCanCall ? "Direct message" : "Group chat"
                                textStyle {
                                    fontSize: FontSize.Small
                                    color: Color.create(backend.secondaryText)
                                }
                            }
                        }

                        // Row 3: Encrypted History (E2EE only)
                        Container {
                            visible: backend.activeThreadEncrypted
                            horizontalAlignment: HorizontalAlignment.Fill
                            layout: StackLayout {
                                orientation: LayoutOrientation.TopToBottom
                            }

                            Container {
                                horizontalAlignment: HorizontalAlignment.Fill
                                preferredHeight: ui.px(1)
                                background: Color.create(backend.dividerColor)
                            }

                            Container {
                                horizontalAlignment: HorizontalAlignment.Fill
                                topPadding: ui.du(1.0)
                                bottomPadding: ui.du(0.5)
                                layout: StackLayout {
                                    orientation: LayoutOrientation.LeftToRight
                                }
                                Label {
                                    text: "Encrypted history"
                                    layoutProperties: StackLayoutProperties {
                                        spaceQuota: 1
                                    }
                                    textStyle {
                                        fontSize: FontSize.Small
                                        color: Color.create(backend.primaryText)
                                    }
                                }
                                Label {
                                    text: backend.historyEnrolled ? "Unlocked" : "PIN required"
                                    textStyle {
                                        fontSize: FontSize.Small
                                        color: Color.create(backend.secondaryText)
                                    }
                                }
                            }
                        }
                    }
                }

                // Retry E2EE action button (E2EE only)
                Container {
                    visible: backend.activeThreadEncrypted
                    topMargin: ui.du(2.0)
                    horizontalAlignment: HorizontalAlignment.Fill
                    Button {
                        horizontalAlignment: HorizontalAlignment.Fill
                        text: "Retry E2EE Connection"
                        onClicked: {
                            backend.reconnectE2EE();
                            threadInfoSheet.close();
                        }
                    }
                }
            }
        }
    }
}
