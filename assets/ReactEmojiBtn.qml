import bb.cascades 1.4

Container {
    id: root
    property string emoji: ""
    property variant emojiStyle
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

    function emojiHex(s) {
        if (!s || s.length === 0) {
            return "";
        }
        var c0 = s.charCodeAt(0);
        if (c0 >= 0xD800 && c0 <= 0xDBFF && s.length >= 2) {
            var c1 = s.charCodeAt(1);
            if (c1 >= 0xDC00 && c1 <= 0xDFFF) {
                var cp = 0x10000 + (((c0 - 0xD800) << 10) | (c1 - 0xDC00));
                return cp.toString(16);
            }
        }
        return c0.toString(16);
    }

    ImageView {
        imageSource: root.emoji.length > 0 ? ("asset:///emoji/" + root.emojiHex(root.emoji) + ".png") : ""
        loadEffect: ImageViewLoadEffect.None
        scalingMethod: ScalingMethod.AspectFit
        preferredWidth: ui.du(5.2)
        preferredHeight: ui.du(5.2)
        horizontalAlignment: HorizontalAlignment.Center
        verticalAlignment: VerticalAlignment.Center
    }
}
