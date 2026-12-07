#include "i18n.h"

QVariantMap buildI18nMap(const QString &lang)
{
    const bool vi = (lang == "vi");
    QVariantMap m;

    // Common
    m.insert("close", vi ? QString::fromUtf8("Đóng") : "Close");
    m.insert("cancel", vi ? QString::fromUtf8("Hủy") : "Cancel");
    m.insert("save", vi ? QString::fromUtf8("Lưu") : "Save");
    m.insert("copy", vi ? QString::fromUtf8("Sao chép") : "Copy");
    m.insert("refresh", vi ? QString::fromUtf8("Làm mới") : "Refresh");
    m.insert("deleteLabel", vi ? QString::fromUtf8("Xóa") : "Delete");
    m.insert("search", vi ? QString::fromUtf8("Tìm kiếm") : "Search");
    m.insert("done", vi ? QString::fromUtf8("Xong") : "Done");
    m.insert("retry", vi ? QString::fromUtf8("Thử lại") : "Retry");
    m.insert("ok", "OK");
    m.insert("back", vi ? QString::fromUtf8("Quay lại") : "Back");
    m.insert("open", vi ? QString::fromUtf8("Mở") : "Open");

    // Main / Conversations
    m.insert("chats", vi ? QString::fromUtf8("Đoạn chat") : "Chats");
    m.insert("info", vi ? QString::fromUtf8("Thông tin") : "Info");
    m.insert("logs", vi ? QString::fromUtf8("Nhật ký") : "Logs");
    m.insert("settings", vi ? QString::fromUtf8("Cài đặt") : "Settings");
    m.insert("searchHint", vi ? QString::fromUtf8("Tìm cuộc trò chuyện...") : "Search conversations...");
    m.insert("loadMore", vi ? QString::fromUtf8("Tải thêm") : "Load more");
    m.insert("signIn", vi ? QString::fromUtf8("Đăng nhập") : "Sign in");
    m.insert("signInCookies", vi ? QString::fromUtf8("Đăng nhập bằng Cookies") : "Sign in with Cookies");
    m.insert("welcomeDesc", vi ? QString::fromUtf8("Đăng nhập bằng tài khoản Facebook hoặc cookies để đồng bộ tin nhắn, ảnh và cuộc gọi thoại.")
                               : "Sign in with your Facebook account or cookies to sync chats, media, and voice calls.");
    m.insert("notSignedIn", vi ? QString::fromUtf8("Chưa đăng nhập") : "Not signed in");
    m.insert("connected", vi ? QString::fromUtf8("Đã kết nối") : "Connected");
    m.insert("offline", vi ? QString::fromUtf8("Ngoại tuyến") : "Offline");
    m.insert("active", vi ? QString::fromUtf8("Đang hoạt động") : "Active");
    m.insert("inactive", vi ? QString::fromUtf8("Chưa kích hoạt") : "Inactive");
    m.insert("sharePrefix", vi ? QString::fromUtf8("Chia sẻ: ") : "Share: ");
    m.insert("shareToChat", vi ? QString::fromUtf8("Chạm vào cuộc trò chuyện để gửi") : "Tap a conversation to send");
    m.insert("e2eeAlreadyUnlocked", vi ? QString::fromUtf8("Lịch sử E2EE đã được mở khóa") : "E2EE history is already unlocked");
    m.insert("aboutAccountPrefix", vi ? QString::fromUtf8("Messenger 10 cho BlackBerry 10\nTài khoản: ") : "Messenger 10 for BlackBerry 10\nAccount: ");
    m.insert("aboutStatusPrefix", vi ? QString::fromUtf8("\nTrạng thái: ") : "\nStatus: ");
    m.insert("aboutE2eePrefix", "\nE2EE: ");
    m.insert("logoutTitle", vi ? QString::fromUtf8("Đăng xuất") : "Log out");
    m.insert("logoutBody", vi ? QString::fromUtf8("Đăng xuất khỏi Messenger10? Thông tin đăng nhập lưu trên máy sẽ bị xóa.")
                              : "Log out of Messenger10? Saved credentials on this device will be cleared.");

    // Settings
    m.insert("settingsTitle", vi ? QString::fromUtf8("Cài đặt") : "Settings");
    m.insert("secGeneral", vi ? QString::fromUtf8("Chung & Giao diện") : "General & Appearance");
    m.insert("secAccountSecurity", vi ? QString::fromUtf8("Tài khoản & Bảo mật") : "Account & Security");
    m.insert("secSystem", vi ? QString::fromUtf8("Hệ thống") : "System");
    m.insert("language", vi ? QString::fromUtf8("Ngôn ngữ") : "Language");
    m.insert("lightMode", vi ? QString::fromUtf8("Giao diện sáng") : "Light Mode");
    m.insert("lightModeDesc", vi ? QString::fromUtf8("Chuyển giữa nền sáng và nền đen AMOLED.") : "Switch between bright theme and pure AMOLED black.");
    m.insert("compactMode", vi ? QString::fromUtf8("Chế độ thu gọn") : "Compact Mode");
    m.insert("compactModeDesc", vi ? QString::fromUtf8("Hiển thị nhiều cuộc trò chuyện hơn trên màn hình vuông.") : "Fit more conversations per page on square screens.");
    m.insert("account", vi ? QString::fromUtf8("Tài khoản") : "Account");
    m.insert("signInOrCookies", vi ? QString::fromUtf8("Đăng nhập hoặc cập nhật cookies") : "Sign in or update cookies");
    m.insert("unlockE2ee", vi ? QString::fromUtf8("Mở khóa lịch sử E2EE") : "Unlock E2EE History");
    m.insert("e2eeUnlocked", vi ? QString::fromUtf8("Đã mở khóa lịch sử mã hóa") : "Encrypted history unlocked");
    m.insert("e2eePinDesc", vi ? QString::fromUtf8("Nhập mã PIN 6 số để khôi phục tin nhắn mã hóa") : "Enter 6-digit PIN to restore encrypted messages");
    m.insert("retryE2ee", vi ? QString::fromUtf8("Kết nối lại E2EE") : "Retry E2EE Connection");
    m.insert("e2eeConnected", vi ? QString::fromUtf8("Đã kết nối") : "Connected");
    m.insert("e2eeTapReconnect", vi ? QString::fromUtf8("Chạm để kết nối lại đồng bộ E2EE") : "Tap to reconnect E2EE sync");
    m.insert("signOut", vi ? QString::fromUtf8("Đăng xuất") : "Sign Out");
    m.insert("signOutDesc", vi ? QString::fromUtf8("Xóa phiên hiện tại trên thiết bị này") : "Clear current session on this device");
    m.insert("headlessPatchTitle", vi ? QString::fromUtf8("Bản vá bộ nhớ chạy nền (128 MB)") : "Headless Memory Patch (128 MB)");
    m.insert("headlessPatchInstalling", vi ? QString::fromUtf8("Đang cài bản vá...") : "Installing patch...");
    m.insert("headlessPatchInstalled", vi ? QString::fromUtf8("Đã cài (giới hạn 128 MB). Chạm để cài lại hoặc đóng app bên dưới.") : "Installed (128 MB cap). Tap to reinstall or close app below.");
    m.insert("headlessPatchStock", vi ? QString::fromUtf8("Mặc định chỉ 30 MB. Chạm để cài bản vá root 128 MB.") : "Stock cap is 30 MB. Tap to install 128 MB root patch.");
    m.insert("headlessPatchNoRoot", vi ? QString::fromUtf8("Cần AutoRoot v4 (/var/rootdata/use.root).") : "Requires AutoRoot v4 (/var/rootdata/use.root).");
    m.insert("closeToApply", vi ? QString::fromUtf8("Đóng Messenger10 để áp dụng") : "Close Messenger10 to Apply");
    m.insert("diagnosticsLogs", vi ? QString::fromUtf8("Chẩn đoán & Nhật ký") : "Diagnostics & Logs");
    m.insert("diagnosticsLogsDesc", vi ? QString::fromUtf8("Xem nhật ký service chạy nền và daemon") : "Inspect headless service and daemon logs");

    // ChatPage
    m.insert("messageMenuTitle", vi ? QString::fromUtf8("Tin nhắn") : "Message");
    m.insert("react", vi ? QString::fromUtf8("Thả cảm xúc") : "React");
    m.insert("reply", vi ? QString::fromUtf8("Trả lời") : "Reply");
    m.insert("copyText", vi ? QString::fromUtf8("Sao chép chữ") : "Copy text");
    m.insert("openPhoto", vi ? QString::fromUtf8("Xem ảnh") : "Open photo");
    m.insert("openLink", vi ? QString::fromUtf8("Mở liên kết") : "Open link");
    m.insert("unsend", vi ? QString::fromUtf8("Thu hồi") : "Unsend");
    m.insert("replyingToPrefix", vi ? QString::fromUtf8("Đang trả lời ") : "Replying to ");
    m.insert("messageWord", vi ? QString::fromUtf8("tin nhắn") : "message");
    m.insert("voiceCall", vi ? QString::fromUtf8("Cuộc gọi thoại") : "Voice call");
    m.insert("videoCall", vi ? QString::fromUtf8("Cuộc gọi video") : "Video call");
    m.insert("callBack", vi ? QString::fromUtf8("Gọi lại") : "Call back");
    m.insert("attachmentLabel", vi ? QString::fromUtf8("Tệp đính kèm") : "Attachment");
    m.insert("downloading", vi ? QString::fromUtf8("Đang tải...") : "Downloading...");
    m.insert("e2eeConnecting", vi ? QString::fromUtf8("đang kết nối...") : "connecting...");
    m.insert("enterPinBanner", vi ? QString::fromUtf8("Nhập mã PIN 6 số cho lịch sử E2EE") : "Enter 6-digit PIN for E2EE history");
    m.insert("recordingPrefix", vi ? QString::fromUtf8("Đang ghi âm ") : "Recording ");
    m.insert("send", vi ? QString::fromUtf8("Gửi") : "Send");
    m.insert("messageHint", vi ? QString::fromUtf8("Nhắn tin...") : "Message...");
    m.insert("attachCamera", vi ? QString::fromUtf8("Máy ảnh") : "Camera");
    m.insert("attachImage", vi ? QString::fromUtf8("Ảnh") : "Image");
    m.insert("attachVoice", vi ? QString::fromUtf8("Ghi âm") : "Voice");
    m.insert("attachFile", vi ? QString::fromUtf8("Tệp") : "Files");
    m.insert("attachLocation", vi ? QString::fromUtf8("Vị trí") : "Location");
    m.insert("chooseReaction", vi ? QString::fromUtf8("Chọn biểu cảm") : "Choose reaction");
    m.insert("pickMediaTitle", vi ? QString::fromUtf8("Gửi ảnh hoặc video") : "Send Photo or Video");
    m.insert("pickFileTitle", vi ? QString::fromUtf8("Gửi tệp") : "Send File");

    // ThreadInfoSheet
    m.insert("chatInfo", vi ? QString::fromUtf8("Thông tin đoạn chat") : "Chat Info");
    m.insert("audioCall", vi ? QString::fromUtf8("Gọi thoại") : "Audio");
    m.insert("profile", vi ? QString::fromUtf8("Trang cá nhân") : "Profile");
    m.insert("mute", vi ? QString::fromUtf8("Tắt thông báo") : "Mute");
    m.insert("unmute", vi ? QString::fromUtf8("Bật thông báo") : "Unmute");
    m.insert("searchMessagesHint", vi ? QString::fromUtf8("Tìm tin nhắn trong đoạn chat này...") : "Search messages in this chat...");
    m.insert("noSearchResults", vi ? QString::fromUtf8("Không tìm thấy tin nhắn nào trong lịch sử đã tải.") : "No matching messages in loaded history.");
    m.insert("tabPhotos", vi ? QString::fromUtf8("Ảnh") : "Photos");
    m.insert("tabFiles", vi ? QString::fromUtf8("Tệp") : "Files");
    m.insert("tabLinks", vi ? QString::fromUtf8("Liên kết") : "Links");
    m.insert("noSharedItems", vi ? QString::fromUtf8("Chưa có mục nào trong lịch sử đã tải.") : "No items in loaded conversation history.");
    m.insert("photoFromPrefix", vi ? QString::fromUtf8("Ảnh từ ") : "Photo from ");
    m.insert("moreActions", vi ? QString::fromUtf8("Hành động khác") : "More actions");
    m.insert("mediaFilesLinks", vi ? QString::fromUtf8("File phương tiện, file và liên kết") : "Media, files & links");
    m.insert("searchInChat", vi ? QString::fromUtf8("Tìm kiếm trong cuộc trò chuyện") : "Search in conversation");
    m.insert("loadOlder", vi ? QString::fromUtf8("Tải tin nhắn cũ hơn") : "Load older messages");
    m.insert("allHistoryLoaded", vi ? QString::fromUtf8("Đã tải toàn bộ lịch sử") : "All history loaded");
    m.insert("privacySupport", vi ? QString::fromUtf8("Quyền riêng tư & hỗ trợ") : "Privacy & support");
    m.insert("notificationsLabel", vi ? QString::fromUtf8("Thông báo") : "Notifications");
    m.insert("notificationsMuted", vi ? QString::fromUtf8("Đã tắt cho đoạn chat này") : "Muted for this chat");
    m.insert("notificationsOn", vi ? QString::fromUtf8("Đang bật") : "Enabled");
    m.insert("e2eeLabel", vi ? QString::fromUtf8("Mã hóa đầu cuối") : "End-to-end encryption");
    m.insert("connectingCall", vi ? QString::fromUtf8("Đang kết nối") : "Connecting");
    m.insert("standardChat", vi ? QString::fromUtf8("Đoạn chat Messenger tiêu chuẩn") : "Standard Messenger chat");
    m.insert("encryptedHistory", vi ? QString::fromUtf8("Lịch sử mã hóa") : "Encrypted history");
    m.insert("unlockedLabel", vi ? QString::fromUtf8("Đã mở khóa") : "Unlocked");
    m.insert("tapToUnlockPin", vi ? QString::fromUtf8("Chạm để mở khóa bằng mã PIN 6 số") : "Tap to unlock with 6-digit PIN");
    m.insert("reconnectE2eeSession", vi ? QString::fromUtf8("Kết nối lại phiên E2EE") : "Reconnect E2EE session");

    // LoginSheet
    m.insert("loginTitle", vi ? QString::fromUtf8("Đăng nhập Facebook") : "Sign in to Facebook");
    m.insert("tabPassword", vi ? QString::fromUtf8("Email / Mật khẩu") : "Email / Pass");
    m.insert("tabCookies", "Cookies");
    m.insert("logInAction", vi ? QString::fromUtf8("Đăng nhập") : "Log in");
    m.insert("verifyAction", vi ? QString::fromUtf8("Xác minh") : "Verify");
    m.insert("continueAction", vi ? QString::fromUtf8("Tiếp tục") : "Continue");
    m.insert("cookiesTip", vi ? QString::fromUtf8("Mẹo: Nếu Facebook chặn đăng nhập thiết bị mới, hãy chuyển sang tab Cookies.")
                              : "Tip: If Facebook flags new device logins on your account, use the Cookies tab instead.");
    m.insert("emailOrPhone", vi ? QString::fromUtf8("Email hoặc số điện thoại") : "Email or phone");
    m.insert("passwordHint", vi ? QString::fromUtf8("Mật khẩu") : "Password");
    m.insert("inputHint", vi ? QString::fromUtf8("Nhập liệu") : "Input");
    m.insert("pasteCookiesHint", vi ? QString::fromUtf8("Dán JSON / header cookie Facebook vào đây") : "Paste Facebook cookie JSON / header here");
    m.insert("verifyCookies", vi ? QString::fromUtf8("Xác minh bằng cookies") : "Verify with cookies");
    m.insert("waitingApproval", vi ? QString::fromUtf8("Đang chờ phê duyệt trên thiết bị khác...") : "Waiting for approval on another device...");
    m.insert("tryAnotherWay", vi ? QString::fromUtf8("Quay lại / Thử cách khác") : "Go back / Try another way");
    m.insert("reloadSignIn", vi ? QString::fromUtf8("Tải lại đăng nhập") : "Reload sign-in");
    m.insert("quickPasteLabel", vi ? QString::fromUtf8("Dán nhanh (Cookie-Editor JSON, Cookie header hoặc cookies.txt):")
                                   : "Quick paste (Cookie-Editor JSON, Cookie header, or cookies.txt):");
    m.insert("quickPasteHint", vi ? QString::fromUtf8("Dán chuỗi cookie để tự động điền") : "Paste full cookie JSON / header here to auto-fill");
    m.insert("xsHint", vi ? QString::fromUtf8("giá trị cookie xs") : "xs cookie value");
    m.insert("cUserHint", vi ? QString::fromUtf8("ID người dùng Facebook (số)") : "Numeric Facebook user ID");
    m.insert("datrHint", vi ? QString::fromUtf8("giá trị cookie datr") : "datr cookie value");
    m.insert("loginWithCookiesBtn", vi ? QString::fromUtf8("Đăng nhập bằng Cookies") : "Log in with Cookies");

    // PinSheet & LogSheet & ImageViewerSheet
    m.insert("pinTitle", vi ? QString::fromUtf8("Mở khóa lịch sử E2EE") : "Unlock E2EE History");
    m.insert("unlockBtn", vi ? QString::fromUtf8("Mở khóa") : "Unlock");
    m.insert("pinDesc", vi ? QString::fromUtf8("Nhập mã PIN 6 số của Bộ nhớ bảo mật Messenger để khôi phục lịch sử chat mã hóa.")
                           : "Enter your 6-digit Messenger Secure Storage PIN to restore encrypted chat history.");
    m.insert("pinHint", vi ? QString::fromUtf8("Mã PIN 6 số") : "6-digit PIN");
    m.insert("logsTitle", vi ? QString::fromUtf8("Nhật ký hệ thống") : "Daemon Logs");
    m.insert("photoTitle", vi ? QString::fromUtf8("Ảnh") : "Photo");

    // CallSheet & CallBanner
    m.insert("messengerVideo", "Messenger Video");
    m.insert("messengerVoice", vi ? QString::fromUtf8("Messenger Thoại") : "Messenger Voice");
    m.insert("incomingVoice", vi ? QString::fromUtf8("Cuộc gọi thoại đến") : "Incoming voice call");
    m.insert("incomingVideo", vi ? QString::fromUtf8("Cuộc gọi video đến") : "Incoming video call");
    m.insert("incomingShort", vi ? QString::fromUtf8("Cuộc gọi đến") : "Incoming");
    m.insert("calling", vi ? QString::fromUtf8("Đang gọi...") : "Calling...");
    m.insert("ringing", vi ? QString::fromUtf8("Đang đổ chuông...") : "Ringing...");
    m.insert("connectingCallEllipsis", vi ? QString::fromUtf8("Đang kết nối...") : "Connecting...");
    m.insert("inCallPrefix", vi ? QString::fromUtf8("Đang gọi · ") : "In call · ");
    m.insert("decline", vi ? QString::fromUtf8("Từ chối") : "Decline");
    m.insert("answer", vi ? QString::fromUtf8("Trả lời") : "Answer");
    m.insert("muteMic", vi ? QString::fromUtf8("Tắt mic") : "Mute");
    m.insert("unmuteMic", vi ? QString::fromUtf8("Bật mic") : "Unmute");
    m.insert("speakerOn", vi ? QString::fromUtf8("Loa ngoài") : "Speaker");
    m.insert("earpiece", vi ? QString::fromUtf8("Loa trong") : "Earpiece");
    m.insert("endCall", vi ? QString::fromUtf8("Kết thúc") : "End");
    m.insert("tapToReturnCall", vi ? QString::fromUtf8("Chạm để quay lại") : "Tap to return");

    // AppCover
    m.insert("allCaughtUp", vi ? QString::fromUtf8("Đã đọc hết") : "All caught up");
    m.insert("unreadOne", vi ? QString::fromUtf8("tin nhắn chưa đọc") : "unread message");
    m.insert("unreadMany", vi ? QString::fromUtf8("tin nhắn chưa đọc") : "unread messages");
    m.insert("noUnreadChats", vi ? QString::fromUtf8("Không có tin chưa đọc") : "No unread chats");

    return m;
}
