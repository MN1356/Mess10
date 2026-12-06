import bb.cascades 1.4

Sheet {
    id: callSheet

    onCreationCompleted: {
        backend.callChanged.connect(callSheet.checkClose);
    }

    function checkClose() {
        if (!backend.callActive || backend.callMinimized) {
            callSheet.close();
        }
    }

    function callerInitial() {
        var n = backend.callCallerName;
        if (n && n.length > 0) {
            return n.substring(0, 1).toUpperCase();
        }
        return "?";
    }

    onClosed: {
        callSheet.destroy();
    }

    Page {
        Container {
            horizontalAlignment: HorizontalAlignment.Fill
            verticalAlignment: VerticalAlignment.Fill
            background: Color.create(backend.pageBg)
            leftPadding: ui.du(2.5)
            rightPadding: ui.du(2.5)
            topPadding: ui.du(2)
            bottomPadding: ui.du(2.5)
            layout: DockLayout {
            }

            // Top row: E2EE lock + call badge + Minimize button
            Container {
                horizontalAlignment: HorizontalAlignment.Fill
                verticalAlignment: VerticalAlignment.Top
                layout: StackLayout {
                    orientation: LayoutOrientation.LeftToRight
                }

                ImageView {
                    imageSource: "asset:///icons/ic_lock.png"
                    filterColor: Color.create(backend.secondaryText)
                    loadEffect: ImageViewLoadEffect.None
                    preferredWidth: ui.du(2.4)
                    preferredHeight: ui.du(2.4)
                    verticalAlignment: VerticalAlignment.Center
                }

                Label {
                    leftMargin: ui.du(0.8)
                    text: backend.callType == "video" ? "Messenger Video" : "Messenger Voice"
                    verticalAlignment: VerticalAlignment.Center
                    layoutProperties: StackLayoutProperties {
                        spaceQuota: 1
                    }
                    textStyle {
                        fontSize: FontSize.Small
                        color: Color.create(backend.secondaryText)
                    }
                }

                Button {
                    text: "Minimize"
                    onClicked: {
                        backend.setCallMinimized(true);
                        callSheet.close();
                    }
                }
            }

            // Center: halo + circular avatar, name, state + timer
            Container {
                horizontalAlignment: HorizontalAlignment.Center
                verticalAlignment: VerticalAlignment.Center
                layout: StackLayout {
                    orientation: LayoutOrientation.TopToBottom
                }

                Container {
                    horizontalAlignment: HorizontalAlignment.Center
                    preferredWidth: ui.du(24)
                    preferredHeight: ui.du(24)
                    layout: DockLayout {
                    }

                    ImageView {
                        imageSource: "asset:///icons/call_halo.png"
                        loadEffect: ImageViewLoadEffect.None
                        horizontalAlignment: HorizontalAlignment.Fill
                        verticalAlignment: VerticalAlignment.Fill
                    }

                    Container {
                        horizontalAlignment: HorizontalAlignment.Center
                        verticalAlignment: VerticalAlignment.Center
                        preferredWidth: ui.du(15)
                        preferredHeight: ui.du(15)
                        layout: DockLayout {
                        }

                        ImageView {
                            imageSource: "asset:///icons/circle.png"
                            filterColor: backend.callState == "connected" ? Color.create("#188038") : Color.create("#0084FF")
                            loadEffect: ImageViewLoadEffect.None
                            horizontalAlignment: HorizontalAlignment.Fill
                            verticalAlignment: VerticalAlignment.Fill
                        }

                        Label {
                            horizontalAlignment: HorizontalAlignment.Center
                            verticalAlignment: VerticalAlignment.Center
                            text: callSheet.callerInitial()
                            textStyle {
                                fontSize: FontSize.XXLarge
                                fontWeight: FontWeight.Bold
                                color: Color.White
                            }
                        }
                    }
                }

                Label {
                    topMargin: ui.du(1)
                    horizontalAlignment: HorizontalAlignment.Center
                    text: backend.callCallerName
                    multiline: true
                    textStyle {
                        fontSize: FontSize.XLarge
                        fontWeight: FontWeight.Bold
                        color: Color.create(backend.primaryText)
                    }
                }

                Label {
                    topMargin: ui.du(0.6)
                    horizontalAlignment: HorizontalAlignment.Center
                    text: backend.callState == "ringing" ? ("Incoming " + backend.callType + " call") :
                          backend.callState == "calling" ? "Calling..." :
                          backend.callState == "ringing_out" ? "Ringing..." :
                          backend.callState == "connecting" ? "Connecting..." :
                          ("In call · " + (backend.callDurationText.length > 0 ? backend.callDurationText : "00:00"))
                    textStyle {
                        fontSize: FontSize.Medium
                        color: backend.callState == "connected" ? Color.create("#22C55E") : Color.create("#0084FF")
                    }
                }
            }

            // Bottom: incoming (Answer/Decline) or active (Mute/Speaker/End)
            Container {
                horizontalAlignment: HorizontalAlignment.Fill
                verticalAlignment: VerticalAlignment.Bottom
                layout: StackLayout {
                    orientation: LayoutOrientation.TopToBottom
                }

                Container {
                    visible: backend.callState == "ringing"
                    horizontalAlignment: HorizontalAlignment.Fill
                    layout: StackLayout {
                        orientation: LayoutOrientation.LeftToRight
                    }

                    Container {
                        rightPadding: ui.du(1)
                        layoutProperties: StackLayoutProperties {
                            spaceQuota: 1
                        }
                        Button {
                            text: "Answer"
                            appearance: ControlAppearance.Primary
                            horizontalAlignment: HorizontalAlignment.Fill
                            onClicked: {
                                backend.acceptCall();
                            }
                        }
                    }

                    Container {
                        leftPadding: ui.du(1)
                        layoutProperties: StackLayoutProperties {
                            spaceQuota: 1
                        }
                        Button {
                            text: "Decline"
                            horizontalAlignment: HorizontalAlignment.Fill
                            onClicked: {
                                backend.hangupCall();
                            }
                        }
                    }
                }

                Container {
                    visible: backend.callState != "ringing"
                    horizontalAlignment: HorizontalAlignment.Fill
                    layout: StackLayout {
                        orientation: LayoutOrientation.LeftToRight
                    }

                    Container {
                        visible: backend.callState == "connected"
                        rightPadding: ui.du(0.8)
                        layoutProperties: StackLayoutProperties {
                            spaceQuota: 1
                        }
                        Button {
                            text: backend.callMuted ? "Unmute" : "Mute"
                            horizontalAlignment: HorizontalAlignment.Fill
                            onClicked: {
                                backend.toggleMute();
                            }
                        }
                    }

                    Container {
                        visible: backend.callState == "connected"
                        rightPadding: ui.du(0.8)
                        layoutProperties: StackLayoutProperties {
                            spaceQuota: 1
                        }
                        Button {
                            text: backend.callSpeaker ? "Earpiece" : "Speaker"
                            horizontalAlignment: HorizontalAlignment.Fill
                            onClicked: {
                                backend.toggleSpeaker();
                            }
                        }
                    }

                    Container {
                        layoutProperties: StackLayoutProperties {
                            spaceQuota: 1
                        }
                        Button {
                            text: "End"
                            horizontalAlignment: HorizontalAlignment.Fill
                            onClicked: {
                                backend.hangupCall();
                            }
                        }
                    }
                }
            }
        }
    }
}
