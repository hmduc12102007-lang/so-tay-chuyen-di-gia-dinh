# Sổ tay chuyến đi gia đình

Trang lịch trình 4 ngày 3 đêm ở Quy Nhơn (09–12/02/2027). Go server dựng trang bằng `html/template`; phần tương tác hiện lưu trong trình duyệt và có thể mang theo trong link chia sẻ.

Trang có danh sách quán ăn gợi ý, món nên thử, địa chỉ và link Google Maps. Chọn ngày ở từng quán để đưa quán vào lịch trình. Bảng chi tiêu ghi khoản nào, ai trả và số tiền rồi cộng tổng tự động.

## Chạy web bằng Go

```powershell
go run .
```

Mở `http://localhost:8080`.

## Xuất bản tĩnh

```powershell
go run . -export dist
```

Thư mục `dist` chứa `index.html` để xuất bản trên Sites. Bản hiện tại chưa dùng PostgreSQL; khi thêm database, có thể thay phần lưu trình duyệt bằng Go API và repository PostgreSQL.
