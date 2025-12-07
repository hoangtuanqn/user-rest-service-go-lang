# User Manager Go

Ứng dụng quản lý người dùng đơn giản được xây dựng bằng Go và Gin framework, dùng cho mục đích học tập.

## Tính năng

- Lấy danh sách người dùng
- Lấy thông tin người dùng theo UUID
- Thêm người dùng mới
- Cập nhật thông tin người dùng
- Xóa người dùng

## Công nghệ sử dụng

- **Go** 1.24.5
- **Gin** - Web framework
- **Validator** - Validation dữ liệu đầu vào
- **UUID** - Tạo ID duy nhất

## Cài đặt

```bash
# Clone repository
git clone https://github.com/hoangtuanqn/user-manager-gin-framework.git
cd user-manager-go

# Cài đặt dependencies
go mod download

# Chạy ứng dụng
go run main.go
```

Server sẽ chạy tại `http://localhost:8080`

## API Endpoints

### 1. Lấy danh sách người dùng
```
GET /api/v1/users/
```

### 2. Lấy thông tin người dùng
```
GET /api/v1/users/:uuid
```

### 3. Thêm người dùng mới
```
POST /api/v1/users/
Content-Type: application/json

{
  "name": "Nguyen Van A",
  "email": "example@email.com",
  "age": 25,
  "password": "123456",
  "status": 1,
  "level": 1
}
```

### 4. Cập nhật người dùng
```
PUT /api/v1/users/:uuid
Content-Type: application/json

{
  "name": "Nguyen Van B",
  "email": "newemail@email.com",
  "age": 30,
  "password": "654321",
  "status": 2,
  "level": 2
}
```

### 5. Xóa người dùng
```
DELETE /api/v1/users/:uuid
```

## Cấu trúc thư mục

```
.
├── main.go                 # Entry point
├── internal/
│   └── api/
│       └── v1/
│           └── user.go     # User handlers
└── utils/
    └── validator.go        # Custom validator
```