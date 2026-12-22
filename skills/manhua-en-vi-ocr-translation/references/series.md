# Quy trình chung cho từng bộ truyện

Dùng cùng chuẩn cho cả sáu skill. Agent tự chạy các bước cho **từng chương**, kể cả khi xử lý hàng loạt hoặc tiếp tục phiên dở. Các ví dụ chạy từ thư mục gốc bộ. Thay `<skill>` bằng đường dẫn tuyệt đối đến thư mục chứa `SKILL.md` và dùng `py -3` hoặc `python3` nếu môi trường yêu cầu.

## 1. Tìm đúng bộ trước khi mở chương

- **Quy tắc chung cho mọi agent.** Ghi lại đường dẫn tuyệt đối của thư mục làm việc ban đầu (cwd) khi nhận nhiệm vụ. Đây là gốc mặc định của một bộ, kể cả khi chỉ có một thư mục chương, ảnh nằm thẳng ở gốc hoặc chưa có sổ và SQLite. Đừng lấy thư mục cài skill, thư mục tạm của công cụ, thư mục con chứa ảnh hoặc cwd sau khi đổi thư mục. Nếu công cụ mở shell ở vị trí khác, đặt thư mục chạy lệnh về gốc dự án đã mở trước khi gọi script.
- Trước khi ghi, chạy `python "<skill>/scripts/series.py" root --images "chapter 1"` từ cwd ban đầu. Lệnh chỉ kiểm tra đường dẫn và in gốc tuyệt đối. Khi xem tài liệu hoặc xử lý TXT mà chưa có ảnh, dùng thư mục dự án làm giá trị `--images` cho bước xác định gốc. Khi kiểm tra nội dung phải có ảnh thật. Dùng cùng gốc đã xác định cho mọi lệnh và mọi agent phụ. Nếu vẫn ở gốc, có thể bỏ đối số gốc. Nếu đổi thư mục, truyền gốc tuyệt đối ngay sau tên lệnh và đường dẫn ảnh tuyệt đối cho `--images`.
- Từ `a/`, ảnh ở `a/chapter 1/` hoặc `a/tap 1/chapter 1/` đều xuất về `a/`. Ảnh chương 2 ở `a/chapter 2/` dùng lại `a/BO_TRUYEN.sqlite3`. Thư mục chương con chỉ dùng để đọc ảnh gốc. Không ghi TXT, crop, tệp tạm, sổ, QA hay SQLite vào đó.
- Chỉ đổi gốc khi người dùng chỉ định hoặc dự án chứa nhiều bộ đã phân biệt được. Ví dụ ở thư viện có `Bo A/chapter 1` và `Bo B/chapter 1`, xác minh bằng sổ, tên bộ, nội dung hoặc DB rồi chạy `root --root "Bo A" --images "Bo A/chapter 1"`. Truyền gốc đã chọn cho các lệnh tiếp theo. Nhiều thư mục chương của một truyện không phải nhiều bộ. Không tạo DB chung cho thư viện. Nếu ảnh ngoài dự án, xác minh và chỉ định gốc bộ qua `--root` (dùng `--root "."` nếu vẫn là cwd).
- Đối chiếu mã bộ, sổ và DB hiện có trước khi tạo mới. Nếu phát hiện DB khác ở thư mục cha, chương con hay trên đường đến ảnh, kiểm tra xem đó là dữ liệu cũ hay bộ riêng. Khi gốc cũ của cùng bộ khác cwd và người dùng chưa chỉ định, hỏi nơi tiếp tục trước khi ghi. Không tạo DB thứ hai, tự di chuyển, xóa hay gộp dữ liệu. Script phát hiện được một số xung đột đường dẫn, agent vẫn phải kiểm tra dự án nhiều bộ chưa có DB. Ghi gốc, mã bộ và vị trí DB vào `GHI_CHU.md`.
- Mã bộ là chuỗi ổn định như `tau-dem`. Với DB có sẵn, lấy mã từ sổ hoặc đọc `SELECT id FROM series` ở chế độ chỉ đọc. Đối chiếu với đúng truyện trước khi dùng. Cả sáu skill đọc được cùng DB, lưu ngôn ngữ của từng chương. Nếu dịch song song hai ấn bản của cùng chương, dùng bộ nhớ riêng cho từng ấn bản để bảo vệ bản đã duyệt.
- Chỉ khi bắt đầu bộ mới, chạy `init` một lần. Chạy lại cùng mã giữ nguyên dữ liệu. Nếu đã có bản dịch cũ nhưng thiếu DB, tra sổ, khôi phục hoặc nhập các chương đã duyệt theo thứ tự nếu đủ tư liệu. Ghi rõ khoảng trống, không xem DB rỗng như bằng chứng không có quy ước trước đó. Không tự xóa hoặc đặt lại DB khi gặp lỗi.
- Chọn mã `chuong_01`, `chuong_02`, …, `chuong_100`. Dùng thêm tiền tố `tap_02_` nếu một bộ đánh lại số chương theo tập. Có thể dùng `chuong_03_5` cho chương 3.5, `bia_dau`, `phu_luc`, `bia_cuoi` cho phần riêng. Số thứ tự đọc `--order` là số nguyên dương duy nhất tăng theo diễn biến **toàn bộ**, ví dụ 10, 20, 30 để chừa khoảng cho ngoại truyện. Không đổi mã hoặc số đã lưu.
- Đầu ra mới theo cây dưới. Giữ nguyên các ảnh và bản cũ. Nếu cần, sao chép sang đường dẫn chuẩn, đối chiếu ánh xạ rồi mới kiểm tra. Mẫu cũ quyết định giọng văn, không tự đổi đường dẫn hay mã trang. Nếu người dùng yêu cầu định dạng khác, xuất riêng theo yêu cầu, giữ bản chuẩn để kiểm tra khi được phép.

```text
<gốc bộ>/
  BO_TRUYEN.sqlite3
  GHI_CHU.md
  OCR/chuong_01_ocr.txt
  OCR/chuong_01_regions.json
  OCR/chuong_01_type_plan.json       (khi có TPL)
  BAN_DICH/chuong_01_trans.txt
  BAN_DICH/chuong_01_typeset.json   (khi có TPL, đã duyệt)
  HO_SO/chuong_01_nhan_vat_va_tom_tat.txt
  QA/
    OCR/chuong_01.context.json
    OCR/chuong_01.regions.review.json
    OCR/chuong_01.md
    OCR/chuong_01.json
    BAN_DICH/chuong_01.context.json
    BAN_DICH/chuong_01.md
    BAN_DICH/chuong_01.json
    BAN_DICH/chuong_01.memory.json
    tong_hop.json
```

Chỉ tạo tệp của bước được giao. `HO_SO/` chỉ xuất khi có yêu cầu. Khi trau chuốt mẫu cần bảo tồn, dùng `BAN_DICH/<mã>_trans_trau_chuot.txt` và thêm `--polished` vào cả `check` lẫn `save`. Giữ tệp tạm, crop và báo cáo từng lô trong `QA/_work/<mã>/`. Không trộn thư mục QA với danh sách ảnh gốc.

Khi có TPL, làm thêm [dàn chữ và kiểm chéo](typesetting.md) trước check/save. Phiếu độc lập bổ sung nằm ở `QA/OCR/<mã>.typeplan.review.json` và `QA/BAN_DICH/<mã>.typeset.review.json`.

## 2. Tra bắt buộc trước từng lượt

```sh
python "<skill>/scripts/series.py" init tau-dem
python "<skill>/scripts/series.py" start tau-dem chuong_01 --order 10 --mode ocr
```

Ngay trước **dịch hoặc trau chuốt**, kể cả vừa OCR xong hoặc nhận OCR có sẵn, chạy lại với đúng chế độ.

```sh
python "<skill>/scripts/series.py" start tau-dem chuong_01 --order 10 --mode translation
python "<skill>/scripts/series.py" find tau-dem "Lin Yue" --before 10
```

Đọc toàn bộ kết quả `start` hoặc tệp `.context.json` nếu màn hình bị cắt. Đọc thêm `GHI_CHU.md` để tìm quyết định của người dùng và phần chưa nhập. Trước khi làm, ghi vào báo cáo chương các mã cần chú ý và việc phải thực hiện. Cung cấp phần liên quan cho reviewer.

1. Xử lý `actions`, `rules_and_tasks` và `to_verify` trước. Kiểm lại chi tiết tạm hoặc lời nhân vật kể khi có bằng chứng mới. Không áp phỏng đoán như dữ kiện đã xác nhận.
2. Đọc `recent` (ba chương trước gần nhất), `last_events` và `reference` (tên, biệt danh, tính cách, giọng, xưng hô có hướng, quan hệ, thuật ngữ và lưu ý). Chọn đúng cặp người nói → người nghe và bối cảnh. Không áp cách gọi thân mật cho mọi cảnh.
3. Dùng `find` tìm tên gốc, tên Việt, một câu từng xuất hiện hoặc chi tiết cốt truyện. Lệnh chỉ tìm các chương trước mốc đã cho, tối đa 50 kết quả mỗi loại. Với chương sửa, xem thêm TXT, báo cáo và `.memory.json` hiện hành của chính chương đó.
4. OCR giữ chữ thực của ảnh. Khi dịch so với lựa chọn trước đó, kiểm lại mọi thay đổi theo ảnh và chỉ dẫn hiện tại. Nếu không có lịch sử, ghi “chưa có chương trước trong DB”. Không đưa kiến thức chương sau vào chương trước.

Thiếu Python hoặc không đọc được DB thì nêu lỗi cụ thể, giữ phần có thể làm ở trạng thái nháp. Không tuyên bố đã tra hoặc đã nghiệm thu. Không dùng tệp ngữ cảnh của phiên trước thay cho lượt tra mới.

## 3. Kiểm tra và duyệt

Bắt buộc [đo và kiểm chéo tọa độ](regions.md) với mọi OCR mới. Sau `start --mode ocr` và khi đã chép TXT, chạy `regions` để tạo cấu trúc JSON. Điền các khung đã đo rồi chạy `regions --preview`. Giao sub-agent đo độc lập, đối chiếu toàn bộ và ghi phiếu duyệt riêng. Nếu chỉ có bản dịch và phải tạo lại OCR từ ảnh, cũng chạy đủ bước OCR.

```sh
python "<skill>/scripts/series.py" regions tau-dem chuong_01 --images "chapter 1"
python "<skill>/scripts/series.py" regions tau-dem chuong_01 --images "chapter 1" --preview
```

Mỗi ảnh một header `//trang <tên ảnh bỏ phần mở rộng>` đúng hoa/thường và đủ số 0 đầu, kể cả ảnh không có chữ. Một dòng trống giữa hai trang. Mỗi dòng OCR đi với đúng một cặp `//nguồn` và dòng Việt, giữ cả thứ tự lẫn nội dung nguồn.

```sh
python "<skill>/scripts/series.py" check tau-dem chuong_01 --images "chapter 1" --ocr-only
python "<skill>/scripts/series.py" check tau-dem chuong_01 --images "chapter 1"
```

- Dùng lệnh đầu ở bước OCR, lệnh sau ở bước dịch. Lệnh sau luôn so lại từng dòng với OCR. Nếu chỉ nhận bản dịch, đối chiếu nguồn với ảnh rồi tạo bản OCR chuẩn tương ứng nếu chưa có. Không tự nhận đã duyệt OCR chỉ vì tách được các dòng nguồn.
- Mặc định xét mọi ảnh trực tiếp trong thư mục, sắp số tự nhiên. Nếu nhiều chương chung thư mục hoặc thứ tự đặc biệt, thêm `--manifest "QA/OCR/tap_01.pages.json"` vào mọi lệnh `regions`, `check` và `save`. Đây là một đối tượng JSON như `{"chuong_01":["001.jpg","002.jpg"],"chuong_02":["003.jpg"]}`, gồm đúng mỗi tên ảnh một lần cho cả thư mục, theo thứ tự đã đối chiếu. Giữ nguyên phần mở rộng trong danh sách.
- Báo cáo JSON từng bước có lỗi, cảnh báo, mã băm TXT và trạng thái duyệt. `QA/tong_hop.json` tổng hợp lần kiểm gần nhất mỗi chương. Xử lý hết lỗi, rà từng cảnh báo. Nếu dữ liệu chương trước đổi, chạy lại `start`, đọc khác biệt và rà lại phần liên quan trước khi tiếp tục.
- Ghi báo cáo kiểm chéo theo [quy trình độc lập](independent-review.md), nối các vòng vào đúng tệp Markdown của từng bước. Chỉ sau khi reviewer đã duyệt nội dung, các sửa đổi và mạch nối, kết thúc báo cáo bằng **hai dòng** sau, thay phần mô tả bằng mã băm chữ thường thực tế từ JSON của đúng bước. Khi sửa TXT phải kiểm lại và cập nhật hai dòng cuối. Không tự cho qua khi chưa được kiểm.

```text
SHA-256 <64 ký tự hex của TXT>
ĐẠT
```

Chạy lại `check`. Mã thoát 0 chỉ xác nhận cấu trúc. Với OCR mới, `OCR.regions.reviewed` và `OCR.reviewed` đều phải là `true`. Báo cáo duyệt TXT không thay được phiếu duyệt từng vùng. Bước chỉ OCR kết thúc tại đây, không bịa bản dịch hoặc ghi dữ kiện tạm thành lịch sử dịch.

## 4. Ghi bộ nhớ sau mỗi chương dịch đã duyệt

Agent tự tổng hợp dữ liệu từ tranh, TXT, sổ và quyết định dịch vào `QA/BAN_DICH/<mã>.memory.json`, đối chiếu nguồn và đưa các điểm mới cho reviewer xem. Không cần yêu cầu riêng về hồ sơ TXT. Ví dụ minh họa dưới đây dùng nhân vật giả định. Thay toàn bộ bằng dữ liệu thật, lấy đúng `lang` từ kết quả `start` của skill đang chạy. Nguồn Nhật dùng `ja`, Hàn dùng `ko`, Trung dùng `zh`, cả ba bản Anh dùng `en`.

```json
{
  "series": "tau-dem", "chapter": "chuong_01", "order": 10, "lang": "en",
  "title": "Chương 1", "summary": "Lin Yue gặp Chen An ở sân ga. Hai người lên chuyến tàu cuối.",
  "translation_sha256": "<sha256 của bản dịch đã kiểm>",
  "facts": [
    {"kind":"name","subject":"lin-yue","source":"Lin Yue","value":"Lin Yue","page":"001","line":1,"status":"confirmed"},
    {"kind":"address","subject":"lin-yue","other":"chen-an","scope":"công việc","self_term":"tôi","value":"anh","page":"001","line":2,"status":"confirmed"},
    {"kind":"relationship","subject":"lin-yue","other":"chen-an","value":"đồng nghiệp","page":"001","status":"reported","remark":"Theo lời Chen An"},
    {"kind":"event","subject":"len-tau","value":"Cả hai lên chuyến cuối.","page":"002","status":"confirmed"},
    {"kind":"task","subject":"ten-ga","value":"Kiểm tra lại cách đọc tên ga khi có biển rõ.","page":"002","status":"confirmed"}
  ]
}
```

- Mỗi chương có tiêu đề (dùng mã chương nếu thiếu), tóm tắt và danh sách dữ kiện. Ghi các mốc cốt truyện bằng nhiều `event` theo trang. Danh sách có thể rỗng khi thật sự không có dữ kiện mới. Không thêm chi tiết chỉ để lấp mục.
- `name` lưu họ tên, `alias` lưu biệt danh hoặc mật danh, `term` lưu thuật ngữ. Ba loại cần `source` và `value` là cách viết đã chọn. Dùng cùng `subject` ổn định cho một nhân vật qua các chương và ngôn ngữ. Dùng `scope` riêng cho nhiều biệt danh hoặc nhiều nghĩa. `personality` ghi tính cách có chứng cứ, `voice` ghi giọng và khẩu khí.
- `address` bắt buộc người nói `subject`, người nghe `other`, cách tự xưng `self_term`, cách gọi `value`. Ghi riêng chiều ngược lại khi có căn cứ. `relationship` cũng cần hai bên. Dùng `scope` phân biệt bối cảnh. Đổi quan hệ theo thời gian thì cập nhật đúng khóa cũ tại chương mới.
- `note` lưu điểm đặc biệt, `rule` lưu quy ước cần áp dụng, `task` lưu việc cụ thể phải làm ở chương sau. Ghi `confirmed` cho thông tin xác nhận, `reported` cho lời kể, `tentative` cho đề xuất. Dùng `closed` cùng khóa để khép việc hoặc ngừng áp dụng quy ước, ghi lý do và bằng chứng. Khóa gồm `kind + subject + other + scope`. Giữ mỗi khóa một lần trong cùng chương.
- `page` luôn là chuỗi khớp mã ảnh, `line` là số đơn vị OCR tính từ 1 trên trang. Bỏ `line` khi bằng chứng là tranh hoặc cả cảnh. Dùng `remark` để ghi căn cứ hoặc ngoại lệ. Truy vấn chương trước chỉ lấy bản duyệt mới nhất của từng chương. Dữ kiện tạm được giữ riêng, không lấn át quyết định đã xác nhận.

```sh
python "<skill>/scripts/series.py" save tau-dem chuong_01 --images "chapter 1"
python "<skill>/scripts/series.py" start tau-dem chuong_02 --order 20 --mode ocr
```

`save` tự kiểm lại ngữ cảnh, TXT, JSON vùng chữ, phiếu kiểm tọa độ, hai báo cáo duyệt và mã băm. Ghi một giao dịch gồm chương, trang, từng cặp dịch và dữ kiện. Lưu lại nguyên bản không sinh bản trùng. Khi thay chương đã duyệt, so thay đổi, kiểm lại và dùng `--replace` với **toàn bộ** dữ kiện của chương. Bản cũ vẫn còn trong SQLite. Khi sửa chương cũ, đánh dấu các chương sau chịu ảnh hưởng cần rà lại. Lỗi khi lưu thì giữ bản cũ, báo chưa cập nhật và sửa lỗi trước khi làm tiếp. Chỉ một agent chính ghi báo cáo tổng và cơ sở dữ liệu.

Bảo quản DB, TXT, sổ và QA trong thư mục riêng của bộ. Không đưa dữ liệu truyện lên repo skill. Sao lưu khi đã đóng mọi phiên ghi. Khi bàn giao, nêu đường dẫn JSON, số vùng đã đo, số vùng kiểm chéo đạt, vùng còn thiếu, đường dẫn DB, chương cuối đã lưu, việc còn mở và phần chưa kiểm được.
