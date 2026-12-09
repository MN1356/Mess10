import bb.cascades 1.4

Sheet {
    id: settingsSheet

    signal openLoginRequested()
    signal openPinRequested()
    signal openLogsRequested()
    signal logoutRequested()

    function openCategory(def) {
        var p = def.createObject();
        if (!p) {
            return;
        }
        p.sheet = settingsSheet;
        settingsNav.push(p);
    }

    onClosed: {
        settingsSheet.destroy();
    }

    NavigationPane {
        id: settingsNav

        onPopTransitionEnded: {
            if (page && page != mainSettingsPage) {
                page.destroy();
            }
        }

        Page {
            id: mainSettingsPage

            titleBar: TitleBar {
                title: backend.i18n.settingsTitle
                dismissAction: ActionItem {
                    title: backend.i18n.close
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

                    StandardListItem {
                        imageSource: "asset:///icons/ic_theme.png"
                        title: backend.i18n.secGeneral
                        description: backend.language.toUpperCase()
                            + " \u00B7 "
                            + (backend.lightMode ? backend.i18n.lightMode : "Dark")
                            + " \u00B7 "
                            + (backend.fontSizeLevel == 0 ? backend.i18n.fontSmall
                                : (backend.fontSizeLevel == 2 ? backend.i18n.fontMedium
                                : (backend.fontSizeLevel == 3 ? backend.i18n.fontLarge
                                : (backend.fontSizeLevel == 4 ? backend.i18n.fontXLarge : backend.i18n.fontNormal))))
                        gestureHandlers: [
                            TapHandler {
                                onTapped: {
                                    settingsSheet.openCategory(generalPageDef);
                                }
                            }
                        ]
                    }

                    StandardListItem {
                        imageSource: "asset:///icons/ic_account.png"
                        title: backend.i18n.secAccountSecurity
                        description: backend.loggedIn
                            ? ((backend.userName.length > 0 ? backend.userName : ("ID: " + backend.userId))
                                + " \u00B7 "
                                + (backend.historyEnrolled ? backend.i18n.e2eeUnlocked : (backend.e2eeConnected ? backend.i18n.e2eeConnected : backend.statusText)))
                            : backend.i18n.notSignedIn
                        gestureHandlers: [
                            TapHandler {
                                onTapped: {
                                    settingsSheet.openCategory(accountPageDef);
                                }
                            }
                        ]
                    }

                    StandardListItem {
                        imageSource: "asset:///icons/ic_logs.png"
                        title: backend.i18n.secSystem
                        description: (memoryPatch.installed ? backend.i18n.headlessPatchInstalled : backend.i18n.headlessPatchTitle)
                            + " \u00B7 " + backend.i18n.diagnosticsLogs
                        gestureHandlers: [
                            TapHandler {
                                onTapped: {
                                    settingsSheet.openCategory(systemPageDef);
                                }
                            }
                        ]
                    }

                    Label {
                        text: "MessengerX v0.1.2"
                        horizontalAlignment: HorizontalAlignment.Center
                        topMargin: ui.du(2.4)
                        bottomMargin: ui.du(2.0)
                        textStyle {
                            base: SystemDefaults.TextStyles.SmallText
                            color: Color.Gray
                        }
                    }
                }
            }

            attachedObjects: [
                ComponentDefinition {
                    id: generalPageDef
                    source: "SettingsGeneralPage.qml"
                },
                ComponentDefinition {
                    id: accountPageDef
                    source: "SettingsAccountPage.qml"
                },
                ComponentDefinition {
                    id: systemPageDef
                    source: "SettingsSystemPage.qml"
                }
            ]
        }
    }
}