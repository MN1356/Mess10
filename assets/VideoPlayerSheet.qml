import bb.cascades 1.4
import bb.multimedia 1.0

Sheet {
    id: videoPlayerSheet
    property string videoPath: ""
    property string videoName: ""
    property string videoMime: ""
    property string errorText: ""
    property bool userSeeking: false

    function setVideo(path, name, mime) {
        var raw = path ? ("" + path).trim() : "";
        var uri = raw.indexOf("file://") === 0 ? raw : ("file://" + raw);
        videoPlayerSheet.videoPath = raw;
        videoPlayerSheet.videoName = name ? ("" + name) : "";
        videoPlayerSheet.videoMime = mime ? ("" + mime) : "";
        videoPlayerSheet.errorText = "";
        videoPlayerSheet.userSeeking = false;
        player.stop();
        player.reset();
        player.sourceUrl = uri;
        if (player.play() != MediaError.None) {
            videoPlayerSheet.errorText = "Playback error (" + player.mediaError + ")";
        }
    }

    function formatMs(ms) {
        var total = Math.floor((ms || 0) / 1000);
        if (total < 0) {
            total = 0;
        }
        var m = Math.floor(total / 60);
        var s = total % 60;
        return m + ":" + (s < 10 ? "0" : "") + s;
    }

    onClosed: {
        player.stop();
        player.reset();
        videoPlayerSheet.destroy();
    }

    Page {
        titleBar: TitleBar {
            title: videoPlayerSheet.videoName.length > 0 ? videoPlayerSheet.videoName : "Video"
            dismissAction: ActionItem {
                title: backend.i18n.close
                onTriggered: {
                    player.stop();
                    player.reset();
                    videoPlayerSheet.close();
                }
            }
            acceptAction: ActionItem {
                title: backend.i18n.open
                enabled: videoPlayerSheet.videoPath.length > 0
                onTriggered: {
                    player.stop();
                    player.reset();
                    backend.openFile(videoPlayerSheet.videoPath, videoPlayerSheet.videoName, videoPlayerSheet.videoMime);
                }
            }
        }

        Container {
            horizontalAlignment: HorizontalAlignment.Fill
            verticalAlignment: VerticalAlignment.Fill
            background: Color.Black
            layout: StackLayout {
                orientation: LayoutOrientation.TopToBottom
            }

            Container {
                layoutProperties: StackLayoutProperties {
                    spaceQuota: 1
                }
                horizontalAlignment: HorizontalAlignment.Fill
                background: Color.Black
                layout: DockLayout {
                }

                ForeignWindowControl {
                    id: fwcVideoSurface
                    windowId: "messengerxVideoSurface"
                    visible: boundToWindow
                    horizontalAlignment: HorizontalAlignment.Fill
                    verticalAlignment: VerticalAlignment.Fill
                    updatedProperties: WindowProperty.Size | WindowProperty.Position | WindowProperty.Visible
                }

                ActivityIndicator {
                    running: videoPlayerSheet.errorText.length == 0 && ((player.mediaState == MediaState.Prepared && !fwcVideoSurface.boundToWindow) || player.bufferStatus == BufferStatus.Buffering)
                    preferredWidth: ui.du(7.0)
                    preferredHeight: ui.du(7.0)
                    horizontalAlignment: HorizontalAlignment.Center
                    verticalAlignment: VerticalAlignment.Center
                }

                Container {
                    visible: videoPlayerSheet.errorText.length > 0
                    horizontalAlignment: HorizontalAlignment.Center
                    verticalAlignment: VerticalAlignment.Center
                    leftPadding: ui.du(2.4)
                    rightPadding: ui.du(2.4)
                    topPadding: ui.du(1.4)
                    bottomPadding: ui.du(1.4)
                    background: Color.create("#CC111111")
                    Label {
                        text: videoPlayerSheet.errorText
                        multiline: true
                        textStyle {
                            fontSize: FontSize.Small
                            color: Color.White
                            textAlign: TextAlign.Center
                        }
                    }
                }
            }

            Container {
                horizontalAlignment: HorizontalAlignment.Fill
                background: Color.create("#111111")
                leftPadding: ui.du(1.2)
                rightPadding: ui.du(1.4)
                topPadding: ui.du(0.8)
                bottomPadding: ui.du(0.8)
                layout: StackLayout {
                    orientation: LayoutOrientation.LeftToRight
                }

                Button {
                    preferredWidth: ui.du(8.5)
                    verticalAlignment: VerticalAlignment.Center
                    text: player.mediaState == MediaState.Started ? "||" : "\u25B6"
                    focusPolicy: FocusPolicy.None
                    onClicked: {
                        if (player.mediaState == MediaState.Started) {
                            player.pause();
                        } else {
                            videoPlayerSheet.errorText = "";
                            if (player.play() != MediaError.None) {
                                videoPlayerSheet.errorText = "Playback error (" + player.mediaError + ")";
                            }
                        }
                    }
                }

                Slider {
                    id: seekSlider
                    layoutProperties: StackLayoutProperties {
                        spaceQuota: 1
                    }
                    verticalAlignment: VerticalAlignment.Center
                    leftMargin: ui.du(0.8)
                    rightMargin: ui.du(0.8)
                    fromValue: 0
                    toValue: player.duration > 0 ? player.duration : 1
                    enabled: player.duration > 0 && player.seekable
                    onTouch: {
                        if (event.touchType == TouchType.Down) {
                            videoPlayerSheet.userSeeking = true;
                        } else if (event.touchType == TouchType.Up || event.touchType == TouchType.Cancel) {
                            videoPlayerSheet.userSeeking = false;
                            player.seekTime(Math.round(seekSlider.immediateValue));
                        }
                    }
                }

                Label {
                    verticalAlignment: VerticalAlignment.Center
                    text: videoPlayerSheet.formatMs(player.position) + " / " + videoPlayerSheet.formatMs(player.duration)
                    textStyle {
                        fontSize: FontSize.XSmall
                        color: Color.White
                    }
                }
            }
        }
    }

    attachedObjects: [
        MediaPlayer {
            id: player
            videoOutput: VideoOutput.PrimaryDisplay
            windowId: fwcVideoSurface.windowId
            onPositionChanged: {
                if (!videoPlayerSheet.userSeeking) {
                    seekSlider.value = position;
                }
            }
            onError: {
                videoPlayerSheet.errorText = "Playback error (" + mediaError + ")";
            }
        }
    ]
}