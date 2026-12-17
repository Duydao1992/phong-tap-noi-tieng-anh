# Phòng tập nói tiếng Anh

Tool tự học tiếng Anh giao tiếp cho người Việt, 5 cấp độ từ mức 0, lịch 60 phút mỗi ngày.
Chạy được trên điện thoại Android, máy tính Windows, và trình duyệt.

## Tải về

Vào mục **Releases** của repo này và tải:

- `PhongTapNoi.apk` — điện thoại Android
- `PhongTapNoi.exe` — máy tính Windows, bấm đúp là chạy, không cần cài

Bản web (mở bằng Chrome trên điện thoại rồi chọn *Thêm vào màn hình chính*) nằm ở
GitHub Pages của repo này.

## Năm phần

| Phần | Nội dung |
|---|---|
| Shadowing | 15 bài chia 5 cấp, chia sẵn từng câu, đánh dấu trọng âm và nối âm, 4 chế độ nghe → nói cùng |
| Nói với AI | 15 chủ đề, mỗi chủ đề có prompt viết sẵn đúng mức cấp để dán vào voice mode |
| Nghe hiểu | 12 nguồn chọn theo cấp, nhật ký phút nghe, gợi ý lên xuống bậc tài liệu |
| Cụm từ | 150 cụm nền, ôn bằng cách nói ra miệng, lặp giãn cách |
| Phát âm | 12 bài đánh đúng lỗi người Việt: âm cuối, -s, -ed, trọng âm, nối âm, âm yếu, nhịp |

Hai cách tự kiểm tra: **Nói theo & kiểm tra** cho biết máy nhận ra được bao nhiêu phần trăm
số từ bạn nói; **Thu âm** vẽ đường cao độ, chỗ nhấn, chỗ ngắt của bạn và so với đoạn audio gốc.

## Sửa nội dung bài học

Chỉ cần sửa một file: **`web/index.html`**. Mọi bản (APK, EXE, web) đều lấy từ file đó —
GitHub Actions tự chép sang các nơi khác khi dựng.

Trong file đó tìm:

- `const LESSONS=` — bài shadowing
- `const PHRASES=` — 150 cụm từ
- `const DRILLS=` — bài phát âm
- `const TOPICS=` — chủ đề nói với AI

Trong câu tiếng Anh, đặt dấu `*` quanh từ cần nhấn: `I *want* to *go* *home*.`
Dùng dấu `|` để đánh dấu chỗ ngắt.

Đẩy thay đổi lên nhánh `main` là GitHub tự dựng lại APK và EXE, rồi phát hành bản mới.

## Cấu trúc

```
web/index.html      toàn bộ app, một file duy nhất — đây là bản gốc cần sửa
android/            project Android (WebView + cầu nối giọng đọc hệ thống)
desktop/            mã nguồn Go cho file .exe, nhúng sẵn web vào trong
docs/               bản dùng cho GitHub Pages
.github/workflows/  tự dựng APK và EXE mỗi khi có thay đổi
```

## Ghi chú kỹ thuật

- APK phục vụ trang qua `https://appassets.androidplatform.net/` chứ không phải `file://`.
  Đây là điều kiện để WebView được cấp quyền micro.
- Giọng mẫu: trên Android dùng TextToSpeech của hệ thống qua cầu nối JavaScript;
  trên Windows dùng giọng SAPI của máy.
- Nhận dạng giọng nói không có trong WebView Android, nên nút *Nói theo & kiểm tra*
  chỉ chạy ở bản EXE và bản web. Trên Android dùng nút *Thu âm*.
- Toàn bộ phân tích âm thanh chạy trên máy người dùng. Tiến độ lưu trong máy,
  không gửi đi đâu, và không tự đồng bộ giữa các bản.
- APK là bản debug, chưa ký bằng khóa phát hành, nên Android sẽ hỏi cho phép cài
  từ nguồn không xác định.
