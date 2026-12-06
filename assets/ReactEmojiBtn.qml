import bb.cascades 1.4

Container {
    id: root
    property string emoji: ""
    signal picked(string emoji)

    preferredWidth: ui.du(7.4)
    preferredHeight: ui.du(7.4)
    verticalAlignment: VerticalAlignment.Center
    layout: DockLayout {
    }
    gestureHandlers: [
        TapHandler {
            onTapped: {
                if (root.emoji.length > 0) {
                    root.picked(root.emoji);
                }
            }
        }
    ]

    Label {
        text: root.emoji
        textFormat: TextFormat.Plain
        horizontalAlignment: HorizontalAlignment.Center
        verticalAlignment: VerticalAlignment.Center
        textStyle {
            fontSize: FontSize.Large
        }
    }
}
