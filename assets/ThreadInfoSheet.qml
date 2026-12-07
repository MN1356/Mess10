import bb.cascades 1.4

Sheet {
    id: threadInfoSheet
    property bool showSearch: false
    property bool showMedia: false
    property string mediaTab: "photos"

    signal unlockPinRequested()
    signal openImageRequested(string url)

    function loadShared(cat) {
        threadInfoSheet.mediaTab = cat;
        sharedModel.clear();
        var items = backend.activeThreadSharedItems(cat);
        for (var i = 0; i < items.length; ++i) {
            sharedModel.append(items[i]);
        }
    }

    function runSearch(query) {
        searchModel.clear();
        var items = backend.searchActiveMessages(query);
        for (var i = 0; i < items.length; ++i) {
            searchModel.append(items[i]);
        }
    }

    onClosed: {
        threadInfoSheet.destroy();
    }

    Page {
        titleBar: TitleBar {
            title: "Chat Info"
            dismissAction: ActionItem {
                title: "Close"
                onTriggered: {
                    threadInfoSheet.close();
                }
            }
        }

        ScrollView {
            horizontalAlignment: HorizontalAlignment.Fill
            verticalAlignment: VerticalAlignment.Fill

            Container {
                horizontalAlignment: HorizontalAlignment.Fill
                background: Color.create(backend.pageBg)
                leftPadding: ui.du(2.2)
                rightPadding: ui.du(2.2)
                topPadding: ui.du(2.4)
                bottomPadding: ui.du(3.0)
                layout: StackLayout {
                    orientation: LayoutOrientation.TopToBottom
                }

                // Centered Hero Profile Avatar
                Container {
                    horizontalAlignment: HorizontalAlignment.Center
                    preferredWidth: ui.du(14)
                    preferredHeight: ui.du(14)
                    layout: DockLayout {
                    }

                    Container {
                        visible: backend.activeThreadAvatarUrl.length == 0
                        horizontalAlignment: HorizontalAlignment.Fill
                        verticalAlignment: VerticalAlignment.Fill
                        layout: DockLayout {
                        }
                        ImageView {
                            imageSource: "asset:///icons/circle.png"
                            filterColor: backend.activeThreadAvatarBg.length > 0 ? Color.create(backend.activeThreadAvatarBg) : Color.create("#0084FF")
                            loadEffect: ImageViewLoadEffect.None
                            horizontalAlignment: HorizontalAlignment.Fill
                            verticalAlignment: VerticalAlignment.Fill
                        }
                        Label {
                            horizontalAlignment: HorizontalAlignment.Center
                            verticalAlignment: VerticalAlignment.Center
                            text: backend.activeThreadInitials
                            textStyle {
                                fontSize: FontSize.XXLarge
                                fontWeight: FontWeight.Bold
                                color: Color.White
                            }
                        }
                    }

                    Container {
                        visible: backend.activeThreadAvatarUrl.length > 0
                        horizontalAlignment: HorizontalAlignment.Fill
                        verticalAlignment: VerticalAlignment.Fill
                        ImageView {
                            imageSource: backend.activeThreadAvatarUrl
                            loadEffect: ImageViewLoadEffect.None
                            scalingMethod: ScalingMethod.AspectFit
                            horizontalAlignment: HorizontalAlignment.Fill
                            verticalAlignment: VerticalAlignment.Fill
                        }
                    }

                    ImageView {
                        visible: backend.lightMode
                        imageSource: "asset:///icons/avatar_ring.png"
                        filterColor: Color.create("#D1D5DB")
                        loadEffect: ImageViewLoadEffect.None
                        horizontalAlignment: HorizontalAlignment.Fill
                        verticalAlignment: VerticalAlignment.Fill
                    }

                    Container {
                        visible: backend.activeThreadOnline
                        horizontalAlignment: HorizontalAlignment.Right
                        verticalAlignment: VerticalAlignment.Bottom
                        preferredWidth: ui.du(3.4)
                        preferredHeight: ui.du(3.4)
                        layout: DockLayout {
                        }
                        ImageView {
                            imageSource: "asset:///icons/circle.png"
                            filterColor: Color.create(backend.pageBg)
                            loadEffect: ImageViewLoadEffect.None
                            horizontalAlignment: HorizontalAlignment.Fill
                            verticalAlignment: VerticalAlignment.Fill
                        }
                        ImageView {
                            imageSource: "asset:///icons/circle.png"
                            filterColor: Color.create("#22C55E")
                            loadEffect: ImageViewLoadEffect.None
                            preferredWidth: ui.du(2.3)
                            preferredHeight: ui.du(2.3)
                            horizontalAlignment: HorizontalAlignment.Center
                            verticalAlignment: VerticalAlignment.Center
                        }
                    }
                }

                // Thread / Contact Name + Lock badge if E2EE
                Container {
                    topMargin: ui.du(1.5)
                    horizontalAlignment: HorizontalAlignment.Center
                    layout: StackLayout {
                        orientation: LayoutOrientation.LeftToRight
                    }
                    Label {
                        verticalAlignment: VerticalAlignment.Center
                        text: backend.activeThreadName
                        textFormat: TextFormat.Plain
                        multiline: true
                        textStyle {
                            fontSize: FontSize.XLarge
                            fontWeight: FontWeight.Bold
                            color: Color.create(backend.primaryText)
                        }
                    }
                    Container {
                        visible: backend.activeThreadEncrypted
                        leftPadding: ui.du(0.6)
                        verticalAlignment: VerticalAlignment.Center
                        ImageView {
                            imageSource: "asset:///icons/ic_lock.png"
                            filterColor: Color.create("#0084FF")
                            loadEffect: ImageViewLoadEffect.None
                            preferredWidth: ui.du(2.4)
                            preferredHeight: ui.du(2.4)
                        }
                    }
                }

                // Activity Status Subtitle
                Label {
                    topMargin: ui.du(0.4)
                    horizontalAlignment: HorizontalAlignment.Center
                    text: backend.activeThreadStatusText
                    textStyle {
                        fontSize: FontSize.Small
                        color: Color.create(backend.activeThreadOnline ? "#22C55E" : backend.secondaryText)
                    }
                }

                // Messenger 4-button Quick Actions Row (Audio, Profile, Mute, Search)
                Container {
                    topMargin: ui.du(2.2)
                    horizontalAlignment: HorizontalAlignment.Fill
                    layout: StackLayout {
                        orientation: LayoutOrientation.LeftToRight
                    }

                    // 1. Audio Call
                    Container {
                        visible: backend.activeThreadCanCall
                        layoutProperties: StackLayoutProperties {
                            spaceQuota: 1
                        }
                        opacity: (backend.connected && !backend.callActive) ? 1.0 : 0.4
                        layout: StackLayout {
                            orientation: LayoutOrientation.TopToBottom
                        }
                        gestureHandlers: [
                            TapHandler {
                                onTapped: {
                                    if (backend.connected && !backend.callActive) {
                                        threadInfoSheet.close();
                                        backend.startCall();
                                    }
                                }
                            }
                        ]
                        Container {
                            horizontalAlignment: HorizontalAlignment.Center
                            preferredWidth: ui.du(8.0)
                            preferredHeight: ui.du(8.0)
                            layout: DockLayout {
                            }
                            ImageView {
                                imageSource: "asset:///icons/circle.png"
                                filterColor: Color.create(backend.surfaceBg)
                                loadEffect: ImageViewLoadEffect.None
                                horizontalAlignment: HorizontalAlignment.Fill
                                verticalAlignment: VerticalAlignment.Fill
                            }
                            ImageView {
                                imageSource: "asset:///icons/ic_call.png"
                                filterColor: Color.create(backend.primaryText)
                                loadEffect: ImageViewLoadEffect.None
                                preferredWidth: ui.du(4.0)
                                preferredHeight: ui.du(4.0)
                                horizontalAlignment: HorizontalAlignment.Center
                                verticalAlignment: VerticalAlignment.Center
                            }
                        }
                        Label {
                            topMargin: ui.du(0.6)
                            horizontalAlignment: HorizontalAlignment.Center
                            text: "Audio"
                            textStyle {
                                fontSize: FontSize.XXSmall
                                color: Color.create(backend.secondaryText)
                            }
                        }
                    }

                    // 2. Profile
                    Container {
                        visible: backend.activeThreadCanCall
                        layoutProperties: StackLayoutProperties {
                            spaceQuota: 1
                        }
                        layout: StackLayout {
                            orientation: LayoutOrientation.TopToBottom
                        }
                        gestureHandlers: [
                            TapHandler {
                                onTapped: {
                                    backend.openActiveThreadProfile();
                                }
                            }
                        ]
                        Container {
                            horizontalAlignment: HorizontalAlignment.Center
                            preferredWidth: ui.du(8.0)
                            preferredHeight: ui.du(8.0)
                            layout: DockLayout {
                            }
                            ImageView {
                                imageSource: "asset:///icons/circle.png"
                                filterColor: Color.create(backend.surfaceBg)
                                loadEffect: ImageViewLoadEffect.None
                                horizontalAlignment: HorizontalAlignment.Fill
                                verticalAlignment: VerticalAlignment.Fill
                            }
                            ImageView {
                                imageSource: "asset:///icons/ic_account.png"
                                filterColor: Color.create(backend.primaryText)
                                loadEffect: ImageViewLoadEffect.None
                                preferredWidth: ui.du(4.0)
                                preferredHeight: ui.du(4.0)
                                horizontalAlignment: HorizontalAlignment.Center
                                verticalAlignment: VerticalAlignment.Center
                            }
                        }
                        Label {
                            topMargin: ui.du(0.6)
                            horizontalAlignment: HorizontalAlignment.Center
                            text: "Profile"
                            textStyle {
                                fontSize: FontSize.XXSmall
                                color: Color.create(backend.secondaryText)
                            }
                        }
                    }

                    // 3. Mute / Unmute Notifications
                    Container {
                        layoutProperties: StackLayoutProperties {
                            spaceQuota: 1
                        }
                        layout: StackLayout {
                            orientation: LayoutOrientation.TopToBottom
                        }
                        gestureHandlers: [
                            TapHandler {
                                onTapped: {
                                    backend.toggleActiveThreadMuted();
                                }
                            }
                        ]
                        Container {
                            horizontalAlignment: HorizontalAlignment.Center
                            preferredWidth: ui.du(8.0)
                            preferredHeight: ui.du(8.0)
                            layout: DockLayout {
                            }
                            ImageView {
                                imageSource: "asset:///icons/circle.png"
                                filterColor: backend.activeThreadMuted ? Color.create("#0084FF") : Color.create(backend.surfaceBg)
                                loadEffect: ImageViewLoadEffect.None
                                horizontalAlignment: HorizontalAlignment.Fill
                                verticalAlignment: VerticalAlignment.Fill
                            }
                            ImageView {
                                imageSource: backend.activeThreadMuted ? "asset:///icons/ic_mute.png" : "asset:///icons/ic_unmute.png"
                                filterColor: backend.activeThreadMuted ? Color.White : Color.create(backend.primaryText)
                                loadEffect: ImageViewLoadEffect.None
                                preferredWidth: ui.du(4.0)
                                preferredHeight: ui.du(4.0)
                                horizontalAlignment: HorizontalAlignment.Center
                                verticalAlignment: VerticalAlignment.Center
                            }
                        }
                        Label {
                            topMargin: ui.du(0.6)
                            horizontalAlignment: HorizontalAlignment.Center
                            text: backend.activeThreadMuted ? "Unmute" : "Mute"
                            textStyle {
                                fontSize: FontSize.XXSmall
                                color: Color.create(backend.secondaryText)
                            }
                        }
                    }

                    // 4. Search in conversation
                    Container {
                        layoutProperties: StackLayoutProperties {
                            spaceQuota: 1
                        }
                        layout: StackLayout {
                            orientation: LayoutOrientation.TopToBottom
                        }
                        gestureHandlers: [
                            TapHandler {
                                onTapped: {
                                    threadInfoSheet.showMedia = false;
                                    threadInfoSheet.showSearch = !threadInfoSheet.showSearch;
                                    if (threadInfoSheet.showSearch) {
                                        chatSearchField.requestFocus();
                                    }
                                }
                            }
                        ]
                        Container {
                            horizontalAlignment: HorizontalAlignment.Center
                            preferredWidth: ui.du(8.0)
                            preferredHeight: ui.du(8.0)
                            layout: DockLayout {
                            }
                            ImageView {
                                imageSource: "asset:///icons/circle.png"
                                filterColor: threadInfoSheet.showSearch ? Color.create("#0084FF") : Color.create(backend.surfaceBg)
                                loadEffect: ImageViewLoadEffect.None
                                horizontalAlignment: HorizontalAlignment.Fill
                                verticalAlignment: VerticalAlignment.Fill
                            }
                            ImageView {
                                imageSource: "asset:///icons/ic_search.png"
                                filterColor: threadInfoSheet.showSearch ? Color.White : Color.create(backend.primaryText)
                                loadEffect: ImageViewLoadEffect.None
                                preferredWidth: ui.du(4.0)
                                preferredHeight: ui.du(4.0)
                                horizontalAlignment: HorizontalAlignment.Center
                                verticalAlignment: VerticalAlignment.Center
                            }
                        }
                        Label {
                            topMargin: ui.du(0.6)
                            horizontalAlignment: HorizontalAlignment.Center
                            text: "Search"
                            textStyle {
                                fontSize: FontSize.XXSmall
                                color: Color.create(backend.secondaryText)
                            }
                        }
                    }
                }

                // Inline Search in Conversation Panel
                Container {
                    visible: threadInfoSheet.showSearch
                    topMargin: ui.du(2.0)
                    horizontalAlignment: HorizontalAlignment.Fill
                    layout: StackLayout {
                        orientation: LayoutOrientation.TopToBottom
                    }

                    TextField {
                        id: chatSearchField
                        hintText: "Search messages in this chat..."
                        input.submitKey: SubmitKey.Search
                        onTextChanging: {
                            threadInfoSheet.runSearch(text);
                        }
                    }

                    Label {
                        visible: chatSearchField.text.trim().length > 0 && searchModel.size() == 0
                        topMargin: ui.du(1.0)
                        text: "No matching messages in loaded history."
                        textStyle {
                            fontSize: FontSize.XSmall
                            color: Color.create(backend.secondaryText)
                        }
                    }

                    ListView {
                        id: searchResultsList
                        visible: searchModel.size() > 0
                        topMargin: ui.du(0.8)
                        preferredHeight: ui.du(36)
                        dataModel: ArrayDataModel {
                            id: searchModel
                        }
                        function openResult(item) {
                            if (!item) {
                                return;
                            }
                            if (item.image_url && item.image_url.length > 0) {
                                threadInfoSheet.openImageRequested(item.image_url);
                            } else if (item.file_path && item.file_path.length > 0) {
                                backend.openFile(item.file_path, item.file_name, item.file_mime);
                            } else if (item.link_url && item.link_url.length > 0) {
                                backend.openUrl(item.link_url);
                            }
                        }
                        listItemComponents: [
                            ListItemComponent {
                                type: ""
                                Container {
                                    id: searchRow
                                    horizontalAlignment: HorizontalAlignment.Fill
                                    topPadding: ui.du(0.8)
                                    bottomPadding: ui.du(0.8)
                                    layout: StackLayout {
                                        orientation: LayoutOrientation.TopToBottom
                                    }
                                    gestureHandlers: [
                                        TapHandler {
                                            onTapped: {
                                                searchRow.ListItem.view.openResult(ListItemData);
                                            }
                                        }
                                    ]
                                    Label {
                                        text: ListItemData.sender_name + " · " + ListItemData.timeLabel
                                        textStyle {
                                            fontSize: FontSize.XXSmall
                                            fontWeight: FontWeight.Bold
                                            color: Color.create("#0084FF")
                                        }
                                    }
                                    Label {
                                        text: ListItemData.text
                                        textFormat: TextFormat.Plain
                                        multiline: true
                                        textStyle {
                                            fontSize: FontSize.Small
                                            color: Color.create(backend.primaryText)
                                        }
                                    }
                                    Container {
                                        topMargin: ui.du(0.6)
                                        horizontalAlignment: HorizontalAlignment.Fill
                                        preferredHeight: ui.px(1)
                                        background: Color.create(backend.dividerColor)
                                    }
                                }
                            }
                        ]
                    }
                }

                // Inline Media, Files & Links Browser Panel
                Container {
                    visible: threadInfoSheet.showMedia
                    topMargin: ui.du(2.0)
                    horizontalAlignment: HorizontalAlignment.Fill
                    layout: StackLayout {
                        orientation: LayoutOrientation.TopToBottom
                    }

                    SegmentedControl {
                        Option {
                            text: "Photos"
                            value: "photos"
                            selected: true
                        }
                        Option {
                            text: "Files"
                            value: "files"
                        }
                        Option {
                            text: "Links"
                            value: "links"
                        }
                        onSelectedValueChanged: {
                            if (threadInfoSheet.showMedia) {
                                threadInfoSheet.loadShared(selectedValue);
                            }
                        }
                    }

                    Label {
                        visible: sharedModel.size() == 0
                        topMargin: ui.du(1.2)
                        horizontalAlignment: HorizontalAlignment.Center
                        text: "No items in loaded conversation history."
                        textStyle {
                            fontSize: FontSize.XSmall
                            color: Color.create(backend.secondaryText)
                        }
                    }

                    ListView {
                        id: sharedList
                        visible: sharedModel.size() > 0
                        topMargin: ui.du(0.8)
                        preferredHeight: ui.du(38)
                        dataModel: ArrayDataModel {
                            id: sharedModel
                        }
                        function openShared(item) {
                            if (!item) {
                                return;
                            }
                            if (item.image_url && item.image_url.length > 0) {
                                threadInfoSheet.openImageRequested(item.image_url);
                            } else if (item.file_path && item.file_path.length > 0) {
                                backend.openFile(item.file_path, item.file_name, item.file_mime);
                            } else if (item.link_url && item.link_url.length > 0) {
                                backend.openUrl(item.link_url);
                            }
                        }
                        listItemComponents: [
                            ListItemComponent {
                                type: ""
                                Container {
                                    id: sharedRow
                                    horizontalAlignment: HorizontalAlignment.Fill
                                    topPadding: ui.du(0.8)
                                    bottomPadding: ui.du(0.8)
                                    layout: StackLayout {
                                        orientation: LayoutOrientation.LeftToRight
                                    }
                                    gestureHandlers: [
                                        TapHandler {
                                            onTapped: {
                                                sharedRow.ListItem.view.openShared(ListItemData);
                                            }
                                        }
                                    ]
                                    Container {
                                        visible: ListItemData.image_url && ListItemData.image_url.length > 0
                                        rightPadding: ui.du(1.2)
                                        preferredWidth: ui.du(9.0)
                                        preferredHeight: ui.du(9.0)
                                        ImageView {
                                            imageSource: ListItemData.image_url
                                            loadEffect: ImageViewLoadEffect.None
                                            scalingMethod: ScalingMethod.AspectFill
                                            horizontalAlignment: HorizontalAlignment.Fill
                                            verticalAlignment: VerticalAlignment.Fill
                                        }
                                    }
                                    Container {
                                        layoutProperties: StackLayoutProperties {
                                            spaceQuota: 1
                                        }
                                        verticalAlignment: VerticalAlignment.Center
                                        layout: StackLayout {
                                            orientation: LayoutOrientation.TopToBottom
                                        }
                                        Label {
                                            text: (ListItemData.image_url && ListItemData.image_url.length > 0) ? ("Photo from " + ListItemData.sender_name) :
                                                  (ListItemData.file_name && ListItemData.file_name.length > 0) ? ListItemData.file_name :
                                                  (ListItemData.link_title && ListItemData.link_title.length > 0) ? ListItemData.link_title : ListItemData.link_url
                                            textFormat: TextFormat.Plain
                                            multiline: true
                                            textStyle {
                                                fontSize: FontSize.Small
                                                fontWeight: FontWeight.Bold
                                                color: Color.create(backend.primaryText)
                                            }
                                        }
                                        Label {
                                            text: ListItemData.sender_name + " · " + ListItemData.timeLabel + (ListItemData.file_size_label ? (" · " + ListItemData.file_size_label) : "")
                                            textStyle {
                                                fontSize: FontSize.XXSmall
                                                color: Color.create(backend.secondaryText)
                                            }
                                        }
                                    }
                                }
                            }
                        ]
                    }
                }

                // Section: More actions
                Header {
                    topMargin: ui.du(2.2)
                    title: "More actions"
                }

                Container {
                    horizontalAlignment: HorizontalAlignment.Fill
                    layout: DockLayout {
                    }
                    ImageView {
                        imageSource: "asset:///icons/bubble.amd"
                        filterColor: Color.create(backend.surfaceBg)
                        loadEffect: ImageViewLoadEffect.None
                        horizontalAlignment: HorizontalAlignment.Fill
                        verticalAlignment: VerticalAlignment.Fill
                    }

                    Container {
                        horizontalAlignment: HorizontalAlignment.Fill
                        leftPadding: ui.du(1.6)
                        rightPadding: ui.du(1.6)
                        topPadding: ui.du(0.6)
                        bottomPadding: ui.du(0.6)
                        layout: StackLayout {
                            orientation: LayoutOrientation.TopToBottom
                        }

                        // View media, files & links
                        Container {
                            horizontalAlignment: HorizontalAlignment.Fill
                            topPadding: ui.du(1.2)
                            bottomPadding: ui.du(1.2)
                            layout: StackLayout {
                                orientation: LayoutOrientation.LeftToRight
                            }
                            gestureHandlers: [
                                TapHandler {
                                    onTapped: {
                                        threadInfoSheet.showSearch = false;
                                        threadInfoSheet.showMedia = !threadInfoSheet.showMedia;
                                        if (threadInfoSheet.showMedia) {
                                            threadInfoSheet.loadShared(threadInfoSheet.mediaTab);
                                        }
                                    }
                                }
                            ]
                            ImageView {
                                imageSource: "asset:///icons/ic_image.png"
                                filterColor: Color.create("#0084FF")
                                loadEffect: ImageViewLoadEffect.None
                                preferredWidth: ui.du(4.8)
                                preferredHeight: ui.du(4.8)
                                verticalAlignment: VerticalAlignment.Center
                            }
                            Container {
                                leftPadding: ui.du(1.4)
                                verticalAlignment: VerticalAlignment.Center
                                layoutProperties: StackLayoutProperties {
                                    spaceQuota: 1
                                }
                                layout: StackLayout {
                                    orientation: LayoutOrientation.TopToBottom
                                }
                                Label {
                                    text: "Media, files & links"
                                    textStyle {
                                        fontSize: FontSize.Medium
                                        color: Color.create(backend.primaryText)
                                    }
                                }
                                Label {
                                    text: backend.activeThreadMediaSummary
                                    textStyle {
                                        fontSize: FontSize.XXSmall
                                        color: Color.create(backend.secondaryText)
                                    }
                                }
                            }
                        }

                        Container {
                            horizontalAlignment: HorizontalAlignment.Fill
                            preferredHeight: ui.px(1)
                            background: Color.create(backend.dividerColor)
                        }

                        // Search in conversation
                        Container {
                            horizontalAlignment: HorizontalAlignment.Fill
                            topPadding: ui.du(1.2)
                            bottomPadding: ui.du(1.2)
                            layout: StackLayout {
                                orientation: LayoutOrientation.LeftToRight
                            }
                            gestureHandlers: [
                                TapHandler {
                                    onTapped: {
                                        threadInfoSheet.showMedia = false;
                                        threadInfoSheet.showSearch = !threadInfoSheet.showSearch;
                                        if (threadInfoSheet.showSearch) {
                                            chatSearchField.requestFocus();
                                        }
                                    }
                                }
                            ]
                            ImageView {
                                imageSource: "asset:///icons/ic_search.png"
                                filterColor: Color.create("#0084FF")
                                loadEffect: ImageViewLoadEffect.None
                                preferredWidth: ui.du(4.8)
                                preferredHeight: ui.du(4.8)
                                verticalAlignment: VerticalAlignment.Center
                            }
                            Label {
                                leftMargin: ui.du(1.4)
                                verticalAlignment: VerticalAlignment.Center
                                text: "Search in conversation"
                                layoutProperties: StackLayoutProperties {
                                    spaceQuota: 1
                                }
                                textStyle {
                                    fontSize: FontSize.Medium
                                    color: Color.create(backend.primaryText)
                                }
                            }
                        }

                        Container {
                            horizontalAlignment: HorizontalAlignment.Fill
                            preferredHeight: ui.px(1)
                            background: Color.create(backend.dividerColor)
                        }

                        // Load older messages
                        Container {
                            horizontalAlignment: HorizontalAlignment.Fill
                            topPadding: ui.du(1.2)
                            bottomPadding: ui.du(1.2)
                            opacity: (!backend.busy && backend.hasMoreHistory) ? 1.0 : 0.45
                            layout: StackLayout {
                                orientation: LayoutOrientation.LeftToRight
                            }
                            gestureHandlers: [
                                TapHandler {
                                    onTapped: {
                                        if (!backend.busy && backend.hasMoreHistory) {
                                            threadInfoSheet.close();
                                            backend.loadOlderMessages();
                                        }
                                    }
                                }
                            ]
                            ImageView {
                                imageSource: "asset:///icons/ic_history.png"
                                filterColor: Color.create("#0084FF")
                                loadEffect: ImageViewLoadEffect.None
                                preferredWidth: ui.du(4.8)
                                preferredHeight: ui.du(4.8)
                                verticalAlignment: VerticalAlignment.Center
                            }
                            Label {
                                leftMargin: ui.du(1.4)
                                verticalAlignment: VerticalAlignment.Center
                                text: backend.hasMoreHistory ? "Load older messages" : "All history loaded"
                                layoutProperties: StackLayoutProperties {
                                    spaceQuota: 1
                                }
                                textStyle {
                                    fontSize: FontSize.Medium
                                    color: Color.create(backend.primaryText)
                                }
                            }
                        }
                    }
                }

                // Section: Privacy & support
                Header {
                    topMargin: ui.du(1.8)
                    title: "Privacy & support"
                }

                Container {
                    horizontalAlignment: HorizontalAlignment.Fill
                    layout: DockLayout {
                    }
                    ImageView {
                        imageSource: "asset:///icons/bubble.amd"
                        filterColor: Color.create(backend.surfaceBg)
                        loadEffect: ImageViewLoadEffect.None
                        horizontalAlignment: HorizontalAlignment.Fill
                        verticalAlignment: VerticalAlignment.Fill
                    }

                    Container {
                        horizontalAlignment: HorizontalAlignment.Fill
                        leftPadding: ui.du(1.6)
                        rightPadding: ui.du(1.6)
                        topPadding: ui.du(0.6)
                        bottomPadding: ui.du(0.6)
                        layout: StackLayout {
                            orientation: LayoutOrientation.TopToBottom
                        }

                        // Notifications status
                        Container {
                            horizontalAlignment: HorizontalAlignment.Fill
                            topPadding: ui.du(1.1)
                            bottomPadding: ui.du(1.1)
                            layout: StackLayout {
                                orientation: LayoutOrientation.LeftToRight
                            }
                            gestureHandlers: [
                                TapHandler {
                                    onTapped: {
                                        backend.toggleActiveThreadMuted();
                                    }
                                }
                            ]
                            ImageView {
                                imageSource: backend.activeThreadMuted ? "asset:///icons/ic_mute.png" : "asset:///icons/ic_unmute.png"
                                filterColor: Color.create(backend.activeThreadMuted ? "#EF4444" : "#0084FF")
                                loadEffect: ImageViewLoadEffect.None
                                preferredWidth: ui.du(4.8)
                                preferredHeight: ui.du(4.8)
                                verticalAlignment: VerticalAlignment.Center
                            }
                            Container {
                                leftPadding: ui.du(1.4)
                                verticalAlignment: VerticalAlignment.Center
                                layoutProperties: StackLayoutProperties {
                                    spaceQuota: 1
                                }
                                layout: StackLayout {
                                    orientation: LayoutOrientation.TopToBottom
                                }
                                Label {
                                    text: "Notifications"
                                    textStyle {
                                        fontSize: FontSize.Medium
                                        color: Color.create(backend.primaryText)
                                    }
                                }
                                Label {
                                    text: backend.activeThreadMuted ? "Muted for this chat" : "Enabled"
                                    textStyle {
                                        fontSize: FontSize.XXSmall
                                        color: Color.create(backend.secondaryText)
                                    }
                                }
                            }
                        }

                        Container {
                            horizontalAlignment: HorizontalAlignment.Fill
                            preferredHeight: ui.px(1)
                            background: Color.create(backend.dividerColor)
                        }

                        // End-to-end encryption status
                        Container {
                            horizontalAlignment: HorizontalAlignment.Fill
                            topPadding: ui.du(1.1)
                            bottomPadding: ui.du(1.1)
                            layout: StackLayout {
                                orientation: LayoutOrientation.LeftToRight
                            }
                            ImageView {
                                imageSource: "asset:///icons/ic_lock.png"
                                filterColor: Color.create(backend.activeThreadEncrypted ? "#22C55E" : backend.secondaryText)
                                loadEffect: ImageViewLoadEffect.None
                                preferredWidth: ui.du(4.8)
                                preferredHeight: ui.du(4.8)
                                verticalAlignment: VerticalAlignment.Center
                            }
                            Container {
                                leftPadding: ui.du(1.4)
                                verticalAlignment: VerticalAlignment.Center
                                layoutProperties: StackLayoutProperties {
                                    spaceQuota: 1
                                }
                                layout: StackLayout {
                                    orientation: LayoutOrientation.TopToBottom
                                }
                                Label {
                                    text: "End-to-end encryption"
                                    textStyle {
                                        fontSize: FontSize.Medium
                                        color: Color.create(backend.primaryText)
                                    }
                                }
                                Label {
                                    text: backend.activeThreadEncrypted ? (backend.e2eeConnected ? "Active" : (backend.e2eeStatus.length > 0 ? backend.e2eeStatus : "Connecting")) : "Standard Messenger chat"
                                    textStyle {
                                        fontSize: FontSize.XXSmall
                                        color: Color.create(backend.secondaryText)
                                    }
                                }
                            }
                        }

                        // Encrypted history PIN & Reconnect E2EE (E2EE only)
                        Container {
                            visible: backend.activeThreadEncrypted
                            horizontalAlignment: HorizontalAlignment.Fill
                            layout: StackLayout {
                                orientation: LayoutOrientation.TopToBottom
                            }

                            Container {
                                horizontalAlignment: HorizontalAlignment.Fill
                                preferredHeight: ui.px(1)
                                background: Color.create(backend.dividerColor)
                            }

                            Container {
                                horizontalAlignment: HorizontalAlignment.Fill
                                topPadding: ui.du(1.1)
                                bottomPadding: ui.du(1.1)
                                layout: StackLayout {
                                    orientation: LayoutOrientation.LeftToRight
                                }
                                gestureHandlers: [
                                    TapHandler {
                                        onTapped: {
                                            if (backend.e2eeConnected && !backend.historyEnrolled) {
                                                threadInfoSheet.close();
                                                threadInfoSheet.unlockPinRequested();
                                            }
                                        }
                                    }
                                ]
                                ImageView {
                                    imageSource: "asset:///icons/ic_key.png"
                                    filterColor: Color.create("#0084FF")
                                    loadEffect: ImageViewLoadEffect.None
                                    preferredWidth: ui.du(4.8)
                                    preferredHeight: ui.du(4.8)
                                    verticalAlignment: VerticalAlignment.Center
                                }
                                Container {
                                    leftPadding: ui.du(1.4)
                                    verticalAlignment: VerticalAlignment.Center
                                    layoutProperties: StackLayoutProperties {
                                        spaceQuota: 1
                                    }
                                    layout: StackLayout {
                                        orientation: LayoutOrientation.TopToBottom
                                    }
                                    Label {
                                        text: "Encrypted history"
                                        textStyle {
                                            fontSize: FontSize.Medium
                                            color: Color.create(backend.primaryText)
                                        }
                                    }
                                    Label {
                                        text: backend.historyEnrolled ? "Unlocked" : "Tap to unlock with 6-digit PIN"
                                        textStyle {
                                            fontSize: FontSize.XXSmall
                                            color: Color.create(backend.secondaryText)
                                        }
                                    }
                                }
                            }

                            Container {
                                horizontalAlignment: HorizontalAlignment.Fill
                                preferredHeight: ui.px(1)
                                background: Color.create(backend.dividerColor)
                            }

                            Container {
                                horizontalAlignment: HorizontalAlignment.Fill
                                topPadding: ui.du(1.1)
                                bottomPadding: ui.du(1.1)
                                layout: StackLayout {
                                    orientation: LayoutOrientation.LeftToRight
                                }
                                gestureHandlers: [
                                    TapHandler {
                                        onTapped: {
                                            backend.reconnectE2EE();
                                            threadInfoSheet.close();
                                        }
                                    }
                                ]
                                ImageView {
                                    imageSource: "asset:///icons/ic_refresh.png"
                                    filterColor: Color.create("#0084FF")
                                    loadEffect: ImageViewLoadEffect.None
                                    preferredWidth: ui.du(4.8)
                                    preferredHeight: ui.du(4.8)
                                    verticalAlignment: VerticalAlignment.Center
                                }
                                Label {
                                    leftMargin: ui.du(1.4)
                                    verticalAlignment: VerticalAlignment.Center
                                    text: "Reconnect E2EE session"
                                    layoutProperties: StackLayoutProperties {
                                        spaceQuota: 1
                                    }
                                    textStyle {
                                        fontSize: FontSize.Medium
                                        color: Color.create(backend.primaryText)
                                    }
                                }
                            }
                        }
                    }
                }
            }
        }
    }
}
