import bb.cascades 1.4

Sheet {
    id: imageViewerSheet
    property string imageUrl: ""

    function setImage(url) {
        imageUrl = url ? url : "";
        zoomScroll.resetViewableArea(ScrollAnimation.None);
    }

    onClosed: {
        imageViewerSheet.destroy();
    }

    Page {
        titleBar: TitleBar {
            title: backend.i18n.photoTitle
            dismissAction: ActionItem {
                title: backend.i18n.close
                onTriggered: {
                    imageViewerSheet.close();
                }
            }
            acceptAction: ActionItem {
                title: backend.i18n.open
                enabled: imageViewerSheet.imageUrl.length > 0
                onTriggered: {
                    backend.openFile(imageViewerSheet.imageUrl, "image.jpg", "image/jpeg");
                }
            }
        }

        Container {
            horizontalAlignment: HorizontalAlignment.Fill
            verticalAlignment: VerticalAlignment.Fill
            background: Color.Black
            layout: DockLayout {
            }
            attachedObjects: [
                LayoutUpdateHandler {
                    onLayoutFrameChanged: {
                        viewerImage.preferredWidth = layoutFrame.width;
                        viewerImage.preferredHeight = layoutFrame.height;
                    }
                }
            ]

            ScrollView {
                id: zoomScroll
                horizontalAlignment: HorizontalAlignment.Fill
                verticalAlignment: VerticalAlignment.Fill
                scrollRole: ScrollRole.Main
                scrollViewProperties {
                    scrollMode: ScrollMode.Both
                    pinchToZoomEnabled: true
                    minContentScale: 1.0
                    maxContentScale: 5.0
                }
                gestureHandlers: [
                    DoubleTapHandler {
                        onDoubleTapped: {
                            zoomScroll.resetViewableArea(ScrollAnimation.Default);
                        }
                    }
                ]

                ImageView {
                    id: viewerImage
                    imageSource: imageViewerSheet.imageUrl
                    loadEffect: ImageViewLoadEffect.None
                    scalingMethod: ScalingMethod.AspectFit
                    horizontalAlignment: HorizontalAlignment.Fill
                    verticalAlignment: VerticalAlignment.Fill
                }
            }
        }
    }
}
