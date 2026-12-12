

## Câu 1. Đăng ký 1 môn

> **Câu hỏi:** *Đăng ký 1 môn: Email, Học phí, Thời khóa biểu có đều nhận được thông báo không?*

**Trả lời**

**Có, cả ba đều nhận được.** Đăng ký chỉ gửi thông báo một lần vào exchange `dangky`. Vì exchange kiểu fanout chép mỗi message vào **mọi** queue đang bind với nó, và Email, Học phí, Thời khóa biểu mỗi bên có queue riêng (`email`, `hocphi`, `tkb`), nên mỗi bên nhận được một bản sao. Trong thử nghiệm, sinh viên 22010001 đăng ký môn INT3105 (3 tín chỉ): Email in đã gửi email, Học phí tính 3 × 1100 = 3300, Thời khóa biểu in danh sách gồm INT3105.

![Hình 1. Một lần đăng ký, cả ba subscriber đều nhận được thông báo](img/q1.png)

*Hình 1. Một lần đăng ký, cả ba subscriber đều nhận được thông báo*

## Câu 2. Ba chương trình cùng đọc một hàng đợi

> **Câu hỏi:** *Nếu cả 3 chương trình cùng đọc một hàng đợi thì chuyện gì xảy ra? Vì sao?*

**Trả lời**

**Mỗi thông báo chỉ đến được một trong ba chương trình, các thông báo bị chia nhau theo vòng (round-robin).** Thử nghiệm: đổi tên queue của cả ba chương trình thành `chung`, rồi đăng ký 6 môn. Kết quả mỗi chương trình chỉ nhận 2 trong 6 thông báo: Email chỉ gửi 2 email, Học phí chỉ cộng 2 môn (6600 thay vì đúng phải là 17 tín chỉ × 1100 = 18700), Thời khóa biểu chỉ có 2 môn INT3306 và MAT1093.

Lý do: việc **chép** message chỉ xảy ra ở bước exchange → queue (mỗi queue được một bản). Còn trong một queue, mỗi message chỉ được giao cho **một** consumer; khi nhiều consumer cùng đọc một queue, RabbitMQ coi họ là các worker chia việc với nhau (competing consumers). Vì vậy, muốn mọi bên đều nhận đủ thì mỗi subscriber phải có queue riêng của mình.

![Hình 2. Ba chương trình cùng đọc queue “chung”: 6 thông báo bị chia 2–2–2](img/q2.png)

*Hình 2. Ba chương trình cùng đọc queue “chung”: 6 thông báo bị chia 2–2–2*

## Câu 3. Tắt Học phí rồi bật lại

> **Câu hỏi:** *Tắt Học phí, đăng ký 5 môn rồi bật lại: Học phí có nhận đủ 5 không? Nếu mất thì sửa thế nào?*

**Trả lời**

**Có, Học phí nhận đủ cả 5 thông báo.** Trong lúc Học phí tắt, sinh viên 22010002 đăng ký 5 môn. `rabbitmqctl` cho thấy queue `hocphi` đang giữ 5 message chờ (`messages_ready = 5`, `consumers = 0`), còn `email` và `tkb` đã xử lý hết. Khi bật lại, Học phí nhận lần lượt cả 5 và in tổng 16500 = (3 + 3 + 2 + 3 + 4) × 1100; queue trở về 0.

Không mất vì chương trình đã làm đúng các điểm sau:

- Queue `hocphi` có **tên cố định** và đã được **bind** vào exchange từ lần chạy trước, nên khi Học phí tắt, exchange vẫn chép message vào queue này. Queue chưa được bind lúc gửi thì không nhận được message đó.
- Queue **durable** và message **persistent** (`DeliveryMode: Persistent`): queue và message được lưu xuống đĩa, không mất khi RabbitMQ khởi động lại.
- **Ack thủ công**: chỉ ack sau khi đã cộng học phí; nếu Học phí chết giữa chừng thì message chưa ack được RabbitMQ giao lại.

Nếu bị mất (ví dụ dùng queue tạm tên ngẫu nhiên, exclusive hoặc auto-delete, hay auto-ack), cách sửa là làm đúng ba điểm trên: đặt tên queue cố định, khai báo durable và bind trước khi có thông báo, gửi message persistent và ack sau khi xử lý xong.

![Hình 3. Học phí đang tắt: đăng ký 5 môn, queue hocphi giữ 5 message chờ](img/q3a.png)

*Hình 3. Học phí đang tắt: đăng ký 5 môn, queue hocphi giữ 5 message chờ*

![Hình 4. Bật lại Học phí: nhận đủ 5 thông báo, queue trở về 0](img/q3b.png)

*Hình 4. Bật lại Học phí: nhận đủ 5 thông báo, queue trở về 0*

## Câu 4. Thêm chương trình Thống kê sĩ số

> **Câu hỏi:** *Muốn thêm chương trình Thống kê sĩ số từng môn, có phải sửa chương trình Đăng ký không?*

**Trả lời**

**Không cần sửa chương trình Đăng ký.** Đăng ký chỉ biết exchange `dangky`, không biết có những ai nhận. Chương trình mới `thongke` chỉ cần tự tạo queue riêng `thongke` và bind vào exchange `dangky` là bắt đầu nhận thông báo, các chương trình khác cũng không phải sửa.

## Câu 5. Một thông báo bị gửi 2 lần

> **Câu hỏi:** *Một thông báo bị gửi 2 lần: học phí có bị cộng 2 lần không? Sửa thế nào?*

**Trả lời**

**Trước khi sửa: có, học phí bị cộng 2 lần.** Sinh viên 22010006 đăng ký INT3105 rồi chọn “Gửi lại lần đăng ký gần nhất”; hai message có cùng `id`. RabbitMQ không tự loại trùng, exchange fanout chép cả hai lần vào mọi queue, nên Học phí tính 3300 rồi 6600 (sai), Thời khóa biểu cũng ghi INT3105 hai lần. Ngoài việc gửi lại chủ động, RabbitMQ giao message “ít nhất một lần”, nên trùng cũng có thể xảy ra khi subscriber chết trước khi ack.

![Hình 6. Trước khi sửa: gửi lại một thông báo, học phí bị cộng 2 lần (3300 → 6600)](img/q5a.png)

*Hình 6. Trước khi sửa: gửi lại một thông báo, học phí bị cộng 2 lần (3300 → 6600)*

**Cách sửa: Mỗi thông báo có một mã riêng `id` (UUID) và khi gửi lại vẫn giữ nguyên mã đó. Học phí lưu tập các `id` đã xử lý; nếu gặp lại `id` cũ thì bỏ qua (vẫn ack để message rời khỏi queue). Thời khóa biểu được sửa tương tự.

```go
seen := make(map[string]bool) // ID các thông báo đã xử lý
for d := range msgs {
    ...
    if seen[msg.ID] {
        log.Printf("Bo qua thong bao trung %s", msg.ID)
        d.Ack(false)
        continue
    }
    seen[msg.ID] = true
    m[msg.Msv] += msg.Tin * 1100
    ...
```

**Sau khi sửa:** sinh viên 22010007 đăng ký INT3105 rồi gửi lại; Học phí chỉ tính một lần (3300) và in “Bo qua thong bao trung …”, Thời khóa biểu chỉ có INT3105 một lần.

![Hình 7. Sau khi sửa: thông báo trùng bị bỏ qua, học phí đúng 3300](img/q5b.png)

*Hình 7. Sau khi sửa: thông báo trùng bị bỏ qua, học phí đúng 3300*

Hạn chế: tập `seen` nằm trong bộ nhớ nên sẽ mất khi Học phí khởi động lại. Trong hệ thống thật, nên lưu các `id` đã xử lý vào cơ sở dữ liệu (cột khóa chính hoặc unique), trong cùng một transaction với việc cộng học phí.
