# Sổ dự án OCR và dịch manhua Anh–Việt

Mẫu trống cho từng dự án. Điền từ yêu cầu hiện tại, chương mẫu và tư liệu thực tế; không lấy giá trị từ dự án khác. Ghi nguồn của mỗi quy ước và đánh dấu điều còn là đề xuất.

## Bộ nhớ từng chương

- Mã bộ và đường dẫn BO_TRUYEN.sqlite3
- Mã chương và thứ tự đọc toàn bộ
- Lần tra trước OCR và lần tra trước dịch
- Quy ước, việc cần làm, điều chưa xác nhận
- Bản dịch đã lưu, phiên bản và chương cần kiểm lại

## Phạm vi và đầu ra

- Tên truyện:
- Ấn bản Anh / nguồn phát hành; tiếng Anh gốc hay bản dịch trung gian:
- Hướng đọc trang/khung/bóng và căn cứ:
- Thư mục làm việc ban đầu (cwd), gốc bộ đã xác minh và thư mục ảnh từng chương:
- Chương được giao:
- Chế độ được giao: chỉ OCR / dịch / trau chuốt / hồ sơ và tóm tắt:
- Chương mẫu:
- File phải giữ nguyên:
- Tên file đầu ra:
- Định dạng mẫu: OCR chỉ nguồn hay bản dịch //nguồn–đích:
- OCR giao: sentence case; hoa đầu câu, `I`, tên riêng/viết tắt; giữ mã nhạy hoa/thường. Đường dẫn bản thô nếu có:
- Hệ đánh số trang và ánh xạ với tên ảnh:
- Loại khỏi OCR/TXT dịch: toàn bộ chữ và SFX tiếng Trung còn trên ảnh, kể cả chú thích chữ nhỏ; không phiên âm/dịch bù. Chỉ lấy chú giải tiếng Anh nếu có và thuộc phạm vi. Trang chỉ có chữ Trung vẫn giữ header.
- Phạm vi SFX/chữ nền còn lại:
- Công cụ đọc ảnh/OCR thực sự có:
- Các yêu cầu mới có hiệu lực:

## Quy ước đã chốt

- Nguồn quy ước: yêu cầu / mẫu / đề xuất chưa xác nhận:
- Tiếng Anh cần dịch; các ngôn ngữ/chuỗi được giữ nguyên hoặc chú giải cùng căn cứ:
- Cách gọi người thân theo nhân vật/cặp quan hệ:
- Yêu cầu bổ sung về giọng, độ khẩu ngữ và cách trình bày:
- Tên/thuật ngữ khóa:
- Tên Trung Quốc, thứ tự họ tên, Hán–Việt, pinyin và dạng chính thức:
- Quy ước vai vế, tước hiệu, môn phái, cảnh giới và chiêu thức nếu có:
- Kiểu dấu câu/tiêu đề/tiền tệ theo mẫu:
- Ngoại lệ do người dùng yêu cầu:

Nguyên tắc chung luôn áp dụng cho phần Việt: tránh lặp trong câu và cả đoạn, hạn chế tối đa “nó”, rút câu tự hỏi/suy nghĩ theo đúng chức năng và mức chắc chắn. Rà nghĩa, độ tự nhiên, tính nhất quán; không dùng thay từ máy móc để né lặp. Lựa chọn tên trong bản Việt không thay thế chữ gốc trong OCR.

## Tọa độ OCR

- JSON tọa độ từng chương và phiên bản ảnh gốc:
- Số dòng, số vùng, số hộp được reviewer đo lại, số đạt và phiếu kiểm:
- Chữ bị cắt, thiếu stroke, cạnh cần rà và vòng kiểm lại:

## Kiểm kê trang

- Kiểu cuộn dọc, trang đơn hoặc đôi, hướng đọc thực tế và căn cứ:
- Điểm nối ảnh, vùng chồng, mã ảnh nhận bóng bị cắt và vùng đã xem:

| Chương | Ảnh theo thứ tự | OCR | Bản dịch | Thiếu/trùng/ánh xạ đặc biệt |
|---|---|---|---|---|

- Căn cứ chia chương (mục lục/trang tiêu đề):
- Bìa/phụ lục và ảnh nằm ngoài khoảng chương; file nhận:
- Mã ảnh có hậu tố/dấu đặc biệt và ánh xạ header:
- Trang đôi: đọc theo bố cục, một ảnh một header nếu theo mẫu mặc định.
- Tổng ảnh thực / tổng header trên toàn bộ file OCR / thiếu / trùng:

## Tên và thuật ngữ

| Tên/chữ trong bản Anh | Dạng gốc/cách đọc từ tài liệu chính thức bổ sung, không OCR chữ Trung trên ảnh Anh | Dạng dùng | Bằng chứng: ảnh/vị trí/nguồn | Xác nhận bản Anh/nguyên tác hay tạm |
|---|---|---|---|---|

## Nhân xưng có hướng

| Người nói → người nghe | Cảnh/thời điểm | Xưng | Gọi | Căn cứ/ngoại lệ |
|---|---|---|---|---|

## Giọng nhân vật

| Nhân vật/người kể | Tuổi/quan hệ liên quan | Nhịp và mức lịch sự | Điều cần tránh |
|---|---|---|---|

## Theo dõi tiến độ thực tế

| Chương/trang | OCR | Đã xem ảnh | Dịch nháp | Rà nghĩa | Đọc lại tiếng Việt | Kiểm tra định dạng | File |
|---|---|---|---|---|---|---|---|

- Trang cuối thực sự đã xem:
- Trang/bóng cuối đã chép và lưu; file:
- Trang cuối đã đọc rà lại:
- Hồ sơ chương đã lưu/rà (nếu được giao):
- Công việc tiếp theo:
- Vị trí nối tiếp cụ thể và câu/bóng đang dở:
- Đừng đánh dấu “đã xem” khi ảnh không hiện hoặc công cụ cắt bớt kết quả.

## Kiểm tra chéo và vòng sửa

- Reviewer độc lập, khả năng mở nguồn:
- Thang điểm/ngưỡng dự án nếu khác mặc định của quy trình:

| Lô/đơn vị | File + phiên bản/hash | Reviewer/vòng | Độ phủ nguồn | Điểm thấp nhất | Lỗi còn mở | Đạt/chưa đạt/chưa đủ căn cứ | Báo cáo |
|---|---|---|---|---|---|---|---|

- Bản sửa đang chờ kiểm lại:
- Đoạn nối lô và quy ước xuyên chương đã kiểm:
- Phiên bản cuối đã duyệt:

## Điểm cần xác minh

| Trang/bóng | Vấn đề | Các khả năng | Đã kiểm tra gì | Còn cần gì | Ảnh hưởng bản giao |
|---|---|---|---|---|---|

## Sửa OCR và quyết định biên tập đáng lưu

| Trang/bóng | OCR hoặc cách cũ | Bản sửa | Chứng cứ/lý do | Chương cần rà đồng bộ |
|---|---|---|---|---|

Ghi riêng những chỗ giữ điệp có dụng ý, xử lý chơi chữ thuộc phạm vi và phần tiếng Anh dễ bị bỏ sót. Không cần chép lại toàn bộ bản dịch vào sổ.

Ghi ngoại lệ hoa/thường có chức năng, tên/từ viết tắt còn nghi vấn, ghép từ cuối dòng và chỗ bản Anh chưa đủ chứng cứ để suy nguyên tác. Chuẩn hóa kiểu chữ không được đổi từ ngữ hoặc mã.

Khi xác nhận tên ở chương sau hoặc đổi quy ước theo người dùng, ghi danh sách file Việt cần sửa đồng bộ và các biến thể đã tìm. Phân biệt tên đọc tạm với dạng Latin chính thức; giữ nguyên các chuỗi cố ý sai trong cốt truyện. Không sửa tên Việt vào OCR nguồn.

## Nguồn tra cứu của dự án

| Câu hỏi cần tra | URL/nguồn | Điều xác nhận được | Điều vẫn chưa chắc |
|---|---|---|---|

## Bàn giao

- File hoàn tất:
- Ảnh/trang đã đối chiếu:
- Kết quả kiểm tra cấu trúc:
- Những ứng viên lặp đã xem xét, ngoại lệ còn quan trọng:
- Tên hoặc chữ chưa xác nhận:
- Phần chưa làm/không có tư liệu:
