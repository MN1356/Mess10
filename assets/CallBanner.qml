import bb.cascades 1.4

Container {
    visible: backend.callActive && backend.callMinimized
    horizontalAlignment: HorizontalAlignment.Fill
    background: backend.callState == "connected" ? Color.create("#188038") : Color.create("#0B5ED7")
    leftPadding: ui.du(2)
    rightPadding: ui.du(1.5)
    topPadding: ui.du(0.8)
    bottomPadding: ui.du(0.8)
    layout: StackLayout {
        orientation: LayoutOrientation.LeftToRight
    }
    gestureHandlers: [
        TapHandler {
            onTapped: {
                backend.setCallMinimized(false);
            }
        }
    ]

    Label {
        verticalAlignment: VerticalAlignment.Center
        layoutProperties: StackLayoutProperties {
            spaceQuota: 1
        }
        text: "● " + backend.callCallerName + " · " + (
            backend.callDurationText.length > 0 ? backend.callDurationText : (
            backend.callState == "ringing" ? "Incoming" :
            backend.callState == "calling" ? "Calling..." :
            backend.callState == "ringing_out" ? "Ringing..." : "Connecting...")
        )
        textStyle {
            fontSize: FontSize.Small
            fontWeight: FontWeight.Bold
            color: Color.White
        }
    }

    Button {
        text: "Return"
        verticalAlignment: VerticalAlignment.Center
        onClicked: {
            backend.setCallMinimized(false);
        }
    }
}
