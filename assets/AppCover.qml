import bb.cascades 1.4

SceneCover {
    id: activeCover

    content: Container {
        preferredWidth: 310
        preferredHeight: 211
        background: Color.create(backend.pageBg)
        leftPadding: 14
        rightPadding: 14
        topPadding: 14
        bottomPadding: 14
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
                    horizontalAlignment: HorizontalAlignment.Fill
                    multiline: true
                    text: !backend.loggedIn ? "MessengerX" : (backend.unreadTotal > 0 ? ("" + backend.unreadTotal) : backend.i18n.allCaughtUp)
                    topMargin: 0
                    bottomMargin: 0
                    textStyle {
                        base: SystemDefaults.TextStyles.BigText
                        fontSize: backend.unreadTotal > 0 ? FontSize.XXLarge : FontSize.Medium
                        fontWeight: FontWeight.Bold
                        color: backend.unreadTotal > 0 ? Color.create("#0084FF") : Color.create(backend.primaryText)
                    }
                }

                Label {
                    horizontalAlignment: HorizontalAlignment.Fill
                    multiline: true
                    text: !backend.loggedIn ? backend.i18n.notSignedIn : (backend.unreadTotal == 1 ? backend.i18n.unreadOne : (backend.unreadTotal > 1 ? backend.i18n.unreadMany : backend.i18n.noUnreadChats))
                    topMargin: 2
                    bottomMargin: 0
                    textStyle {
                        base: SystemDefaults.TextStyles.BodyText
                        fontSize: FontSize.XSmall
                        color: Color.create(backend.secondaryText)
                    }
                }
            }

            ImageView {
                imageSource: "asset:///icons/logo.png"
                loadEffect: ImageViewLoadEffect.None
                preferredWidth: 48
                preferredHeight: 48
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
                horizontalAlignment: HorizontalAlignment.Fill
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
                horizontalAlignment: HorizontalAlignment.Fill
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
