import bb.cascades 1.4

Sheet {
    id: imageViewerSheet
    property string imageUrl: ""

    function setImage(url) {
        imageUrl = url ? url : "";
    }

    onClosed: {
        imageViewerSheet.destroy();
    }

    Page {
        titleBar: TitleBar {
            title: "Photo"
            dismissAction: ActionItem {
                title: "Close"
                onTriggered: {
                    imageViewerSheet.close();
                }
            }
            acceptAction: ActionItem {
                title: "Open"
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

            ImageView {
                imageSource: imageViewerSheet.imageUrl
                loadEffect: ImageViewLoadEffect.None
                scalingMethod: ScalingMethod.AspectFit
                horizontalAlignment: HorizontalAlignment.Fill
                verticalAlignment: VerticalAlignment.Fill
            }
        }
    }
}
