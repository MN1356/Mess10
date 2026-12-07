import bb.cascades 1.4

Sheet {
    id: aboutSheet

    onClosed: {
        aboutSheet.destroy();
    }

    Page {
        titleBar: TitleBar {
            title: backend.i18n.aboutTitle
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
                                text: backend.i18n.aboutVersionPrefix + backend.appVersion
                                topMargin: ui.du(0.4)
                                bottomMargin: 0
                                textStyle {
                                    base: SystemDefaults.TextStyles.SmallText
                                    color: Color.create(backend.secondaryText)
                                }
                            }
                            Label {
                                text: backend.i18n.aboutDevicePrefix + backend.deviceModel
                                topMargin: ui.du(0.2)
                                bottomMargin: 0
                                textStyle {
                                    base: SystemDefaults.TextStyles.SmallText
                                    color: Color.create(backend.secondaryText)
                                }
                            }
                            Label {
                                text: backend.i18n.aboutLicensePrefix + "GNU AGPLv3"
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
                        text: backend.i18n.aboutDesc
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
                        text: backend.i18n.aboutCreditsTitle
                        topMargin: 0
                        bottomMargin: ui.du(0.9)
                        textStyle {
                            base: SystemDefaults.TextStyles.SubtitleText
                            fontWeight: FontWeight.Bold
                            color: Color.create("#0084FF")
                        }
                    }

                    Label {
                        text: backend.i18n.aboutCreditAuthor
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
                        text: backend.i18n.aboutCreditMeta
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
                        text: backend.i18n.aboutCreditGoQnx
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
                        text: backend.i18n.aboutCreditCommunity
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
                        text: backend.i18n.aboutLibrariesTitle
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
                        text: backend.i18n.aboutDisclaimer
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
                    backend.openUrl("https://github.com/MN1356/MessengerX");
                }
            }
        ]
    }
}
