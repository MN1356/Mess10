import bb.cascades 1.4

SceneCover {
    id: activeCover

    content: Container {
        preferredWidth: 310
        preferredHeight: 211
        background: Color.create(backend.pageBg)
        leftPadding: 18
        rightPadding: 18
        topPadding: 16
        bottomPadding: 16
        layout: DockLayout {
        }

        // Top half: prioritized for Q10 & Classic (which crop/show top half prominently)
        Container {
            horizontalAlignment: HorizontalAlignment.Fill
            verticalAlignment: VerticalAlignment.Top
            layout: StackLayout {
                orientation: LayoutOrientation.LeftToRight
            }

            Container {
                layoutProperties: StackLayoutProperties {
                    spaceQuota: 1
                }
                layout: StackLayout {
                    orientation: LayoutOrientation.TopToBottom
                }

                Label {
                    text: !backend.loggedIn ? "Messenger10" : (backend.unreadTotal > 0 ? ("" + backend.unreadTotal) : backend.i18n.allCaughtUp)
                    topMargin: 0
                    bottomMargin: 0
                    textStyle {
                        base: SystemDefaults.TextStyles.BigText
                        fontSize: FontSize.PointValue
                        fontSizeValue: backend.unreadTotal > 0 ? 18 : 11
                        fontWeight: FontWeight.Bold
                        color: backend.unreadTotal > 0 ? Color.create("#0084FF") : Color.create(backend.primaryText)
                    }
                }

                Label {
                    text: !backend.loggedIn ? backend.i18n.notSignedIn : (backend.unreadTotal == 1 ? backend.i18n.unreadOne : (backend.unreadTotal > 1 ? backend.i18n.unreadMany : backend.i18n.noUnreadChats))
                    topMargin: 2
                    bottomMargin: 0
                    textStyle {
                        base: SystemDefaults.TextStyles.BodyText
                        fontSize: FontSize.Medium
                        color: Color.create(backend.secondaryText)
                    }
                }
            }

            ImageView {
                imageSource: "asset:///icons/logo.png"
                loadEffect: ImageViewLoadEffect.None
                preferredWidth: 64
                preferredHeight: 64
                leftMargin: 8
                verticalAlignment: VerticalAlignment.Top
            }
        }

        // Bottom half: latest active conversation snippet
        Container {
            visible: backend.loggedIn && backend.latestThreadName.length > 0
            horizontalAlignment: HorizontalAlignment.Fill
            verticalAlignment: VerticalAlignment.Bottom
            layout: StackLayout {
                orientation: LayoutOrientation.TopToBottom
            }

            Container {
                horizontalAlignment: HorizontalAlignment.Fill
                preferredHeight: 1
                bottomMargin: 8
                background: Color.create(backend.dividerColor)
            }

            Label {
                text: backend.latestThreadName
                topMargin: 0
                bottomMargin: 0
                textStyle {
                    base: SystemDefaults.TextStyles.SmallText
                    fontWeight: FontWeight.Bold
                    color: Color.create(backend.primaryText)
                }
            }

            Label {
                text: backend.latestThreadSnippet
                topMargin: 2
                bottomMargin: 0
                textStyle {
                    base: SystemDefaults.TextStyles.XXSmallText
                    color: Color.create(backend.secondaryText)
                }
            }
        }
    }
}
