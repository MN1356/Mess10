import bb.cascades 1.4

Sheet {
    id: aboutSheet

    onClosed: {
        aboutSheet.destroy();
    }

    Page {
        titleBar: TitleBar {
            title: backend.language == "vi" ? "Gi\u1EDBi thi\u1EC7u & Ghi c\u00F4ng" : "About & Credits"
            dismissAction: ActionItem {
                title: backend.i18n.close
                onTriggered: {
                    aboutSheet.close();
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
                    leftPadding: ui.du(2.4)
                    rightPadding: ui.du(2.4)
                    topPadding: ui.du(2.2)
                    bottomPadding: ui.du(3.5)

                    // App Header
                    Container {
                        layout: StackLayout {
                            orientation: LayoutOrientation.LeftToRight
                        }
                        horizontalAlignment: HorizontalAlignment.Fill

                        Container {
                            layoutProperties: StackLayoutProperties {
                                spaceQuota: 1
                            }
                            verticalAlignment: VerticalAlignment.Center
                            rightMargin: ui.du(1.5)
                            layout: StackLayout {
                                orientation: LayoutOrientation.TopToBottom
                            }

                            Label {
                                text: "MessengerX"
                                topMargin: 0
                                bottomMargin: 0
                                textStyle {
                                    base: SystemDefaults.TextStyles.BigText
                                    fontWeight: FontWeight.Bold
                                    color: Color.create(backend.primaryText)
                                }
                            }
                            Label {
                                text: (backend.language == "vi" ? "Phi\u00EAn b\u1EA3n: " : "Version: ") + backend.appVersion
                                topMargin: ui.du(0.4)
                                bottomMargin: 0
                                textStyle {
                                    base: SystemDefaults.TextStyles.SmallText
                                    color: Color.create(backend.secondaryText)
                                }
                            }
                            Label {
                                text: (backend.language == "vi" ? "Thi\u1EBFt b\u1ECB: " : "Device: ") + backend.deviceModel
                                topMargin: ui.du(0.2)
                                bottomMargin: 0
                                textStyle {
                                    base: SystemDefaults.TextStyles.SmallText
                                    color: Color.create(backend.secondaryText)
                                }
                            }
                            Label {
                                text: (backend.language == "vi" ? "Gi\u1EA5y ph\u00E9p: " : "License: ") + "GNU AGPLv3"
                                topMargin: ui.du(0.2)
                                bottomMargin: 0
                                textStyle {
                                    base: SystemDefaults.TextStyles.SmallText
                                    color: Color.create(backend.secondaryText)
                                }
                            }
                            Label {
                                text: ((backend.loggedIn && backend.userName.length > 0) ? backend.userName : backend.i18n.notSignedIn)
                                    + " \u00B7 "
                                    + (backend.connected ? backend.i18n.connected : backend.i18n.offline)
                                    + " \u00B7 E2EE: "
                                    + (backend.e2eeConnected ? backend.i18n.active : backend.i18n.inactive)
                                multiline: true
                                topMargin: ui.du(0.4)
                                bottomMargin: 0
                                textStyle {
                                    fontSize: FontSize.XSmall
                                    color: Color.create(backend.connected ? "#22C55E" : backend.secondaryText)
                                }
                            }
                        }

                        ImageView {
                            imageSource: "asset:///icons/logo.png"
                            loadEffect: ImageViewLoadEffect.None
                            scalingMethod: ScalingMethod.AspectFit
                            preferredWidth: ui.du(12)
                            preferredHeight: ui.du(12)
                            verticalAlignment: VerticalAlignment.Center
                            horizontalAlignment: HorizontalAlignment.Right
                        }
                    }

                    Container {
                        horizontalAlignment: HorizontalAlignment.Fill
                        topMargin: ui.du(1.8)
                        bottomMargin: ui.du(1.5)
                        preferredHeight: ui.px(1)
                        background: Color.create(backend.dividerColor)
                    }

                    // Description
                    Label {
                        text: backend.language == "vi"
                            ? "MessengerX l\u00E0 \u1EE9ng d\u1EE5ng Messenger thu\u1EA7n C++/QML + Go cho BlackBerry 10 \u2014 h\u1ED7 tr\u1EE3 nh\u1EAFn tin th\u01B0\u1EDDng & m\u00E3 ho\u00E1 \u0111\u1EA7u cu\u1ED1i (E2EE), kh\u00F4i ph\u1EE5c l\u1ECBch s\u1EED b\u1EB1ng m\u00E3 PIN, g\u1ECDi tho\u1EA1i & video E2EE hai chi\u1EC1u, t\u00EDch h\u1EE3p BlackBerry Hub, ch\u1EA1y n\u1EC1n Headless v\u00E0 \u0111a ng\u00F4n ng\u1EEF."
                            : "MessengerX is a native C++/QML + Go Messenger client for BlackBerry 10 \u2014 supporting standard & E2EE chats, PIN encrypted history restore, bidirectional E2EE voice & video calls, BlackBerry Hub integration, Headless background service, media/voice notes, and multi-language UI."
                        multiline: true
                        topMargin: 0
                        bottomMargin: 0
                        textStyle {
                            base: SystemDefaults.TextStyles.SmallText
                            lineHeight: 1.25
                            color: Color.create(backend.primaryText)
                        }
                    }

                    Container {
                        horizontalAlignment: HorizontalAlignment.Fill
                        topMargin: ui.du(1.8)
                        bottomMargin: ui.du(1.5)
                        preferredHeight: ui.px(1)
                        background: Color.create(backend.dividerColor)
                    }

                    // Credits & Contributors
                    Label {
                        text: backend.language == "vi" ? "Ghi c\u00F4ng & \u0110\u00F3ng g\u00F3p" : "Credits & Contributors"
                        topMargin: 0
                        bottomMargin: ui.du(0.9)
                        textStyle {
                            base: SystemDefaults.TextStyles.SubtitleText
                            fontWeight: FontWeight.Bold
                            color: Color.create("#0084FF")
                        }
                    }

                    Label {
                        text: backend.language == "vi"
                            ? "\u2022 Nhatu3rn (MessengerX): Giao di\u1EC7n Cascades, daemon Go QNX ARM, t\u00EDch h\u1EE3p BlackBerry Hub & Headless, b\u1ED9 x\u1EED l\u00FD \u00E2m thanh & video VoIP v\u00E0 h\u1ED7 tr\u1EE3 E2EE/cu\u1ED9c g\u1ECDi."
                            : "\u2022 Nhatu3rn (MessengerX): Cascades UI, Go QNX ARM daemon, BlackBerry Hub & Headless integration, native VoIP audio/video engine, and E2EE/calling support."
                        multiline: true
                        topMargin: 0
                        bottomMargin: ui.du(0.8)
                        textStyle {
                            base: SystemDefaults.TextStyles.SmallText
                            lineHeight: 1.25
                            color: Color.create(backend.primaryText)
                        }
                    }

                    Label {
                        text: backend.language == "vi"
                            ? "\u2022 mautrix-meta / messagix & whatsmeow: Giao th\u1EE9c Meta Lightspeed/MQTT, truy\u1EC1n t\u1EA3i E2EE Armadillo v\u00E0 kh\u00F4i ph\u1EE5c sao l\u01B0u Vesta."
                            : "\u2022 mautrix-meta / messagix & whatsmeow: Meta Lightspeed/MQTT protocol, E2EE Armadillo transport, and Vesta encrypted backup recovery."
                        multiline: true
                        topMargin: 0
                        bottomMargin: ui.du(0.8)
                        textStyle {
                            base: SystemDefaults.TextStyles.SmallText
                            lineHeight: 1.25
                            color: Color.create(backend.primaryText)
                        }
                    }

                    Label {
                        text: backend.language == "vi"
                            ? "\u2022 XIAZY (go-qnx): B\u1ED9 bi\u00EAn d\u1ECBch v\u00E0 runtime Go cho QNX 6.6 / BlackBerry 10 ARMv7, gi\u00FAp ch\u1EA1y tr\u1EF1c ti\u1EBFp daemon Go tr\u00EAn thi\u1EBFt b\u1ECB BB10."
                            : "\u2022 XIAZY (go-qnx): Go compiler and runtime port for QNX 6.6 / BlackBerry 10 ARMv7, enabling the native Go daemon on BB10."
                        multiline: true
                        topMargin: 0
                        bottomMargin: ui.du(0.8)
                        textStyle {
                            base: SystemDefaults.TextStyles.SmallText
                            lineHeight: 1.25
                            color: Color.create(backend.primaryText)
                        }
                    }

                    Label {
                        text: backend.language == "vi"
                            ? "\u2022 C\u1ED9ng \u0111\u1ED3ng BB10: Th\u1EED nghi\u1EC7m, g\u00F3p \u00FD v\u00E0 t\u1ED1i \u01B0u tr\u00EAn Q10, Classic (Q20), Passport."
                            : "\u2022 BB10 Community: Testing, feedback, and Q10/Classic/Passport device support."
                        multiline: true
                        topMargin: 0
                        bottomMargin: 0
                        textStyle {
                            base: SystemDefaults.TextStyles.SmallText
                            lineHeight: 1.25
                            color: Color.create(backend.primaryText)
                        }
                    }

                    Container {
                        horizontalAlignment: HorizontalAlignment.Fill
                        topMargin: ui.du(1.8)
                        bottomMargin: ui.du(1.5)
                        preferredHeight: ui.px(1)
                        background: Color.create(backend.dividerColor)
                    }

                    // License & Open-Source Libraries
                    Label {
                        text: backend.language == "vi" ? "Gi\u1EA5y ph\u00E9p & Th\u01B0 vi\u1EC7n M\u00E3 ngu\u1ED3n m\u1EDF" : "License & Open-Source Libraries"
                        topMargin: 0
                        bottomMargin: ui.du(0.9)
                        textStyle {
                            base: SystemDefaults.TextStyles.SubtitleText
                            fontWeight: FontWeight.Bold
                            color: Color.create("#0084FF")
                        }
                    }

                    Label {
                        text: "\u2022 MessengerX \u2014 GNU AGPLv3 (AGPL-3.0-or-later)\n"
                            + "\u2022 mautrix-meta / messagix (AGPL-3.0-or-later) \u2014 Meta Lightspeed/MQTT & Vesta backup\n"
                            + "\u2022 whatsmeow (MPL-2.0) \u2014 E2EE Armadillo / Signal protocol\n"
                            + "\u2022 Pion WebRTC (MIT) \u2014 WebRTC ICE/DTLS/SRTP media transport\n"
                            + "\u2022 libopus & SpeexDSP (BSD-3-Clause) \u2014 VoIP audio codec, AEC & noise suppression\n"
                            + "\u2022 FFmpeg / libq10video (LGPL-2.1-or-later) \u2014 H.264 video decoder\n"
                            + "\u2022 XIAZY/go-qnx (BSD-3-Clause) \u2014 Go runtime for QNX ARMv7\n"
                            + "\u2022 BBerryLife/zalo10 (GPL-3.0) & BlackBerry 10 Cascades SDK"
                        multiline: true
                        topMargin: 0
                        bottomMargin: 0
                        textStyle {
                            base: SystemDefaults.TextStyles.SmallText
                            color: Color.create(backend.secondaryText)
                            lineHeight: 1.28
                        }
                    }

                    Container {
                        horizontalAlignment: HorizontalAlignment.Fill
                        topMargin: ui.du(1.8)
                        bottomMargin: ui.du(1.4)
                        preferredHeight: ui.px(1)
                        background: Color.create(backend.dividerColor)
                    }

                    Label {
                        text: backend.language == "vi"
                            ? "MessengerX l\u00E0 d\u1EF1 \u00E1n c\u1ED9ng \u0111\u1ED3ng \u0111\u1ED9c l\u1EADp cho BlackBerry 10, kh\u00F4ng tr\u1EF1c thu\u1ED9c Meta Platforms, Inc."
                            : "MessengerX is an independent community project for BlackBerry 10 and is not affiliated with Meta Platforms, Inc."
                        multiline: true
                        topMargin: 0
                        bottomMargin: 0
                        textStyle {
                            fontSize: FontSize.XSmall
                            color: Color.create(backend.secondaryText)
                        }
                    }
                }
            }
        }

        actions: [
            ActionItem {
                title: "GitHub"
                imageSource: "asset:///icons/ic_link.png"
                ActionBar.placement: ActionBarPlacement.Signature
                onTriggered: {
                    backend.openUrl("https://github.com/MN1356/Mess10");
                }
            }
        ]
    }
}
