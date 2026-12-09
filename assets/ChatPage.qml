import bb.cascades 1.4
import bb.cascades.pickers 1.0

Page {
    id: chatPage
    actionBarVisibility: ChromeVisibility.Hidden
    property string boundThreadId: ""
    property string draftText: ""
    property bool hasDraftText: false
    property real pageHeight: 720
    property real lastTouchY: 360
    property real reactPopupTop: 220
    property string reactTargetId: ""
    property bool reactTargetIsSelf: false
    property bool reactExpanded: false
    property bool attachMenuOpen: false
    property bool emojiPickerOpen: false
    property string votePollId: ""
    property string votePollQuestion: ""
    property string editTargetId: ""
    property string editTargetText: ""
    property string forwardTargetId: ""
    property bool bulkSelectMode: false
    property int bulkSelectedCount: 0
    property int bulkSelfSelectedCount: 0
    property variant bulkForwardIds: []
    property variant emojiStyle

    signal backRequested()

    onCreationCompleted: {
        backend.messageSent.connect(chatPage.clearComposer);
    }

    function updateReactPopupTop() {
        var estH = chatPage.reactExpanded ? ui.du(35.0) : ui.du(9.2);
        var safeTop = ui.du(10.5);
        var safeBottom = ui.du(11.0);
        var maxTop = Math.max(safeTop, chatPage.pageHeight - estH - safeBottom);
        var y = chatPage.lastTouchY - estH - ui.du(2.5);
        if (y < safeTop) {
            y = chatPage.lastTouchY + ui.du(3.0);
        }
        if (y < safeTop) {
            y = safeTop;
        } else if (y > maxTop) {
            y = maxTop;
        }
        chatPage.reactPopupTop = Math.round(y);
    }

    function openReactBar(messageId, isSelf, msgKind) {
        if (!messageId || messageId.length === 0 || msgKind == "unsent") {
            return;
        }
        chatPage.reactTargetId = messageId;
        chatPage.reactTargetIsSelf = !!isSelf;
        chatPage.reactExpanded = false;
        chatPage.updateReactPopupTop();
    }

    function closeReactBar() {
        chatPage.reactTargetId = "";
        chatPage.reactExpanded = false;
    }

    function pickReaction(emoji) {
        var mid = chatPage.reactTargetId;
        chatPage.closeReactBar();
        if (mid && mid.length > 0 && emoji && emoji.length > 0) {
            backend.reactMessage(mid, emoji);
        }
    }

    function clearComposer() {
        composer.text = "";
        chatPage.draftText = "";
        chatPage.hasDraftText = false;
        composer.requestFocus();
    }

    function openPin() {
        var sheet = pinSheetDef.createObject();
        sheet.open();
    }

    function openThreadInfo() {
        var sheet = threadInfoSheetDef.createObject();
        sheet.emojiStyle = chatPage.emojiStyle;
        sheet.unlockPinRequested.connect(chatPage.openPin);
        sheet.openImageRequested.connect(chatPage.openImage);
        sheet.open();
    }

    function openImage(url) {
        if (!url || url.length == 0) {
            return;
        }
        var sheet = imageViewerDef.createObject();
        sheet.setImage(url);
        sheet.open();
    }

    function openVideoPlayer(path, name, mime) {
        if (!path || path.length == 0) {
            return;
        }
        var sheet = videoPlayerDef.createObject();
        sheet.setVideo(path, name || "", mime || "");
        sheet.open();
    }

    function openPollVoteSheet(pollId, question, options) {
        if (!pollId || pollId.length === 0 || !options || options.length === 0) {
            return;
        }
        chatPage.votePollId = "" + pollId;
        chatPage.votePollQuestion = question ? ("" + question) : "";
        pollOptionsModel.clear();
        for (var i = 0; i < options.length; i++) {
            var opt = options[i];
            if (!opt) {
                continue;
            }
            pollOptionsModel.append({
                "id": "" + opt.id,
                "text": opt.text ? ("" + opt.text) : "",
                "votes": opt.votes ? opt.votes : 0,
                "selected": !!opt.selected
            });
        }
        pollVoteSheet.open();
    }

    function cancelEdit() {
        chatPage.editTargetId = "";
        chatPage.editTargetText = "";
    }

    function startEdit(messageId, msgText) {
        if (!messageId || messageId.length === 0 || !msgText || msgText.length === 0) {
            return;
        }
        backend.clearReplyTarget();
        chatPage.editTargetId = "" + messageId;
        chatPage.editTargetText = "" + msgText;
        composer.text = chatPage.editTargetText;
        chatPage.draftText = chatPage.editTargetText;
        chatPage.hasDraftText = true;
        composer.requestFocus();
    }

    function rebuildForwardModel(query) {
        forwardModel.clear();
        var q = query ? ("" + query).trim().toLowerCase() : "";
        var all = backend.allThreadsList();
        for (var i = 0; i < all.length; i++) {
            var th = all[i];
            if (!th || !th.id || th.id == backend.activeThreadId) {
                continue;
            }
            var nm = th.name ? ("" + th.name) : "";
            if (q.length === 0 || nm.toLowerCase().indexOf(q) >= 0) {
                forwardModel.append({
                    "id": "" + th.id,
                    "name": nm,
                    "snippet": th.snippet ? ("" + th.snippet) : ""
                });
            }
        }
    }

    function openForwardSheet(messageId) {
        if (!messageId || messageId.length === 0) {
            return;
        }
        chatPage.bulkForwardIds = [];
        chatPage.forwardTargetId = "" + messageId;
        forwardSearchField.text = "";
        chatPage.rebuildForwardModel("");
        forwardSheet.open();
    }

    function getSelectedMessages() {
        var sel = msgList.selectionList();
        var items = [];
        for (var i = 0; i < sel.length; ++i) {
            var idx = sel[i];
            var d = msgList.dataModel.data(idx);
            if (d && (!d.row_type || d.row_type == "msg") && d.id && d.id.length > 0 && d.kind != "unsent") {
                items.push({
                    "row": (idx && idx.length > 0) ? idx[0] : 0,
                    "id": "" + d.id,
                    "text": d.text ? ("" + d.text) : "",
                    "sender_name": d.sender_name ? ("" + d.sender_name) : "",
                    "is_self": !!d.is_self,
                    "kind": d.kind ? ("" + d.kind) : ""
                });
            }
        }
        // BottomToTop model: higher index is older, so descending row gives chronological order.
        items.sort(function(a, b) {
            return b.row - a.row;
        });
        return items;
    }

    function updateBulkCounts() {
        var msgs = chatPage.getSelectedMessages();
        var selfCount = 0;
        for (var i = 0; i < msgs.length; ++i) {
            if (msgs[i].is_self) {
                selfCount++;
            }
        }
        chatPage.bulkSelectedCount = msgs.length;
        chatPage.bulkSelfSelectedCount = selfCount;
    }

    function enterBulkSelect(indexPath) {
        chatPage.closeReactBar();
        chatPage.attachMenuOpen = false;
        chatPage.emojiPickerOpen = false;
        chatPage.bulkSelectMode = true;
        msgList.clearSelection();
        if (indexPath && indexPath.length > 0) {
            msgList.select(indexPath, true);
        }
        chatPage.updateBulkCounts();
    }

    function exitBulkSelect() {
        msgList.clearSelection();
        chatPage.bulkSelectedCount = 0;
        chatPage.bulkSelfSelectedCount = 0;
        chatPage.bulkForwardIds = [];
        chatPage.bulkSelectMode = false;
    }

    function bulkCopySelected() {
        var msgs = chatPage.getSelectedMessages();
        var parts = [];
        for (var i = 0; i < msgs.length; ++i) {
            if (msgs[i].text.length > 0) {
                parts.push(msgs[i]);
            }
        }
        if (parts.length === 0) {
            return;
        }
        if (parts.length === 1) {
            backend.copyText(parts[0].text);
        } else {
            var lines = [];
            for (var j = 0; j < parts.length; ++j) {
                var who = parts[j].is_self ? "You" : parts[j].sender_name;
                lines.push((who.length > 0 ? (who + ": ") : "") + parts[j].text);
            }
            backend.copyText(lines.join("\n"));
        }
        chatPage.exitBulkSelect();
    }

    function bulkForwardSelected() {
        var msgs = chatPage.getSelectedMessages();
        var ids = [];
        for (var i = 0; i < msgs.length; ++i) {
            if (msgs[i].kind != "call" && msgs[i].kind != "poll") {
                ids.push(msgs[i].id);
            }
        }
        if (ids.length === 0) {
            return;
        }
        chatPage.bulkForwardIds = ids;
        chatPage.forwardTargetId = "";
        forwardSearchField.text = "";
        chatPage.rebuildForwardModel("");
        forwardSheet.open();
    }

    function bulkUnsendSelected() {
        var msgs = chatPage.getSelectedMessages();
        var ids = [];
        for (var i = 0; i < msgs.length; ++i) {
            if (msgs[i].is_self) {
                ids.push(msgs[i].id);
            }
        }
        if (ids.length === 0) {
            return;
        }
        backend.bulkUnsendMessages(ids);
        chatPage.exitBulkSelect();
    }

    function submitText() {
        chatPage.emojiPickerOpen = false;
        var val = chatPage.draftText.length > 0 ? chatPage.draftText : composer.text;
        if (val && val.trim().length > 0 && backend.connected) {
            if (chatPage.editTargetId.length > 0) {
                backend.editMessage(chatPage.editTargetId, val);
                chatPage.cancelEdit();
                chatPage.clearComposer();
            } else {
                backend.sendMessage(val);
                composer.requestFocus();
            }
        }
    }

    function sendQuickLike() {
        if (backend.connected) {
            backend.sendMessage("\uD83D\uDC4D");
        }
    }

    Container {
        horizontalAlignment: HorizontalAlignment.Fill
        verticalAlignment: VerticalAlignment.Fill
        background: Color.create(backend.pageBg)
        layout: DockLayout {
        }
        attachedObjects: [
            LayoutUpdateHandler {
                onLayoutFrameChanged: {
                    if (layoutFrame.height > 0) {
                        chatPage.pageHeight = layoutFrame.height;
                    }
                }
            }
        ]

        Container {
            horizontalAlignment: HorizontalAlignment.Fill
            verticalAlignment: VerticalAlignment.Fill
            layout: StackLayout {
                orientation: LayoutOrientation.TopToBottom
            }

        // Messenger Top Header Bar: Back + Tappable Profile + Call + Info
        Container {
            horizontalAlignment: HorizontalAlignment.Fill
            minHeight: ui.du(10.0)
            background: Color.create(backend.composerBarBg)
            leftPadding: ui.du(1.2)
            rightPadding: ui.du(1.0)
            topPadding: ui.du(0.9)
            bottomPadding: ui.du(0.9)
            layout: StackLayout {
                orientation: LayoutOrientation.LeftToRight
            }

            // Back button
            Container {
                preferredWidth: ui.du(7.4)
                preferredHeight: ui.du(7.4)
                verticalAlignment: VerticalAlignment.Center
                focusPolicy: FocusPolicy.Key
                layout: DockLayout {
                }
                gestureHandlers: [
                    TapHandler {
                        onTapped: {
                            chatPage.backRequested();
                        }
                    }
                ]
                keyListeners: [
                    KeyListener {
                        onKeyReleased: {
                            if (event.key == 13 || event.key == 10) {
                                chatPage.backRequested();
                            }
                        }
                    }
                ]
                ImageView {
                    imageSource: "asset:///icons/ic_back.png"
                    filterColor: Color.create("#0084FF")
                    loadEffect: ImageViewLoadEffect.None
                    preferredWidth: ui.du(5.4)
                    preferredHeight: ui.du(5.4)
                    horizontalAlignment: HorizontalAlignment.Center
                    verticalAlignment: VerticalAlignment.Center
                }
            }

            // Tappable Profile Area (Avatar + Name + Status -> Chat Info Sheet)
            Container {
                layoutProperties: StackLayoutProperties {
                    spaceQuota: 1
                }
                verticalAlignment: VerticalAlignment.Center
                focusPolicy: FocusPolicy.Key
                layout: StackLayout {
                    orientation: LayoutOrientation.LeftToRight
                }
                gestureHandlers: [
                    TapHandler {
                        onTapped: {
                            chatPage.openThreadInfo();
                        }
                    }
                ]
                keyListeners: [
                    KeyListener {
                        onKeyReleased: {
                            if (event.key == 13 || event.key == 10) {
                                chatPage.openThreadInfo();
                            }
                        }
                    }
                ]

                Container {
                    preferredWidth: ui.du(6.4)
                    preferredHeight: ui.du(6.4)
                    verticalAlignment: VerticalAlignment.Center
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
                                fontSize: FontSize.Medium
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
                        preferredWidth: ui.du(2.0)
                        preferredHeight: ui.du(2.0)
                        layout: DockLayout {
                        }
                        ImageView {
                            imageSource: "asset:///icons/circle.png"
                            filterColor: Color.create(backend.composerBarBg)
                            loadEffect: ImageViewLoadEffect.None
                            horizontalAlignment: HorizontalAlignment.Fill
                            verticalAlignment: VerticalAlignment.Fill
                        }
                        ImageView {
                            imageSource: "asset:///icons/circle.png"
                            filterColor: Color.create("#22C55E")
                            loadEffect: ImageViewLoadEffect.None
                            preferredWidth: ui.du(1.4)
                            preferredHeight: ui.du(1.4)
                            horizontalAlignment: HorizontalAlignment.Center
                            verticalAlignment: VerticalAlignment.Center
                        }
                    }
                }

                Container {
                    leftPadding: ui.du(1.4)
                    rightPadding: ui.du(0.8)
                    verticalAlignment: VerticalAlignment.Center
                    layoutProperties: StackLayoutProperties {
                        spaceQuota: 1
                    }
                    layout: StackLayout {
                        orientation: LayoutOrientation.TopToBottom
                    }

                    Container {
                        horizontalAlignment: HorizontalAlignment.Fill
                        layout: StackLayout {
                            orientation: LayoutOrientation.LeftToRight
                        }

                        Label {
                            text: backend.activeThreadName
                            textFormat: TextFormat.Plain
                            multiline: false
                            topMargin: 0
                            bottomMargin: 0
                            verticalAlignment: VerticalAlignment.Center
                            textStyle {
                                base: chatPage.emojiStyle
                                fontSize: FontSize.Large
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
                                filterColor: Color.create(backend.secondaryText)
                                loadEffect: ImageViewLoadEffect.None
                                preferredWidth: ui.du(2.4)
                                preferredHeight: ui.du(2.4)
                            }
                        }
                    }

                    Label {
                        text: backend.activeThreadStatusText
                        topMargin: ui.du(0.1)
                        bottomMargin: 0
                        textStyle {
                            fontSize: FontSize.XSmall
                            color: backend.activeThreadTypingText.length > 0 ? Color.create("#0084FF") : (backend.activeThreadOnline ? Color.create("#22C55E") : Color.create(backend.secondaryText))
                        }
                    }
                }
            }

            // Top Call Button
            Container {
                visible: backend.activeThreadCanCall
                opacity: (backend.connected && !backend.callActive) ? 1.0 : 0.4
                preferredWidth: ui.du(7.8)
                preferredHeight: ui.du(7.8)
                verticalAlignment: VerticalAlignment.Center
                focusPolicy: FocusPolicy.Key
                layout: DockLayout {
                }
                gestureHandlers: [
                    TapHandler {
                        onTapped: {
                            if (backend.connected && !backend.callActive) {
                                backend.startCall();
                            }
                        }
                    }
                ]
                keyListeners: [
                    KeyListener {
                        onKeyReleased: {
                            if ((event.key == 13 || event.key == 10) && backend.connected && !backend.callActive) {
                                backend.startCall();
                            }
                        }
                    }
                ]
                ImageView {
                    imageSource: "asset:///icons/circle.png"
                    filterColor: Color.create(backend.surfaceBg)
                    loadEffect: ImageViewLoadEffect.None
                    horizontalAlignment: HorizontalAlignment.Fill
                    verticalAlignment: VerticalAlignment.Fill
                }
                ImageView {
                    imageSource: "asset:///icons/ic_call.png"
                    filterColor: Color.create("#0084FF")
                    loadEffect: ImageViewLoadEffect.None
                    preferredWidth: ui.du(5.8)
                    preferredHeight: ui.du(5.8)
                    horizontalAlignment: HorizontalAlignment.Center
                    verticalAlignment: VerticalAlignment.Center
                }
            }

            // Top Video Call Button
            Container {
                visible: backend.activeThreadCanCall
                leftMargin: ui.du(0.8)
                opacity: (backend.connected && !backend.callActive) ? 1.0 : 0.4
                preferredWidth: ui.du(7.8)
                preferredHeight: ui.du(7.8)
                verticalAlignment: VerticalAlignment.Center
                focusPolicy: FocusPolicy.Key
                layout: DockLayout {
                }
                gestureHandlers: [
                    TapHandler {
                        onTapped: {
                            if (backend.connected && !backend.callActive) {
                                backend.startCall("video");
                            }
                        }
                    }
                ]
                keyListeners: [
                    KeyListener {
                        onKeyReleased: {
                            if ((event.key == 13 || event.key == 10) && backend.connected && !backend.callActive) {
                                backend.startCall("video");
                            }
                        }
                    }
                ]
                ImageView {
                    imageSource: "asset:///icons/circle.png"
                    filterColor: Color.create(backend.surfaceBg)
                    loadEffect: ImageViewLoadEffect.None
                    horizontalAlignment: HorizontalAlignment.Fill
                    verticalAlignment: VerticalAlignment.Fill
                }
                ImageView {
                    imageSource: "asset:///icons/ic_video_call.png"
                    filterColor: Color.create("#0084FF")
                    loadEffect: ImageViewLoadEffect.None
                    preferredWidth: ui.du(5.4)
                    preferredHeight: ui.du(5.4)
                    horizontalAlignment: HorizontalAlignment.Center
                    verticalAlignment: VerticalAlignment.Center
                }
            }

            // Top Info Button
            Container {
                leftMargin: ui.du(0.8)
                preferredWidth: ui.du(7.8)
                preferredHeight: ui.du(7.8)
                verticalAlignment: VerticalAlignment.Center
                focusPolicy: FocusPolicy.Key
                layout: DockLayout {
                }
                gestureHandlers: [
                    TapHandler {
                        onTapped: {
                            chatPage.openThreadInfo();
                        }
                    }
                ]
                keyListeners: [
                    KeyListener {
                        onKeyReleased: {
                            if (event.key == 13 || event.key == 10) {
                                chatPage.openThreadInfo();
                            }
                        }
                    }
                ]
                ImageView {
                    imageSource: "asset:///icons/circle.png"
                    filterColor: Color.create(backend.surfaceBg)
                    loadEffect: ImageViewLoadEffect.None
                    horizontalAlignment: HorizontalAlignment.Fill
                    verticalAlignment: VerticalAlignment.Fill
                }
                ImageView {
                    imageSource: "asset:///icons/ic_info.png"
                    filterColor: Color.create("#0084FF")
                    loadEffect: ImageViewLoadEffect.None
                    preferredWidth: ui.du(5.8)
                    preferredHeight: ui.du(5.8)
                    horizontalAlignment: HorizontalAlignment.Center
                    verticalAlignment: VerticalAlignment.Center
                }
            }
        }

        Container {
            horizontalAlignment: HorizontalAlignment.Fill
            preferredHeight: backend.lightMode ? ui.px(2) : ui.px(1)
            background: Color.create(backend.dividerColor)
        }

        Container {
            visible: backend.busy
            horizontalAlignment: HorizontalAlignment.Fill
            topPadding: ui.du(0.8)
            bottomPadding: ui.du(0.8)
            Container {
                horizontalAlignment: HorizontalAlignment.Center
                ActivityIndicator {
                    running: backend.busy
                    preferredWidth: ui.du(4)
                    preferredHeight: ui.du(4)
                }
            }
        }

        CallBanner {
        }

        ListView {
            id: msgList
            property variant emojiStyle: chatPage.emojiStyle
            property bool bulkSelectMode: chatPage.bulkSelectMode
            scrollRole: chatPage.emojiPickerOpen ? ScrollRole.None : ScrollRole.Main
            horizontalAlignment: HorizontalAlignment.Fill
            layoutProperties: StackLayoutProperties {
                spaceQuota: 1
            }
            layout: StackListLayout {
                orientation: LayoutOrientation.BottomToTop
            }
            dataModel: backend.messagesModel

            function startBulkSelect(indexPath) {
                chatPage.enterBulkSelect(indexPath);
            }

            onSelectionChanged: {
                chatPage.updateBulkCounts();
            }

            onTriggered: {
                if (!chatPage.bulkSelectMode) {
                    return;
                }
                var item = dataModel.data(indexPath);
                if (item && (!item.row_type || item.row_type == "msg") && item.id && item.id.length > 0 && item.kind != "unsent") {
                    msgList.toggleSelection(indexPath);
                }
            }

            attachedObjects: [
                ListScrollStateHandler {
                    id: msgScrollHandler
                    property bool userScrolled: false
                    onScrollingChanged: {
                        if (scrolling) {
                            userScrolled = true;
                        } else if (atEnd && userScrolled && backend.hasMoreHistory && !backend.busy) {
                            backend.loadOlderMessages();
                        }
                    }
                    onAtEndChanged: {
                        if (atEnd && userScrolled && backend.hasMoreHistory && !backend.busy) {
                            backend.loadOlderMessages();
                        }
                    }
                }
            ]

            function itemType(data, indexPath) {
                if (data && (data.row_type == "date" || data.row_type == "system" || data.row_type == "system_toggle" || data.row_type == "poll")) {
                    return data.row_type;
                }
                return "msg";
            }

            function openPollVote(pollId, question, options) {
                chatPage.openPollVoteSheet(pollId, question, options);
            }

            function expandSystemRun(runKey) {
                backend.expandSystemRun(runKey);
            }

            function openLink(url) {
                backend.openUrl(url);
            }

            function openFile(path, name, mime) {
                backend.openFile(path, name, mime);
            }

            function openPhoto(url) {
                chatPage.openImage(url);
            }

            function openVideo(path, name, mime) {
                chatPage.openVideoPlayer(path, name, mime);
            }

            function copyText(text) {
                backend.copyText(text);
            }

            function recordTouchY(wy) {
                if (wy && wy > 0) {
                    chatPage.lastTouchY = wy;
                }
            }

            function openReactPicker(messageId, isSelf, msgKind) {
                chatPage.openReactBar(messageId, isSelf, msgKind);
            }

            function truncText(s, maxLen) {
                if (!s || s.length <= maxLen) {
                    return s || "";
                }
                return s.substring(0, maxLen) + "...";
            }

            function domainOfUrl(u) {
                if (!u || u.length === 0) {
                    return "";
                }
                var s = u.replace(/^https?:\/\//i, "");
                var sl = s.indexOf("/");
                if (sl >= 0) {
                    s = s.substring(0, sl);
                }
                var q = s.indexOf("?");
                if (q >= 0) {
                    s = s.substring(0, q);
                }
                if (s.indexOf("www.") === 0) {
                    s = s.substring(4);
                }
                return s;
            }

            function linkFooterText(u, title) {
                var urlStr = u ? ("" + u).replace(/^\s+|\s+$/g, "") : "";
                if (urlStr.length === 0) {
                    return "";
                }
                if (title && urlStr == ("" + title).replace(/^\s+|\s+$/g, "")) {
                    return "";
                }
                if (urlStr.length > 60) {
                    var dom = msgList.domainOfUrl(urlStr);
                    return dom.length > 0 ? dom : msgList.truncText(urlStr, 60);
                }
                return urlStr;
            }

            function replyMsg(messageId, senderName, msgText) {
                chatPage.cancelEdit();
                backend.setReplyTarget(messageId, senderName, msgText);
                composer.requestFocus();
            }

            function startEditMsg(messageId, msgText) {
                chatPage.startEdit(messageId, msgText);
            }

            function forwardMsg(messageId) {
                chatPage.openForwardSheet(messageId);
            }

            function unsendMsg(messageId) {
                backend.unsendMessage(messageId);
            }

            function callBack() {
                backend.startCall();
            }

            function photoDispW(w, h) {
                if (!w || !h || w <= 0 || h <= 0) {
                    return ui.du(34);
                }
                var maxW = ui.du(46);
                var maxH = ui.du(44);
                var scale = Math.min(maxW / w, maxH / h);
                if (scale > 1.8) {
                    scale = 1.8;
                }
                return Math.max(ui.du(12), Math.round(w * scale));
            }

            function photoDispH(w, h) {
                if (!w || !h || w <= 0 || h <= 0) {
                    return ui.du(34);
                }
                var maxW = ui.du(46);
                var maxH = ui.du(44);
                var scale = Math.min(maxW / w, maxH / h);
                if (scale > 1.8) {
                    scale = 1.8;
                }
                return Math.max(ui.du(12), Math.round(h * scale));
            }

            listItemComponents: [
                ListItemComponent {
                    type: "date"
                    Container {
                        horizontalAlignment: HorizontalAlignment.Fill
                        preferredHeight: ui.du(4.7)
                        leftPadding: ui.du(2)
                        rightPadding: ui.du(2)
                        layout: StackLayout {
                            orientation: LayoutOrientation.LeftToRight
                        }

                        Container {
                            verticalAlignment: VerticalAlignment.Center
                            preferredHeight: ui.px(1)
                            background: Color.create(backend.dividerColor)
                            layoutProperties: StackLayoutProperties {
                                spaceQuota: 1
                            }
                        }

                        Label {
                            leftMargin: ui.du(1.2)
                            rightMargin: ui.du(1.2)
                            verticalAlignment: VerticalAlignment.Center
                            text: ListItemData.date_label
                            textStyle {
                                fontSize: FontSize.XXSmall
                                fontWeight: FontWeight.Bold
                                color: Color.create(backend.secondaryText)
                            }
                        }

                        Container {
                            verticalAlignment: VerticalAlignment.Center
                            preferredHeight: ui.px(1)
                            background: Color.create(backend.dividerColor)
                            layoutProperties: StackLayoutProperties {
                                spaceQuota: 1
                            }
                        }
                    }
                },
                ListItemComponent {
                    type: "system"
                    Container {
                        horizontalAlignment: HorizontalAlignment.Fill
                        leftPadding: ui.du(3.0)
                        rightPadding: ui.du(3.0)
                        topPadding: ui.du(0.4)
                        bottomPadding: ui.du(0.4)
                        layout: StackLayout {
                            orientation: LayoutOrientation.LeftToRight
                        }
                        Label {
                            layoutProperties: StackLayoutProperties {
                                spaceQuota: 1
                            }
                            text: ListItemData.text || ""
                            textFormat: TextFormat.Plain
                            multiline: true
                            textStyle {
                                fontSize: FontSize.XXSmall
                                color: Color.create(backend.secondaryText)
                                textAlign: TextAlign.Center
                            }
                        }
                    }
                },
                ListItemComponent {
                    type: "system_toggle"
                    Container {
                        id: sysToggleRow
                        horizontalAlignment: HorizontalAlignment.Fill
                        leftPadding: ui.du(3.0)
                        rightPadding: ui.du(3.0)
                        topPadding: ui.du(0.35)
                        bottomPadding: ui.du(0.7)
                        layout: StackLayout {
                            orientation: LayoutOrientation.LeftToRight
                        }
                        gestureHandlers: [
                            TapHandler {
                                onTapped: {
                                    sysToggleRow.ListItem.view.expandSystemRun(ListItemData.run_key);
                                }
                            }
                        ]
                        Label {
                            layoutProperties: StackLayoutProperties {
                                spaceQuota: 1
                            }
                            text: ListItemData.label || backend.i18n.showAll
                            textFormat: TextFormat.Plain
                            textStyle {
                                fontSize: FontSize.XXSmall
                                fontWeight: FontWeight.Bold
                                color: Color.create("#2563EB")
                                textAlign: TextAlign.Center
                            }
                        }
                    }
                },
                ListItemComponent {
                    type: "poll"
                    Container {
                        id: pollRow
                        horizontalAlignment: HorizontalAlignment.Fill
                        leftPadding: ui.du(1.5)
                        rightPadding: ui.du(1.5)
                        topPadding: ui.du(0.9)
                        bottomPadding: ui.du(0.9)
                        layout: StackLayout {
                            orientation: LayoutOrientation.LeftToRight
                        }

                        Container {
                            layoutProperties: StackLayoutProperties {
                                spaceQuota: 1
                            }
                        }

                        Container {
                            preferredWidth: ui.du(58)
                            maxWidth: ui.du(60)
                            layout: DockLayout {
                            }

                            ImageView {
                                imageSource: "asset:///icons/bubble.amd"
                                filterColor: Color.create(backend.incomingBubbleBg)
                                loadEffect: ImageViewLoadEffect.None
                                horizontalAlignment: HorizontalAlignment.Fill
                                verticalAlignment: VerticalAlignment.Fill
                            }

                            Container {
                                horizontalAlignment: HorizontalAlignment.Fill
                                leftPadding: ui.du(1.4)
                                rightPadding: ui.du(1.4)
                                topPadding: ui.du(1.0)
                                bottomPadding: ui.du(1.0)
                                layout: StackLayout {
                                    orientation: LayoutOrientation.TopToBottom
                                }

                                Label {
                                    horizontalAlignment: HorizontalAlignment.Fill
                                    text: backend.i18n.pollTitle
                                    topMargin: 0
                                    bottomMargin: ui.du(0.25)
                                    textStyle {
                                        fontSize: FontSize.XXSmall
                                        fontWeight: FontWeight.Bold
                                        color: Color.create("#2563EB")
                                        textAlign: TextAlign.Center
                                    }
                                }

                                Label {
                                    horizontalAlignment: HorizontalAlignment.Fill
                                    text: ListItemData.poll_question && ListItemData.poll_question.length > 0 ? ListItemData.poll_question : (ListItemData.text || "")
                                    textFormat: TextFormat.Plain
                                    multiline: true
                                    topMargin: 0
                                    bottomMargin: 0
                                    textStyle {
                                        base: pollRow.ListItem.view.emojiStyle
                                        fontSize: FontSize.Small
                                        fontWeight: FontWeight.Bold
                                        color: Color.create(backend.incomingText)
                                        textAlign: TextAlign.Center
                                    }
                                }

                                Label {
                                    visible: ListItemData.poll_options_summary && ListItemData.poll_options_summary.length > 0
                                    horizontalAlignment: HorizontalAlignment.Fill
                                    text: ListItemData.poll_options_summary || ""
                                    textFormat: TextFormat.Plain
                                    multiline: true
                                    topMargin: ui.du(0.6)
                                    bottomMargin: 0
                                    textStyle {
                                        base: pollRow.ListItem.view.emojiStyle
                                        fontSize: backend.fontSizeLevel == 0 ? FontSize.Small : (backend.fontSizeLevel == 2 ? FontSize.Large : (backend.fontSizeLevel == 3 ? FontSize.XLarge : (backend.fontSizeLevel == 4 ? FontSize.XXLarge : FontSize.Medium)))
                                        color: Color.create(backend.incomingText)
                                    }
                                }

                                Container {
                                    visible: ListItemData.poll_id && ListItemData.poll_id.length > 0 && ListItemData.poll_options && ListItemData.poll_options.length > 0
                                    topPadding: ui.du(0.85)
                                    horizontalAlignment: HorizontalAlignment.Fill
                                    Button {
                                        horizontalAlignment: HorizontalAlignment.Fill
                                        text: backend.i18n.vote
                                        enabled: backend.connected
                                        focusPolicy: FocusPolicy.None
                                        onClicked: {
                                            pollRow.ListItem.view.openPollVote(ListItemData.poll_id, ListItemData.poll_question || "", ListItemData.poll_options);
                                        }
                                    }
                                }

                                Label {
                                    visible: ListItemData.timeLabel && ListItemData.timeLabel.length > 0
                                    horizontalAlignment: HorizontalAlignment.Fill
                                    text: ListItemData.timeLabel || ""
                                    topMargin: ui.du(0.55)
                                    bottomMargin: 0
                                    textStyle {
                                        fontSize: FontSize.XXSmall
                                        color: Color.create(backend.incomingTimeText)
                                        textAlign: TextAlign.Center
                                    }
                                }
                            }
                        }

                        Container {
                            layoutProperties: StackLayoutProperties {
                                spaceQuota: 1
                            }
                        }
                    }
                },
                ListItemComponent {
                    type: "msg"
                    Container {
                        id: msgRow
                        horizontalAlignment: HorizontalAlignment.Fill
                        leftPadding: ui.du(1.4)
                        rightPadding: ui.du(1.4)
                        topPadding: ListItemData.grouped_above ? ui.du(0.35) : ui.du(1.0)
                        bottomPadding: ListItemData.grouped_below ? ui.du(0.15) : ui.du(0.35)
                        background: (msgRow.ListItem.view && msgRow.ListItem.view.bulkSelectMode && msgRow.ListItem.selected) ? Color.create(backend.lightMode ? "#DBEAFE" : "#172554") : Color.Transparent
                        layout: StackLayout {
                            orientation: LayoutOrientation.LeftToRight
                        }
                        onTouchCapture: {
                            if (event.touchType == TouchType.Down) {
                                msgRow.ListItem.view.recordTouchY(event.windowY);
                            }
                        }
                        contextActions: [
                            ActionSet {
                                title: ListItemData.is_self ? "You" : (ListItemData.sender_name || "")
                                subtitle: ListItemData.timeLabel || ""
                                actions: [
                                    ActionItem {
                                        title: backend.i18n.selectItems
                                        imageSource: "asset:///icons/ic_copy.png"
                                        enabled: ListItemData.id && ListItemData.id.length > 0 && ListItemData.kind != "unsent"
                                        onTriggered: {
                                            msgRow.ListItem.view.startBulkSelect(msgRow.ListItem.indexPath);
                                        }
                                    },
                                    ActionItem {
                                        title: backend.i18n.react
                                        imageSource: "asset:///icons/ic_react.png"
                                        enabled: backend.connected && ListItemData.id && ListItemData.id.length > 0 && ListItemData.kind != "unsent"
                                        onTriggered: {
                                            msgRow.ListItem.view.openReactPicker(ListItemData.id, ListItemData.is_self, ListItemData.kind || "");
                                        }
                                    },
                                    ActionItem {
                                        title: backend.i18n.reply
                                        imageSource: "asset:///icons/ic_reply.png"
                                        enabled: backend.connected && ListItemData.id && ListItemData.id.length > 0 && ListItemData.kind != "unsent"
                                        onTriggered: {
                                            var sName = ListItemData.is_self ? "You" : (ListItemData.sender_name || "");
                                            msgRow.ListItem.view.replyMsg(ListItemData.id, sName, ListItemData.text || "");
                                        }
                                    },
                                    ActionItem {
                                        title: backend.i18n.copyText
                                        imageSource: "asset:///icons/ic_copy.png"
                                        enabled: ListItemData.text && ListItemData.text.length > 0 && ListItemData.kind != "unsent"
                                        onTriggered: {
                                            msgRow.ListItem.view.copyText(ListItemData.text);
                                        }
                                    },
                                    ActionItem {
                                        title: backend.i18n.openPhoto
                                        imageSource: "asset:///icons/ic_image.png"
                                        enabled: ListItemData.image_url && ListItemData.image_url.length > 0
                                        onTriggered: {
                                            msgRow.ListItem.view.openPhoto(ListItemData.image_url);
                                        }
                                    },
                                    ActionItem {
                                        title: backend.i18n.openLink
                                        imageSource: "asset:///icons/ic_link.png"
                                        enabled: ListItemData.link_url && ListItemData.link_url.length > 0
                                        onTriggered: {
                                            msgRow.ListItem.view.openLink(ListItemData.link_url);
                                        }
                                    },
                                    ActionItem {
                                        title: backend.i18n.forward
                                        imageSource: "asset:///icons/ic_send.png"
                                        enabled: backend.connected && ListItemData.id && ListItemData.id.length > 0 && ListItemData.kind != "unsent" && ListItemData.kind != "call" && ListItemData.kind != "poll"
                                        onTriggered: {
                                            msgRow.ListItem.view.forwardMsg(ListItemData.id);
                                        }
                                    },
                                    ActionItem {
                                        title: backend.i18n.edit
                                        imageSource: "asset:///icons/ic_copy.png"
                                        enabled: backend.connected && ListItemData.is_self && ListItemData.id && ListItemData.id.length > 0 && ListItemData.kind != "unsent" && ListItemData.kind != "call" && ListItemData.kind != "poll" && ListItemData.text && ListItemData.text.length > 0
                                        onTriggered: {
                                            msgRow.ListItem.view.startEditMsg(ListItemData.id, ListItemData.text);
                                        }
                                    },
                                    ActionItem {
                                        title: backend.i18n.unsend
                                        imageSource: "asset:///icons/ic_unsend.png"
                                        enabled: backend.connected && ListItemData.is_self && ListItemData.id && ListItemData.id.length > 0 && ListItemData.kind != "unsent"
                                        onTriggered: {
                                            msgRow.ListItem.view.unsendMsg(ListItemData.id);
                                        }
                                    }
                                ]
                            }
                        ]

                        Container {
                            visible: msgRow.ListItem.view && msgRow.ListItem.view.bulkSelectMode
                            preferredWidth: ui.du(4.2)
                            preferredHeight: ui.du(4.2)
                            rightMargin: ui.du(1.0)
                            verticalAlignment: VerticalAlignment.Center
                            layout: DockLayout {
                            }
                            ImageView {
                                imageSource: "asset:///icons/circle.png"
                                filterColor: msgRow.ListItem.selected ? Color.create("#0084FF") : Color.create(backend.dividerColor)
                                loadEffect: ImageViewLoadEffect.None
                                horizontalAlignment: HorizontalAlignment.Fill
                                verticalAlignment: VerticalAlignment.Fill
                            }
                            Label {
                                visible: msgRow.ListItem.selected
                                text: "\u2713"
                                horizontalAlignment: HorizontalAlignment.Center
                                verticalAlignment: VerticalAlignment.Center
                                textStyle {
                                    fontSize: FontSize.Small
                                    fontWeight: FontWeight.Bold
                                    color: Color.White
                                }
                            }
                        }

                        Container {
                            visible: ListItemData.is_self
                            layoutProperties: StackLayoutProperties {
                                spaceQuota: 1
                            }
                        }

                        // OLED Glow 9-slice bubble container
                        Container {
                            maxWidth: ui.du(54)
                            layout: DockLayout {
                            }

                            ImageView {
                                visible: ListItemData.is_self
                                imageSource: "asset:///icons/bubble_out_glow.amd"
                                loadEffect: ImageViewLoadEffect.None
                                horizontalAlignment: HorizontalAlignment.Fill
                                verticalAlignment: VerticalAlignment.Fill
                            }

                            ImageView {
                                visible: !ListItemData.is_self
                                imageSource: "asset:///icons/bubble.amd"
                                filterColor: Color.create(backend.incomingBubbleBg)
                                loadEffect: ImageViewLoadEffect.None
                                horizontalAlignment: HorizontalAlignment.Fill
                                verticalAlignment: VerticalAlignment.Fill
                            }

                            Container {
                                leftPadding: ListItemData.photo_only ? ui.du(0.45) : ui.du(1.4)
                                rightPadding: ListItemData.photo_only ? ui.du(0.45) : ui.du(1.4)
                                topPadding: ListItemData.photo_only ? ui.du(0.45) : ui.du(0.95)
                                bottomPadding: ListItemData.photo_only ? ui.du(0.45) : (ListItemData.show_time ? ui.du(0.8) : ui.du(0.9))
                                layout: StackLayout {
                                    orientation: LayoutOrientation.TopToBottom
                                }

                                Container {
                                    visible: !ListItemData.is_self && !backend.activeThreadCanCall && !ListItemData.grouped_above
                                    bottomPadding: ui.du(0.3)
                                    Label {
                                        text: ListItemData.sender_name
                                        topMargin: 0
                                        bottomMargin: 0
                                        textStyle {
                                            fontSize: FontSize.Small
                                            fontWeight: FontWeight.Bold
                                            color: Color.create(backend.secondaryText)
                                        }
                                    }
                                }

                                Container {
                                    visible: ListItemData.reply_to_text && ListItemData.reply_to_text.length > 0
                                    horizontalAlignment: HorizontalAlignment.Fill
                                    bottomPadding: ui.du(0.5)
                                    layout: DockLayout {
                                    }
                                    ImageView {
                                        imageSource: "asset:///icons/bubble.amd"
                                        filterColor: ListItemData.is_self ? Color.create("#4E32CC") : Color.create(backend.incomingSubCardBg)
                                        loadEffect: ImageViewLoadEffect.None
                                        horizontalAlignment: HorizontalAlignment.Fill
                                        verticalAlignment: VerticalAlignment.Fill
                                    }
                                    Container {
                                        leftPadding: ui.du(1.0)
                                        rightPadding: ui.du(1.0)
                                        topPadding: ui.du(0.5)
                                        bottomPadding: ui.du(0.5)
                                        layout: StackLayout {
                                            orientation: LayoutOrientation.TopToBottom
                                        }
                                        Label {
                                            text: backend.i18n.replyingToPrefix + (ListItemData.reply_to_sender && ListItemData.reply_to_sender.length > 0 ? ListItemData.reply_to_sender : backend.i18n.messageWord)
                                            textStyle {
                                                fontSize: FontSize.XXSmall
                                                fontWeight: FontWeight.Bold
                                                color: ListItemData.is_self ? Color.create("#D6EAFF") : Color.create(backend.secondaryText)
                                            }
                                        }
                                        Label {
                                            text: ListItemData.reply_to_text
                                            textFormat: TextFormat.Plain
                                            textStyle {
                                                base: msgRow.ListItem.view.emojiStyle
                                                fontSize: FontSize.XSmall
                                                color: Color.create(ListItemData.is_self ? "#FFFFFF" : backend.incomingText)
                                            }
                                        }
                                    }
                                }

                                Container {
                                    visible: ListItemData.image_url && ListItemData.image_url.length > 0
                                    bottomPadding: ListItemData.photo_only ? 0 : ui.du(0.5)
                                    layout: DockLayout {
                                    }
                                    gestureHandlers: [
                                        TapHandler {
                                            onTapped: {
                                                if (ListItemData.is_video) {
                                                    if (ListItemData.file_path && ListItemData.file_path.length > 0) {
                                                        msgRow.ListItem.view.openVideo(ListItemData.file_path, ListItemData.file_name, ListItemData.file_mime);
                                                    }
                                                } else {
                                                    msgRow.ListItem.view.openPhoto(ListItemData.image_url);
                                                }
                                            }
                                        }
                                    ]
                                    ImageView {
                                        imageSource: ListItemData.image_url
                                        loadEffect: ImageViewLoadEffect.None
                                        scalingMethod: ScalingMethod.AspectFit
                                        preferredWidth: msgRow.ListItem.view.photoDispW(ListItemData.image_w, ListItemData.image_h)
                                        preferredHeight: msgRow.ListItem.view.photoDispH(ListItemData.image_w, ListItemData.image_h)
                                    }
                                    Container {
                                        visible: !!ListItemData.is_video
                                        preferredWidth: ui.du(8.2)
                                        preferredHeight: ui.du(8.2)
                                        horizontalAlignment: HorizontalAlignment.Center
                                        verticalAlignment: VerticalAlignment.Center
                                        layout: DockLayout {
                                        }
                                        ImageView {
                                            imageSource: "asset:///icons/circle.png"
                                            filterColor: Color.create("#AA000000")
                                            loadEffect: ImageViewLoadEffect.None
                                            horizontalAlignment: HorizontalAlignment.Fill
                                            verticalAlignment: VerticalAlignment.Fill
                                        }
                                        Label {
                                            text: (ListItemData.file_path && ListItemData.file_path.length > 0) ? "\u25B6" : "..."
                                            horizontalAlignment: HorizontalAlignment.Center
                                            verticalAlignment: VerticalAlignment.Center
                                            textStyle {
                                                fontSize: FontSize.Large
                                                fontWeight: FontWeight.Bold
                                                color: Color.White
                                            }
                                        }
                                    }
                                }

                                Container {
                                    visible: ListItemData.kind == "call"
                                    horizontalAlignment: HorizontalAlignment.Fill
                                    topMargin: ui.du(0.3)
                                    bottomMargin: ui.du(0.3)
                                    layout: DockLayout {
                                    }

                                    ImageView {
                                        imageSource: "asset:///icons/bubble.amd"
                                        filterColor: ListItemData.is_self ? Color.create("#4E32CC") : Color.create(backend.incomingSubCardBg)
                                        loadEffect: ImageViewLoadEffect.None
                                        horizontalAlignment: HorizontalAlignment.Fill
                                        verticalAlignment: VerticalAlignment.Fill
                                    }

                                    Container {
                                        horizontalAlignment: HorizontalAlignment.Fill
                                        leftPadding: ui.du(1.2)
                                        rightPadding: ui.du(1.2)
                                        topPadding: ui.du(0.9)
                                        bottomPadding: ui.du(0.9)
                                        layout: StackLayout {
                                            orientation: LayoutOrientation.TopToBottom
                                        }

                                        Label {
                                            text: ListItemData.text && ListItemData.text.length > 0 ? ListItemData.text : (ListItemData.call_type == "video" ? backend.i18n.videoCall : backend.i18n.voiceCall)
                                            multiline: true
                                            textStyle {
                                                fontSize: FontSize.Small
                                                fontWeight: FontWeight.Bold
                                                color: ListItemData.call_missed ? Color.create("#EF4444") : Color.create(ListItemData.is_self ? "#FFFFFF" : backend.incomingText)
                                            }
                                        }

                                        Container {
                                            visible: backend.activeThreadCanCall
                                            topPadding: ui.du(0.7)
                                            horizontalAlignment: HorizontalAlignment.Fill
                                            Button {
                                                horizontalAlignment: HorizontalAlignment.Fill
                                                text: backend.i18n.callBack
                                                enabled: backend.connected && !backend.callActive && backend.activeThreadCanCall
                                                focusPolicy: FocusPolicy.None
                                                onClicked: {
                                                    msgRow.ListItem.view.callBack();
                                                }
                                            }
                                        }
                                    }
                                }

                                Container {
                                    visible: (ListItemData.kind == "file" || (ListItemData.file_name && ListItemData.file_name.length > 0) || (ListItemData.file_path && ListItemData.file_path.length > 0)) && !(ListItemData.is_video && ListItemData.image_url && ListItemData.image_url.length > 0 && ListItemData.file_path && ListItemData.file_path.length > 0)
                                    horizontalAlignment: HorizontalAlignment.Fill
                                    topMargin: ui.du(0.3)
                                    bottomMargin: ui.du(0.3)
                                    layout: DockLayout {
                                    }

                                    ImageView {
                                        imageSource: "asset:///icons/bubble.amd"
                                        filterColor: ListItemData.is_self ? Color.create("#4E32CC") : Color.create(backend.incomingSubCardBg)
                                        loadEffect: ImageViewLoadEffect.None
                                        horizontalAlignment: HorizontalAlignment.Fill
                                        verticalAlignment: VerticalAlignment.Fill
                                    }

                                    Container {
                                        horizontalAlignment: HorizontalAlignment.Fill
                                        leftPadding: ui.du(1.2)
                                        rightPadding: ui.du(1.2)
                                        topPadding: ui.du(0.9)
                                        bottomPadding: ui.du(0.9)
                                        layout: StackLayout {
                                            orientation: LayoutOrientation.TopToBottom
                                        }

                                        Label {
                                            text: ListItemData.file_name && ListItemData.file_name.length > 0 ? ListItemData.file_name : backend.i18n.attachmentLabel
                                            multiline: true
                                            textStyle {
                                                fontSize: FontSize.Small
                                                fontWeight: FontWeight.Bold
                                                color: Color.create(ListItemData.is_self ? "#FFFFFF" : backend.incomingText)
                                            }
                                        }

                                        Container {
                                            visible: (ListItemData.file_size_label && ListItemData.file_size_label.length > 0) || (ListItemData.file_mime && ListItemData.file_mime.length > 0)
                                            Label {
                                                text: ListItemData.file_size_label && ListItemData.file_size_label.length > 0 ? ListItemData.file_size_label : ListItemData.file_mime
                                                textStyle {
                                                    fontSize: FontSize.XXSmall
                                                    color: ListItemData.is_self ? Color.create("#D6EAFF") : Color.create(backend.secondaryText)
                                                }
                                            }
                                        }

                                        Container {
                                            topPadding: ui.du(0.7)
                                            horizontalAlignment: HorizontalAlignment.Fill
                                            Button {
                                                horizontalAlignment: HorizontalAlignment.Fill
                                                text: ListItemData.file_path && ListItemData.file_path.length > 0 ? backend.i18n.open : backend.i18n.downloading
                                                enabled: ListItemData.file_path && ListItemData.file_path.length > 0
                                                focusPolicy: FocusPolicy.None
                                                onClicked: {
                                                    if (ListItemData.is_video) {
                                                        msgRow.ListItem.view.openVideo(ListItemData.file_path, ListItemData.file_name, ListItemData.file_mime);
                                                    } else {
                                                        msgRow.ListItem.view.openFile(ListItemData.file_path, ListItemData.file_name, ListItemData.file_mime);
                                                    }
                                                }
                                            }
                                        }
                                    }
                                }

                                Container {
                                    visible: ListItemData.text && ListItemData.text.length > 0 && ListItemData.kind != "call" && ListItemData.kind != "poll"
                                    horizontalAlignment: HorizontalAlignment.Fill
                                    Label {
                                        horizontalAlignment: HorizontalAlignment.Fill
                                        text: ListItemData.text || ""
                                        textFormat: TextFormat.Plain
                                        multiline: true
                                        topMargin: 0
                                        bottomMargin: 0
                                        textStyle {
                                            base: msgRow.ListItem.view.emojiStyle
                                            fontSize: backend.fontSizeLevel == 0 ? FontSize.Small : (backend.fontSizeLevel == 2 ? FontSize.Large : (backend.fontSizeLevel == 3 ? FontSize.XLarge : (backend.fontSizeLevel == 4 ? FontSize.XXLarge : FontSize.Medium)))
                                            color: Color.create(ListItemData.is_self ? "#FFFFFF" : backend.incomingText)
                                        }
                                    }
                                }

                                Container {
                                    visible: (ListItemData.link_title && ListItemData.link_title.length > 0) || (ListItemData.link_url && ListItemData.link_url.length > 0)
                                    horizontalAlignment: HorizontalAlignment.Fill
                                    topMargin: ui.du(0.6)
                                    bottomMargin: ui.du(0.3)
                                    layout: DockLayout {
                                    }
                                    gestureHandlers: [
                                        TapHandler {
                                            onTapped: {
                                                if (ListItemData.link_url && ListItemData.link_url.length > 0) {
                                                    msgRow.ListItem.view.openLink(ListItemData.link_url);
                                                }
                                            }
                                        }
                                    ]

                                    ImageView {
                                        imageSource: "asset:///icons/bubble.amd"
                                        filterColor: ListItemData.is_self ? Color.create("#4E32CC") : Color.create(backend.incomingSubCardBg)
                                        loadEffect: ImageViewLoadEffect.None
                                        horizontalAlignment: HorizontalAlignment.Fill
                                        verticalAlignment: VerticalAlignment.Fill
                                    }

                                    Container {
                                        horizontalAlignment: HorizontalAlignment.Fill
                                        layout: StackLayout {
                                            orientation: LayoutOrientation.TopToBottom
                                        }

                                        Container {
                                            visible: ListItemData.link_image_url && ListItemData.link_image_url.length > 0
                                            horizontalAlignment: HorizontalAlignment.Fill
                                            ImageView {
                                                imageSource: ListItemData.link_image_url
                                                loadEffect: ImageViewLoadEffect.None
                                                scalingMethod: ScalingMethod.AspectFill
                                                horizontalAlignment: HorizontalAlignment.Fill
                                                preferredWidth: ui.du(48)
                                                maxWidth: ui.du(50)
                                                preferredHeight: ui.du(20)
                                            }
                                        }

                                        Container {
                                            horizontalAlignment: HorizontalAlignment.Fill
                                            leftPadding: ui.du(1.1)
                                            rightPadding: ui.du(1.1)
                                            topPadding: ui.du(0.9)
                                            bottomPadding: ui.du(0.9)
                                            layout: StackLayout {
                                                orientation: LayoutOrientation.TopToBottom
                                            }

                                            Container {
                                                visible: ListItemData.link_title && ListItemData.link_title.length > 0
                                                Label {
                                                    text: msgRow.ListItem.view.truncText(ListItemData.link_title, 110)
                                                    multiline: true
                                                    textStyle {
                                                        fontSize: FontSize.Small
                                                        fontWeight: FontWeight.Bold
                                                        color: Color.create(ListItemData.is_self ? "#FFFFFF" : backend.incomingText)
                                                    }
                                                }
                                            }

                                            Container {
                                                visible: ListItemData.link_desc && ListItemData.link_desc.length > 0
                                                topMargin: ui.du(0.35)
                                                Label {
                                                    text: msgRow.ListItem.view.truncText(ListItemData.link_desc, 140)
                                                    multiline: true
                                                    textStyle {
                                                        fontSize: FontSize.XSmall
                                                        color: ListItemData.is_self ? Color.create("#D6EAFF") : Color.create(backend.secondaryText)
                                                    }
                                                }
                                            }

                                            Container {
                                                visible: msgRow.ListItem.view.linkFooterText(ListItemData.link_url, ListItemData.link_title).length > 0
                                                topMargin: ui.du(0.45)
                                                Label {
                                                    text: msgRow.ListItem.view.linkFooterText(ListItemData.link_url, ListItemData.link_title)
                                                    multiline: true
                                                    textStyle {
                                                        fontSize: FontSize.XXSmall
                                                        color: ListItemData.is_self ? Color.create("#E5F2FF") : Color.create(backend.incomingLinkColor)
                                                    }
                                                }
                                            }
                                        }
                                    }
                                }

                                Container {
                                    visible: ListItemData.reactionsText && ListItemData.reactionsText.length > 0
                                    topMargin: ui.du(0.4)
                                    layout: DockLayout {
                                    }
                                    ImageView {
                                        imageSource: "asset:///icons/bubble.amd"
                                        filterColor: ListItemData.is_self ? Color.create("#4E32CC") : Color.create(backend.incomingSubCardBg)
                                        loadEffect: ImageViewLoadEffect.None
                                        horizontalAlignment: HorizontalAlignment.Fill
                                        verticalAlignment: VerticalAlignment.Fill
                                    }
                                    Container {
                                        leftPadding: ui.du(0.9)
                                        rightPadding: ui.du(0.9)
                                        topPadding: ui.du(0.2)
                                        bottomPadding: ui.du(0.2)
                                        Label {
                                            text: ListItemData.reactionsText
                                            textFormat: TextFormat.Plain
                                            textStyle {
                                                base: msgRow.ListItem.view.emojiStyle
                                                fontSize: FontSize.XSmall
                                                color: Color.create(ListItemData.is_self ? "#FFFFFF" : backend.incomingText)
                                            }
                                        }
                                    }
                                }

                                Container {
                                    visible: ListItemData.show_time
                                    horizontalAlignment: HorizontalAlignment.Right
                                    topPadding: ui.du(0.3)
                                    Label {
                                        text: ListItemData.timeLabel
                                        textStyle {
                                            fontSize: FontSize.XXSmall
                                            color: ListItemData.is_self ? Color.create("#D6EAFF") : Color.create(backend.secondaryText)
                                        }
                                    }
                                }
                            }
                        }

                        Container {
                            visible: !ListItemData.is_self
                            layoutProperties: StackLayoutProperties {
                                spaceQuota: 1
                            }
                        }
                    }
                }
            ]
        }

        Container {
            visible: backend.activeThreadEncrypted && !backend.e2eeConnected
            horizontalAlignment: HorizontalAlignment.Fill
            background: Color.create(backend.lightMode ? "#FEF3C7" : "#3A2A00")
            leftPadding: ui.du(1.8)
            rightPadding: ui.du(1.8)
            topPadding: ui.du(1.0)
            bottomPadding: ui.du(1.0)

            Label {
                text: "E2EE: " + (
                    backend.e2eeStatus === "reconnecting" ? backend.i18n.e2eeReconnecting
                    : (backend.e2eeStatus === "registering" || backend.e2eeStatus === "re-registering") ? backend.i18n.e2eeRegistering
                    : (backend.e2eeStatus === "disconnected" || backend.e2eeStatus.indexOf("error") === 0) ? backend.i18n.e2eeDisconnected
                    : backend.i18n.e2eeConnecting
                )
                multiline: true
                textStyle {
                    fontSize: FontSize.XSmall
                    color: Color.create(backend.lightMode ? "#92400E" : "#FFD60A")
                }
            }
        }

        Container {
            visible: backend.activeThreadEncrypted && backend.e2eeConnected && !backend.historyEnrolled
            horizontalAlignment: HorizontalAlignment.Fill
            background: Color.create(backend.surfaceBg)
            leftPadding: ui.du(1.8)
            rightPadding: ui.du(1.8)
            topPadding: ui.du(0.9)
            bottomPadding: ui.du(0.9)

            Button {
                horizontalAlignment: HorizontalAlignment.Fill
                text: backend.i18n.enterPinBanner
                onClicked: {
                    chatPage.openPin();
                }
            }
        }

        Container {
            visible: backend.chatError.length > 0
            horizontalAlignment: HorizontalAlignment.Fill
            background: Color.create(backend.lightMode ? "#FEE2E2" : "#3D1515")
            leftPadding: ui.du(1.8)
            rightPadding: ui.du(1.8)
            topPadding: ui.du(1.0)
            bottomPadding: ui.du(1.0)

            Label {
                text: backend.chatError
                multiline: true
                textStyle {
                    fontSize: FontSize.XSmall
                    color: Color.create(backend.lightMode ? "#B91C1C" : "#FF9E9E")
                }
            }
        }

        Container {
            visible: chatPage.editTargetId.length > 0
            horizontalAlignment: HorizontalAlignment.Fill
            background: Color.create(backend.surfaceBg)
            leftPadding: ui.du(1.6)
            rightPadding: ui.du(1.4)
            topPadding: ui.du(0.8)
            bottomPadding: ui.du(0.8)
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
                    text: backend.i18n.editingMessage
                    textStyle {
                        fontSize: FontSize.XXSmall
                        fontWeight: FontWeight.Bold
                        color: Color.create("#0084FF")
                    }
                }
                Label {
                    text: chatPage.editTargetText
                    textFormat: TextFormat.Plain
                    textStyle {
                        base: chatPage.emojiStyle
                        fontSize: FontSize.XSmall
                        color: Color.create(backend.secondaryText)
                    }
                }
            }

            Container {
                verticalAlignment: VerticalAlignment.Center
                leftPadding: ui.du(1.0)
                Button {
                    text: backend.i18n.cancel
                    focusPolicy: FocusPolicy.None
                    onClicked: {
                        chatPage.cancelEdit();
                        chatPage.clearComposer();
                    }
                }
            }
        }

        Container {
            visible: backend.replyToId.length > 0 && chatPage.editTargetId.length == 0
            horizontalAlignment: HorizontalAlignment.Fill
            background: Color.create(backend.surfaceBg)
            leftPadding: ui.du(1.6)
            rightPadding: ui.du(1.4)
            topPadding: ui.du(0.8)
            bottomPadding: ui.du(0.8)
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
                    text: backend.i18n.replyingToPrefix + (backend.replyToSender.length > 0 ? backend.replyToSender : backend.i18n.messageWord)
                    textStyle {
                        fontSize: FontSize.XXSmall
                        fontWeight: FontWeight.Bold
                        color: Color.create("#0084FF")
                    }
                }
                Label {
                    text: backend.replyToText
                    textFormat: TextFormat.Plain
                    textStyle {
                        base: chatPage.emojiStyle
                        fontSize: FontSize.XSmall
                        color: Color.create(backend.secondaryText)
                    }
                }
            }

            Container {
                verticalAlignment: VerticalAlignment.Center
                leftPadding: ui.du(1.0)
                Button {
                    text: backend.i18n.cancel
                    focusPolicy: FocusPolicy.None
                    onClicked: {
                        backend.clearReplyTarget();
                    }
                }
            }
        }

        Container {
            horizontalAlignment: HorizontalAlignment.Fill
            preferredHeight: backend.lightMode ? ui.px(2) : ui.px(1)
            background: Color.create(backend.dividerColor)
        }

        Container {
            visible: backend.voiceRecording
            horizontalAlignment: HorizontalAlignment.Fill
            background: Color.create(backend.composerBarBg)
            leftPadding: ui.du(1.6)
            rightPadding: ui.du(1.4)
            topPadding: ui.du(1.0)
            bottomPadding: ui.du(1.0)
            layout: StackLayout {
                orientation: LayoutOrientation.LeftToRight
            }

            ImageView {
                imageSource: "asset:///icons/circle.png"
                filterColor: Color.create("#EF4444")
                loadEffect: ImageViewLoadEffect.None
                preferredWidth: ui.du(1.8)
                preferredHeight: ui.du(1.8)
                verticalAlignment: VerticalAlignment.Center
            }

            Label {
                leftMargin: ui.du(1.0)
                text: backend.i18n.recordingPrefix + backend.voiceDurationText
                verticalAlignment: VerticalAlignment.Center
                layoutProperties: StackLayoutProperties {
                    spaceQuota: 1
                }
                textStyle {
                    fontSize: FontSize.Medium
                    fontWeight: FontWeight.Bold
                    color: Color.create(backend.primaryText)
                }
            }

            Container {
                rightMargin: ui.du(0.8)
                verticalAlignment: VerticalAlignment.Center
                Button {
                    text: backend.i18n.cancel
                    focusPolicy: FocusPolicy.None
                    onClicked: {
                        backend.cancelVoiceRecord();
                    }
                }
            }

            Container {
                verticalAlignment: VerticalAlignment.Center
                Button {
                    text: backend.i18n.send
                    appearance: ControlAppearance.Primary
                    focusPolicy: FocusPolicy.None
                    onClicked: {
                        backend.stopAndSendVoice();
                    }
                }
            }
        }

        Container {
            visible: !backend.voiceRecording && !chatPage.bulkSelectMode
            horizontalAlignment: HorizontalAlignment.Fill
            background: Color.create(backend.composerBarBg)
            leftPadding: ui.du(1.1)
            rightPadding: ui.du(1.1)
            topPadding: ui.du(0.9)
            bottomPadding: ui.du(0.9)
            layout: StackLayout {
                orientation: LayoutOrientation.LeftToRight
            }

            Container {
                rightMargin: ui.du(0.8)
                preferredWidth: ui.du(6.4)
                preferredHeight: ui.du(6.4)
                verticalAlignment: VerticalAlignment.Center
                opacity: (backend.connected && !backend.busy) ? 1.0 : 0.4
                focusPolicy: FocusPolicy.None
                layout: DockLayout {
                }
                gestureHandlers: [
                    TapHandler {
                        onTapped: {
                            if (backend.connected && !backend.busy) {
                                chatPage.closeReactBar();
                                chatPage.emojiPickerOpen = false;
                                chatPage.attachMenuOpen = !chatPage.attachMenuOpen;
                            }
                        }
                    }
                ]
                ImageView {
                    imageSource: "asset:///icons/circle.png"
                    filterColor: Color.create(chatPage.attachMenuOpen ? backend.surfaceBg : "#0084FF")
                    loadEffect: ImageViewLoadEffect.None
                    horizontalAlignment: HorizontalAlignment.Fill
                    verticalAlignment: VerticalAlignment.Fill
                }
                Label {
                    text: chatPage.attachMenuOpen ? "\u00D7" : "+"
                    horizontalAlignment: HorizontalAlignment.Center
                    verticalAlignment: VerticalAlignment.Center
                    textStyle {
                        fontSize: FontSize.Large
                        fontWeight: FontWeight.Bold
                        color: Color.create(chatPage.attachMenuOpen ? backend.primaryText : "#FFFFFF")
                    }
                }
            }

            Container {
                rightMargin: ui.du(0.8)
                preferredWidth: ui.du(6.4)
                preferredHeight: ui.du(6.4)
                verticalAlignment: VerticalAlignment.Center
                opacity: !backend.busy ? 1.0 : 0.4
                focusPolicy: FocusPolicy.None
                layout: DockLayout {
                }
                gestureHandlers: [
                    TapHandler {
                        onTapped: {
                            if (!backend.busy) {
                                chatPage.closeReactBar();
                                chatPage.attachMenuOpen = false;
                                chatPage.emojiPickerOpen = !chatPage.emojiPickerOpen;
                            }
                        }
                    }
                ]
                ImageView {
                    imageSource: "asset:///icons/circle.png"
                    filterColor: Color.create(chatPage.emojiPickerOpen ? "#0084FF" : (backend.lightMode ? "#E5E7EB" : "#2E3035"))
                    loadEffect: ImageViewLoadEffect.None
                    horizontalAlignment: HorizontalAlignment.Fill
                    verticalAlignment: VerticalAlignment.Fill
                }
                ImageView {
                    imageSource: "asset:///icons/ic_react.png"
                    filterColor: Color.create(chatPage.emojiPickerOpen ? "#FFFFFF" : backend.secondaryText)
                    loadEffect: ImageViewLoadEffect.None
                    preferredWidth: ui.du(3.8)
                    preferredHeight: ui.du(3.8)
                    horizontalAlignment: HorizontalAlignment.Center
                    verticalAlignment: VerticalAlignment.Center
                }
            }

            Container {
                layoutProperties: StackLayoutProperties {
                    spaceQuota: 1
                }
                verticalAlignment: VerticalAlignment.Center
                layout: DockLayout {
                }

                ImageView {
                    imageSource: "asset:///icons/bubble.amd"
                    filterColor: Color.create(backend.composerPillBg)
                    loadEffect: ImageViewLoadEffect.None
                    horizontalAlignment: HorizontalAlignment.Fill
                    verticalAlignment: VerticalAlignment.Fill
                }

                Container {
                    horizontalAlignment: HorizontalAlignment.Fill
                    verticalAlignment: VerticalAlignment.Center
                    leftPadding: ui.du(1.2)
                    rightPadding: ui.du(1.0)
                    topPadding: ui.du(0.2)
                    bottomPadding: ui.du(0.2)

                    TextField {
                        id: composer
                        hintText: backend.i18n.messageHint
                        inputMode: TextFieldInputMode.Chat
                        minHeight: ui.du(6.2)
                        backgroundVisible: false
                        focusHighlightEnabled: false
                        focusRetentionPolicyFlags: FocusRetentionPolicy.LoseToFocusable
                        textStyle.base: chatPage.emojiStyle
                        textStyle.color: Color.create(backend.primaryText)
                        onTextChanging: {
                            chatPage.draftText = text;
                            var nonEmpty = text.trim().length > 0;
                            chatPage.hasDraftText = nonEmpty;
                            backend.notifyTyping(nonEmpty);
                        }
                        input {
                            submitKey: SubmitKey.Send
                            submitKeyFocusBehavior: SubmitKeyFocusBehavior.Keep
                            onSubmitted: {
                                chatPage.submitText();
                            }
                        }
                    }
                }
            }

            Container {
                visible: chatPage.hasDraftText
                leftPadding: ui.du(0.7)
                verticalAlignment: VerticalAlignment.Center
                ImageButton {
                    defaultImageSource: "asset:///icons/btn_send_default.png"
                    pressedImageSource: "asset:///icons/btn_send_pressed.png"
                    disabledImageSource: "asset:///icons/btn_send_disabled.png"
                    preferredWidth: ui.du(6.6)
                    preferredHeight: ui.du(6.6)
                    enabled: backend.connected
                    focusPolicy: FocusPolicy.None
                    onClicked: {
                        chatPage.submitText();
                    }
                }
            }

            Container {
                visible: !chatPage.hasDraftText
                leftPadding: ui.du(0.7)
                verticalAlignment: VerticalAlignment.Center
                ImageButton {
                    defaultImageSource: "asset:///icons/btn_like_default.png"
                    pressedImageSource: "asset:///icons/btn_like_pressed.png"
                    disabledImageSource: "asset:///icons/btn_like_disabled.png"
                    preferredWidth: ui.du(6.6)
                    preferredHeight: ui.du(6.6)
                    enabled: backend.connected
                    focusPolicy: FocusPolicy.None
                    onClicked: {
                        chatPage.sendQuickLike();
                    }
                }
            }
        }

        Container {
            visible: chatPage.bulkSelectMode
            horizontalAlignment: HorizontalAlignment.Fill
            background: Color.create(backend.composerBarBg)
            leftPadding: ui.du(1.2)
            rightPadding: ui.du(1.2)
            topPadding: ui.du(0.9)
            bottomPadding: ui.du(0.9)
            layout: StackLayout {
                orientation: LayoutOrientation.LeftToRight
            }
            Label {
                verticalAlignment: VerticalAlignment.Center
                rightMargin: ui.du(0.8)
                text: chatPage.bulkSelectedCount + ""
                textStyle {
                    fontSize: FontSize.Medium
                    fontWeight: FontWeight.Bold
                    color: Color.create("#0084FF")
                }
            }
            Button {
                rightMargin: ui.du(0.6)
                layoutProperties: StackLayoutProperties {
                    spaceQuota: 1
                }
                text: backend.i18n.copyText
                enabled: chatPage.bulkSelectedCount > 0
                focusPolicy: FocusPolicy.None
                onClicked: {
                    chatPage.bulkCopySelected();
                }
            }
            Button {
                rightMargin: ui.du(0.6)
                layoutProperties: StackLayoutProperties {
                    spaceQuota: 1
                }
                text: backend.i18n.forward
                enabled: backend.connected && chatPage.bulkSelectedCount > 0
                focusPolicy: FocusPolicy.None
                onClicked: {
                    chatPage.bulkForwardSelected();
                }
            }
            Button {
                rightMargin: ui.du(0.6)
                layoutProperties: StackLayoutProperties {
                    spaceQuota: 1
                }
                text: backend.i18n.unsend
                enabled: backend.connected && chatPage.bulkSelfSelectedCount > 0
                focusPolicy: FocusPolicy.None
                onClicked: {
                    chatPage.bulkUnsendSelected();
                }
            }
            Button {
                text: "\u00D7"
                preferredWidth: ui.du(7.2)
                focusPolicy: FocusPolicy.None
                onClicked: {
                    chatPage.exitBulkSelect();
                }
            }
        }

        Container {
            visible: chatPage.attachMenuOpen && !backend.voiceRecording
            horizontalAlignment: HorizontalAlignment.Fill
            preferredHeight: backend.lightMode ? ui.px(2) : ui.px(1)
            background: Color.create(backend.dividerColor)
        }

        // Messenger-style bottom attachment tray (+ menu)
        Container {
            visible: chatPage.attachMenuOpen && !backend.voiceRecording
            horizontalAlignment: HorizontalAlignment.Fill
            background: Color.create(backend.composerBarBg)
            leftPadding: ui.du(1.0)
            rightPadding: ui.du(1.0)
            topPadding: ui.du(1.1)
            bottomPadding: ui.du(1.3)
            layout: StackLayout {
                orientation: LayoutOrientation.LeftToRight
            }

            // 1. Camera
            Container {
                layoutProperties: StackLayoutProperties { spaceQuota: 1 }
                layout: StackLayout { orientation: LayoutOrientation.TopToBottom }
                gestureHandlers: [
                    TapHandler {
                        onTapped: {
                            chatPage.attachMenuOpen = false;
                            backend.captureCameraPhoto();
                        }
                    }
                ]
                Container {
                    horizontalAlignment: HorizontalAlignment.Center
                    preferredWidth: ui.du(8.2)
                    preferredHeight: ui.du(8.2)
                    layout: DockLayout {}
                    ImageView {
                        imageSource: "asset:///icons/circle.png"
                        filterColor: Color.create("#0084FF")
                        loadEffect: ImageViewLoadEffect.None
                        horizontalAlignment: HorizontalAlignment.Fill
                        verticalAlignment: VerticalAlignment.Fill
                    }
                    ImageView {
                        imageSource: "asset:///icons/ic_camera.png"
                        filterColor: Color.create("#FFFFFF")
                        loadEffect: ImageViewLoadEffect.None
                        preferredWidth: ui.du(4.6)
                        preferredHeight: ui.du(4.6)
                        horizontalAlignment: HorizontalAlignment.Center
                        verticalAlignment: VerticalAlignment.Center
                    }
                }
                Label {
                    horizontalAlignment: HorizontalAlignment.Center
                    topMargin: ui.du(0.5)
                    text: backend.i18n.attachCamera
                    textStyle {
                        fontSize: FontSize.XXSmall
                        color: Color.create(backend.secondaryText)
                    }
                }
            }

            // 2. Image / Photo & Video
            Container {
                layoutProperties: StackLayoutProperties { spaceQuota: 1 }
                layout: StackLayout { orientation: LayoutOrientation.TopToBottom }
                gestureHandlers: [
                    TapHandler {
                        onTapped: {
                            chatPage.attachMenuOpen = false;
                            imagePicker.open();
                        }
                    }
                ]
                Container {
                    horizontalAlignment: HorizontalAlignment.Center
                    preferredWidth: ui.du(8.2)
                    preferredHeight: ui.du(8.2)
                    layout: DockLayout {}
                    ImageView {
                        imageSource: "asset:///icons/circle.png"
                        filterColor: Color.create("#22C55E")
                        loadEffect: ImageViewLoadEffect.None
                        horizontalAlignment: HorizontalAlignment.Fill
                        verticalAlignment: VerticalAlignment.Fill
                    }
                    ImageView {
                        imageSource: "asset:///icons/ic_image.png"
                        filterColor: Color.create("#FFFFFF")
                        loadEffect: ImageViewLoadEffect.None
                        preferredWidth: ui.du(4.6)
                        preferredHeight: ui.du(4.6)
                        horizontalAlignment: HorizontalAlignment.Center
                        verticalAlignment: VerticalAlignment.Center
                    }
                }
                Label {
                    horizontalAlignment: HorizontalAlignment.Center
                    topMargin: ui.du(0.5)
                    text: backend.i18n.attachImage
                    textStyle {
                        fontSize: FontSize.XXSmall
                        color: Color.create(backend.secondaryText)
                    }
                }
            }

            // 3. Voice Recording
            Container {
                layoutProperties: StackLayoutProperties { spaceQuota: 1 }
                layout: StackLayout { orientation: LayoutOrientation.TopToBottom }
                gestureHandlers: [
                    TapHandler {
                        onTapped: {
                            chatPage.attachMenuOpen = false;
                            backend.startVoiceRecord();
                        }
                    }
                ]
                Container {
                    horizontalAlignment: HorizontalAlignment.Center
                    preferredWidth: ui.du(8.2)
                    preferredHeight: ui.du(8.2)
                    layout: DockLayout {}
                    ImageView {
                        imageSource: "asset:///icons/circle.png"
                        filterColor: Color.create("#EF4444")
                        loadEffect: ImageViewLoadEffect.None
                        horizontalAlignment: HorizontalAlignment.Fill
                        verticalAlignment: VerticalAlignment.Fill
                    }
                    ImageView {
                        imageSource: "asset:///icons/ic_unmute.png"
                        filterColor: Color.create("#FFFFFF")
                        loadEffect: ImageViewLoadEffect.None
                        preferredWidth: ui.du(4.6)
                        preferredHeight: ui.du(4.6)
                        horizontalAlignment: HorizontalAlignment.Center
                        verticalAlignment: VerticalAlignment.Center
                    }
                }
                Label {
                    horizontalAlignment: HorizontalAlignment.Center
                    topMargin: ui.du(0.5)
                    text: backend.i18n.attachVoice
                    textStyle {
                        fontSize: FontSize.XXSmall
                        color: Color.create(backend.secondaryText)
                    }
                }
            }

            // 4. Files
            Container {
                layoutProperties: StackLayoutProperties { spaceQuota: 1 }
                layout: StackLayout { orientation: LayoutOrientation.TopToBottom }
                gestureHandlers: [
                    TapHandler {
                        onTapped: {
                            chatPage.attachMenuOpen = false;
                            mediaPicker.open();
                        }
                    }
                ]
                Container {
                    horizontalAlignment: HorizontalAlignment.Center
                    preferredWidth: ui.du(8.2)
                    preferredHeight: ui.du(8.2)
                    layout: DockLayout {}
                    ImageView {
                        imageSource: "asset:///icons/circle.png"
                        filterColor: Color.create("#A855F7")
                        loadEffect: ImageViewLoadEffect.None
                        horizontalAlignment: HorizontalAlignment.Fill
                        verticalAlignment: VerticalAlignment.Fill
                    }
                    ImageView {
                        imageSource: "asset:///icons/ic_attach.png"
                        filterColor: Color.create("#FFFFFF")
                        loadEffect: ImageViewLoadEffect.None
                        preferredWidth: ui.du(4.6)
                        preferredHeight: ui.du(4.6)
                        horizontalAlignment: HorizontalAlignment.Center
                        verticalAlignment: VerticalAlignment.Center
                    }
                }
                Label {
                    horizontalAlignment: HorizontalAlignment.Center
                    topMargin: ui.du(0.5)
                    text: backend.i18n.attachFile
                    textStyle {
                        fontSize: FontSize.XXSmall
                        color: Color.create(backend.secondaryText)
                    }
                }
            }

            // 5. Location
            Container {
                layoutProperties: StackLayoutProperties { spaceQuota: 1 }
                layout: StackLayout { orientation: LayoutOrientation.TopToBottom }
                gestureHandlers: [
                    TapHandler {
                        onTapped: {
                            chatPage.attachMenuOpen = false;
                            backend.sendCurrentLocation();
                        }
                    }
                ]
                Container {
                    horizontalAlignment: HorizontalAlignment.Center
                    preferredWidth: ui.du(8.2)
                    preferredHeight: ui.du(8.2)
                    layout: DockLayout {}
                    ImageView {
                        imageSource: "asset:///icons/circle.png"
                        filterColor: Color.create("#F59E0B")
                        loadEffect: ImageViewLoadEffect.None
                        horizontalAlignment: HorizontalAlignment.Fill
                        verticalAlignment: VerticalAlignment.Fill
                    }
                    ImageView {
                        imageSource: "asset:///icons/ic_location.png"
                        filterColor: Color.create("#FFFFFF")
                        loadEffect: ImageViewLoadEffect.None
                        preferredWidth: ui.du(4.6)
                        preferredHeight: ui.du(4.6)
                        horizontalAlignment: HorizontalAlignment.Center
                        verticalAlignment: VerticalAlignment.Center
                    }
                }
                Label {
                    horizontalAlignment: HorizontalAlignment.Center
                    topMargin: ui.du(0.5)
                    text: backend.i18n.attachLocation
                    textStyle {
                        fontSize: FontSize.XXSmall
                        color: Color.create(backend.secondaryText)
                    }
                }
            }
        }

        Container {
            visible: chatPage.emojiPickerOpen && !backend.voiceRecording
            horizontalAlignment: HorizontalAlignment.Fill
            preferredHeight: backend.lightMode ? ui.px(2) : ui.px(1)
            background: Color.create(backend.dividerColor)
        }

        EmojiPicker {
            visible: chatPage.emojiPickerOpen && !backend.voiceRecording
            onPicked: {
                composer.text = composer.text + emoji;
                chatPage.draftText = composer.text;
                chatPage.hasDraftText = composer.text.trim().length > 0;
            }
            onBackspaceRequested: {
                var t = composer.text;
                if (t && t.length > 0) {
                    var cut = 1;
                    var last = t.charCodeAt(t.length - 1);
                    if (last >= 0xDC00 && last <= 0xDFFF && t.length >= 2) {
                        var prev = t.charCodeAt(t.length - 2);
                        if (prev >= 0xD800 && prev <= 0xDBFF) {
                            cut = 2;
                        }
                    }
                    composer.text = t.substring(0, t.length - cut);
                    chatPage.draftText = composer.text;
                    chatPage.hasDraftText = composer.text.trim().length > 0;
                }
            }
        }
        }

        // Floating Quick-Reaction Popup + Full Emote Menu
        Container {
            visible: chatPage.reactTargetId.length > 0
            horizontalAlignment: HorizontalAlignment.Fill
            verticalAlignment: VerticalAlignment.Fill
            layout: DockLayout {
            }

            Container {
                horizontalAlignment: HorizontalAlignment.Fill
                verticalAlignment: VerticalAlignment.Fill
                background: Color.create("#44000000")
                gestureHandlers: [
                    TapHandler {
                        onTapped: {
                            chatPage.closeReactBar();
                        }
                    }
                ]
            }

            Container {
                horizontalAlignment: HorizontalAlignment.Fill
                verticalAlignment: VerticalAlignment.Top
                topPadding: chatPage.reactPopupTop
                leftPadding: ui.du(2.0)
                rightPadding: ui.du(2.0)
                layout: StackLayout {
                    orientation: LayoutOrientation.TopToBottom
                }

                // Card 1: Compact Quick 5 emotes + "+" button
                Container {
                    visible: !chatPage.reactExpanded
                    horizontalAlignment: chatPage.reactTargetIsSelf ? HorizontalAlignment.Right : HorizontalAlignment.Left
                    layout: DockLayout {
                    }

                    ImageView {
                        imageSource: "asset:///icons/bubble.amd"
                        filterColor: Color.create(backend.lightMode ? "#FFFFFF" : "#242526")
                        loadEffect: ImageViewLoadEffect.None
                        horizontalAlignment: HorizontalAlignment.Fill
                        verticalAlignment: VerticalAlignment.Fill
                    }

                    Container {
                        leftPadding: ui.du(1.0)
                        rightPadding: ui.du(1.0)
                        topPadding: ui.du(0.6)
                        bottomPadding: ui.du(0.6)
                        layout: StackLayout {
                            orientation: LayoutOrientation.LeftToRight
                        }

                        ReactEmojiBtn { emojiStyle: chatPage.emojiStyle; emoji: "\u2764\uFE0F"; onPicked: chatPage.pickReaction(emoji); }
                        ReactEmojiBtn { emojiStyle: chatPage.emojiStyle; emoji: "\uD83D\uDE02"; onPicked: chatPage.pickReaction(emoji); }
                        ReactEmojiBtn { emojiStyle: chatPage.emojiStyle; emoji: "\uD83D\uDE2E"; onPicked: chatPage.pickReaction(emoji); }
                        ReactEmojiBtn { emojiStyle: chatPage.emojiStyle; emoji: "\uD83D\uDE22"; onPicked: chatPage.pickReaction(emoji); }
                        ReactEmojiBtn { emojiStyle: chatPage.emojiStyle; emoji: "\uD83D\uDC4D"; onPicked: chatPage.pickReaction(emoji); }

                        Container {
                            leftMargin: ui.du(0.4)
                            preferredWidth: ui.du(6.6)
                            preferredHeight: ui.du(6.6)
                            verticalAlignment: VerticalAlignment.Center
                            layout: DockLayout {
                            }
                            gestureHandlers: [
                                TapHandler {
                                    onTapped: {
                                        chatPage.reactExpanded = true;
                                        chatPage.updateReactPopupTop();
                                    }
                                }
                            ]
                            ImageView {
                                imageSource: "asset:///icons/circle.png"
                                filterColor: Color.create(backend.lightMode ? "#E5E7EB" : "#3A3B3C")
                                loadEffect: ImageViewLoadEffect.None
                                horizontalAlignment: HorizontalAlignment.Fill
                                verticalAlignment: VerticalAlignment.Fill
                            }
                            Label {
                                text: "+"
                                horizontalAlignment: HorizontalAlignment.Center
                                verticalAlignment: VerticalAlignment.Center
                                textStyle {
                                    fontSize: FontSize.Large
                                    fontWeight: FontWeight.Bold
                                    color: Color.create(backend.primaryText)
                                }
                            }
                        }
                    }
                }

                // Card 2: Expanded emote menu (24 emotes)
                Container {
                    visible: chatPage.reactExpanded
                    horizontalAlignment: HorizontalAlignment.Center
                    preferredWidth: ui.du(47.0)
                    layout: DockLayout {
                    }

                    ImageView {
                        imageSource: "asset:///icons/bubble.amd"
                        filterColor: Color.create(backend.lightMode ? "#FFFFFF" : "#242526")
                        loadEffect: ImageViewLoadEffect.None
                        horizontalAlignment: HorizontalAlignment.Fill
                        verticalAlignment: VerticalAlignment.Fill
                    }

                    Container {
                        horizontalAlignment: HorizontalAlignment.Fill
                        leftPadding: ui.du(1.2)
                        rightPadding: ui.du(1.2)
                        topPadding: ui.du(0.9)
                        bottomPadding: ui.du(0.9)
                        layout: StackLayout {
                            orientation: LayoutOrientation.TopToBottom
                        }

                        Container {
                            horizontalAlignment: HorizontalAlignment.Fill
                            bottomPadding: ui.du(0.5)
                            layout: StackLayout {
                                orientation: LayoutOrientation.LeftToRight
                            }
                            Label {
                                text: backend.i18n.chooseReaction
                                verticalAlignment: VerticalAlignment.Center
                                layoutProperties: StackLayoutProperties {
                                    spaceQuota: 1
                                }
                                textStyle {
                                    fontSize: FontSize.Small
                                    fontWeight: FontWeight.Bold
                                    color: Color.create(backend.secondaryText)
                                }
                            }
                            Container {
                                preferredWidth: ui.du(5.6)
                                preferredHeight: ui.du(5.6)
                                layout: DockLayout {
                                }
                                gestureHandlers: [
                                    TapHandler {
                                        onTapped: {
                                            chatPage.closeReactBar();
                                        }
                                    }
                                ]
                                Label {
                                    text: "\u00D7"
                                    horizontalAlignment: HorizontalAlignment.Center
                                    verticalAlignment: VerticalAlignment.Center
                                    textStyle {
                                        fontSize: FontSize.Large
                                        fontWeight: FontWeight.Bold
                                        color: Color.create(backend.secondaryText)
                                    }
                                }
                            }
                        }

                        Container {
                            layout: StackLayout { orientation: LayoutOrientation.LeftToRight }
                            ReactEmojiBtn { emojiStyle: chatPage.emojiStyle; emoji: "\u2764\uFE0F"; onPicked: chatPage.pickReaction(emoji); }
                            ReactEmojiBtn { emojiStyle: chatPage.emojiStyle; emoji: "\uD83D\uDE02"; onPicked: chatPage.pickReaction(emoji); }
                            ReactEmojiBtn { emojiStyle: chatPage.emojiStyle; emoji: "\uD83D\uDE2E"; onPicked: chatPage.pickReaction(emoji); }
                            ReactEmojiBtn { emojiStyle: chatPage.emojiStyle; emoji: "\uD83D\uDE22"; onPicked: chatPage.pickReaction(emoji); }
                            ReactEmojiBtn { emojiStyle: chatPage.emojiStyle; emoji: "\uD83D\uDE21"; onPicked: chatPage.pickReaction(emoji); }
                            ReactEmojiBtn { emojiStyle: chatPage.emojiStyle; emoji: "\uD83D\uDC4D"; onPicked: chatPage.pickReaction(emoji); }
                        }
                        Container {
                            layout: StackLayout { orientation: LayoutOrientation.LeftToRight }
                            ReactEmojiBtn { emojiStyle: chatPage.emojiStyle; emoji: "\uD83D\uDC4E"; onPicked: chatPage.pickReaction(emoji); }
                            ReactEmojiBtn { emojiStyle: chatPage.emojiStyle; emoji: "\uD83D\uDD25"; onPicked: chatPage.pickReaction(emoji); }
                            ReactEmojiBtn { emojiStyle: chatPage.emojiStyle; emoji: "\uD83C\uDF89"; onPicked: chatPage.pickReaction(emoji); }
                            ReactEmojiBtn { emojiStyle: chatPage.emojiStyle; emoji: "\uD83D\uDC4F"; onPicked: chatPage.pickReaction(emoji); }
                            ReactEmojiBtn { emojiStyle: chatPage.emojiStyle; emoji: "\uD83D\uDE4F"; onPicked: chatPage.pickReaction(emoji); }
                            ReactEmojiBtn { emojiStyle: chatPage.emojiStyle; emoji: "\uD83D\uDE0D"; onPicked: chatPage.pickReaction(emoji); }
                        }
                        Container {
                            layout: StackLayout { orientation: LayoutOrientation.LeftToRight }
                            ReactEmojiBtn { emojiStyle: chatPage.emojiStyle; emoji: "\uD83E\uDD70"; onPicked: chatPage.pickReaction(emoji); }
                            ReactEmojiBtn { emojiStyle: chatPage.emojiStyle; emoji: "\uD83D\uDE18"; onPicked: chatPage.pickReaction(emoji); }
                            ReactEmojiBtn { emojiStyle: chatPage.emojiStyle; emoji: "\uD83E\uDD14"; onPicked: chatPage.pickReaction(emoji); }
                            ReactEmojiBtn { emojiStyle: chatPage.emojiStyle; emoji: "\uD83D\uDE0E"; onPicked: chatPage.pickReaction(emoji); }
                            ReactEmojiBtn { emojiStyle: chatPage.emojiStyle; emoji: "\uD83D\uDE2D"; onPicked: chatPage.pickReaction(emoji); }
                            ReactEmojiBtn { emojiStyle: chatPage.emojiStyle; emoji: "\uD83E\uDD2F"; onPicked: chatPage.pickReaction(emoji); }
                        }
                        Container {
                            layout: StackLayout { orientation: LayoutOrientation.LeftToRight }
                            ReactEmojiBtn { emojiStyle: chatPage.emojiStyle; emoji: "\uD83D\uDCAF"; onPicked: chatPage.pickReaction(emoji); }
                            ReactEmojiBtn { emojiStyle: chatPage.emojiStyle; emoji: "\uD83D\uDC4C"; onPicked: chatPage.pickReaction(emoji); }
                            ReactEmojiBtn { emojiStyle: chatPage.emojiStyle; emoji: "\uD83E\uDD73"; onPicked: chatPage.pickReaction(emoji); }
                            ReactEmojiBtn { emojiStyle: chatPage.emojiStyle; emoji: "\uD83E\uDD23"; onPicked: chatPage.pickReaction(emoji); }
                            ReactEmojiBtn { emojiStyle: chatPage.emojiStyle; emoji: "\uD83D\uDE34"; onPicked: chatPage.pickReaction(emoji); }
                            ReactEmojiBtn { emojiStyle: chatPage.emojiStyle; emoji: "\uD83D\uDC80"; onPicked: chatPage.pickReaction(emoji); }
                        }
                    }
                }
            }
        }
    }

    attachedObjects: [
        ComponentDefinition {
            id: pinSheetDef
            source: "PinSheet.qml"
        },
        ComponentDefinition {
            id: threadInfoSheetDef
            source: "ThreadInfoSheet.qml"
        },
        ComponentDefinition {
            id: imageViewerDef
            source: "ImageViewerSheet.qml"
        },
        ComponentDefinition {
            id: videoPlayerDef
            source: "VideoPlayerSheet.qml"
        },
        FilePicker {
            id: imagePicker
            type: FileType.Picture | FileType.Video
            defaultType: FileType.Picture
            title: backend.i18n.pickMediaTitle
            onFileSelected: {
                if (selectedFiles.length > 0) {
                    backend.sendMedia(selectedFiles[0]);
                }
            }
        },
        FilePicker {
            id: mediaPicker
            type: FileType.Document | FileType.Music | FileType.Other | FileType.Video | FileType.Picture
            defaultType: FileType.Document
            title: backend.i18n.pickFileTitle
            onFileSelected: {
                if (selectedFiles.length > 0) {
                    backend.sendMedia(selectedFiles[0]);
                }
            }
        },
        ArrayDataModel {
            id: pollOptionsModel
        },
        Sheet {
            id: pollVoteSheet
            Page {
                id: pollVotePage
                titleBar: TitleBar {
                    title: backend.i18n.pollTitle
                    dismissAction: ActionItem {
                        title: backend.i18n.cancel
                        onTriggered: {
                            pollVoteSheet.close();
                        }
                    }
                    acceptAction: ActionItem {
                        title: backend.i18n.save
                        enabled: backend.connected && chatPage.votePollId.length > 0
                        onTriggered: {
                            var ids = [];
                            var cnt = pollOptionsModel.size();
                            for (var i = 0; i < cnt; i++) {
                                var it = pollOptionsModel.value(i);
                                if (it && it.selected && it.id) {
                                    ids.push("" + it.id);
                                }
                            }
                            backend.votePoll(chatPage.votePollId, ids);
                            pollVoteSheet.close();
                        }
                    }
                }
                Container {
                    horizontalAlignment: HorizontalAlignment.Fill
                    verticalAlignment: VerticalAlignment.Fill
                    background: Color.create(backend.pageBg)
                    layout: StackLayout {
                        orientation: LayoutOrientation.TopToBottom
                    }
                    Container {
                        visible: chatPage.votePollQuestion.length > 0
                        horizontalAlignment: HorizontalAlignment.Fill
                        leftPadding: ui.du(2.0)
                        rightPadding: ui.du(2.0)
                        topPadding: ui.du(1.4)
                        bottomPadding: ui.du(1.0)
                        Label {
                            text: chatPage.votePollQuestion
                            textFormat: TextFormat.Plain
                            multiline: true
                            textStyle {
                                fontSize: FontSize.Medium
                                fontWeight: FontWeight.Bold
                                color: Color.create(backend.primaryText)
                            }
                        }
                    }
                    ListView {
                        id: pollOptionsList
                        dataModel: pollOptionsModel
                        scrollRole: ScrollRole.Main
                        layoutProperties: StackLayoutProperties {
                            spaceQuota: 1
                        }
                        onTriggered: {
                            var idx = indexPath[0];
                            var cur = pollOptionsModel.value(idx);
                            if (!cur) {
                                return;
                            }
                            pollOptionsModel.replace(idx, {
                                "id": cur.id,
                                "text": cur.text,
                                "votes": cur.votes,
                                "selected": !cur.selected
                            });
                        }
                        listItemComponents: [
                            ListItemComponent {
                                type: ""
                                Container {
                                    horizontalAlignment: HorizontalAlignment.Fill
                                    leftPadding: ui.du(2.0)
                                    rightPadding: ui.du(2.0)
                                    topPadding: ui.du(1.3)
                                    bottomPadding: ui.du(1.3)
                                    layout: StackLayout {
                                        orientation: LayoutOrientation.LeftToRight
                                    }
                                    Label {
                                        preferredWidth: ui.du(3.2)
                                        verticalAlignment: VerticalAlignment.Center
                                        text: ListItemData.selected ? "✓" : "○"
                                        textStyle {
                                            fontSize: FontSize.Medium
                                            fontWeight: FontWeight.Bold
                                            color: Color.create(ListItemData.selected ? "#2563EB" : backend.secondaryText)
                                        }
                                    }
                                    Label {
                                        layoutProperties: StackLayoutProperties {
                                            spaceQuota: 1
                                        }
                                        verticalAlignment: VerticalAlignment.Center
                                        text: ListItemData.text || ""
                                        textFormat: TextFormat.Plain
                                        multiline: true
                                        textStyle {
                                            fontSize: FontSize.Default
                                            color: Color.create(backend.primaryText)
                                        }
                                    }
                                    Label {
                                        visible: (ListItemData.votes || 0) > 0
                                        leftMargin: ui.du(1.0)
                                        verticalAlignment: VerticalAlignment.Center
                                        text: "(" + ListItemData.votes + ")"
                                        textStyle {
                                            fontSize: FontSize.Small
                                            color: Color.create(backend.secondaryText)
                                        }
                                    }
                                }
                            }
                        ]
                    }
                }
            }
        },
        ArrayDataModel {
            id: forwardModel
        },
        Sheet {
            id: forwardSheet
            Page {
                titleBar: TitleBar {
                    title: backend.i18n.forwardTo
                    dismissAction: ActionItem {
                        title: backend.i18n.cancel
                        onTriggered: {
                            forwardSheet.close();
                        }
                    }
                }
                Container {
                    horizontalAlignment: HorizontalAlignment.Fill
                    verticalAlignment: VerticalAlignment.Fill
                    background: Color.create(backend.pageBg)
                    layout: StackLayout {
                        orientation: LayoutOrientation.TopToBottom
                    }
                    Container {
                        horizontalAlignment: HorizontalAlignment.Fill
                        background: Color.create(backend.surfaceBg)
                        leftPadding: ui.du(1.6)
                        rightPadding: ui.du(1.6)
                        topPadding: ui.du(1.0)
                        bottomPadding: ui.du(1.0)
                        TextField {
                            id: forwardSearchField
                            hintText: backend.i18n.searchHint
                            onTextChanging: {
                                chatPage.rebuildForwardModel(text);
                            }
                        }
                    }
                    ListView {
                        dataModel: forwardModel
                        scrollRole: ScrollRole.Main
                        layoutProperties: StackLayoutProperties {
                            spaceQuota: 1
                        }
                        onTriggered: {
                            var item = forwardModel.data(indexPath);
                            if (item && item.id) {
                                if (chatPage.bulkForwardIds && chatPage.bulkForwardIds.length > 0) {
                                    backend.bulkForwardMessages(chatPage.bulkForwardIds, item.id);
                                    chatPage.exitBulkSelect();
                                } else {
                                    backend.forwardMessage(chatPage.forwardTargetId, item.id);
                                }
                                forwardSheet.close();
                            }
                        }
                        listItemComponents: [
                            ListItemComponent {
                                type: ""
                                Container {
                                    horizontalAlignment: HorizontalAlignment.Fill
                                    leftPadding: ui.du(2.0)
                                    rightPadding: ui.du(2.0)
                                    topPadding: ui.du(1.2)
                                    bottomPadding: ui.du(1.2)
                                    layout: StackLayout {
                                        orientation: LayoutOrientation.TopToBottom
                                    }
                                    Label {
                                        text: ListItemData.name || ""
                                        textFormat: TextFormat.Plain
                                        textStyle {
                                            fontSize: FontSize.Medium
                                            fontWeight: FontWeight.Bold
                                            color: Color.create(backend.primaryText)
                                        }
                                    }
                                    Label {
                                        visible: ListItemData.snippet && ListItemData.snippet.length > 0
                                        text: ListItemData.snippet || ""
                                        textFormat: TextFormat.Plain
                                        textStyle {
                                            fontSize: FontSize.XSmall
                                            color: Color.create(backend.secondaryText)
                                        }
                                    }
                                }
                            }
                        ]
                    }
                }
            }
        }
    ]
}
