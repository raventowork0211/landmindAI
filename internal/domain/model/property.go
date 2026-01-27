package model

type PropertyInput struct {
	// --- Nhóm 1: Định danh & Cơ bản (Lưu cột riêng để query/sort nhanh) ---
	ID        string  `json:"id,omitempty"`      // Output only
	UserID    string  `json:"user_id,omitempty"` // Owner ID
	Status    string  `json:"status,omitempty"`  // active, inactive etc
	Title     string  `json:"title"`             // Tiêu đề ngắn quản lý nội bộ
	Address   string  `json:"address"`           // Địa chỉ hiển thị (có thể ẩn số nhà)
	District  string  `json:"district"`          // Quận/Huyện (để filter)
	City      string  `json:"city"`              // Tỉnh/Thành
	Price     float64 `json:"price"`             // Giá tiền (VNĐ)
	PriceUnit string  `json:"price_unit"`        // "tỷ", "triệu", "tháng" (cho thuê)
	Type      string  `json:"type"`              // "bán", "cho_thuê"

	// --- Nhóm 2: Thông số vật lý (Lưu vào JSONB `specs`) ---
	Specs struct {
		Area      float64 `json:"area"`      // Diện tích đất (m2)
		Width     float64 `json:"width"`     // Ngang (m)
		Length    float64 `json:"length"`    // Dài (m)
		Floors    int     `json:"floors"`    // Số tầng
		Bedrooms  int     `json:"bedrooms"`  // Phòng ngủ
		Bathrooms int     `json:"bathrooms"` // WC
		Direction string  `json:"direction"` // Hướng nhà (Đông Tứ Trạch...) - Rất quan trọng ở VN
		Legal     string  `json:"legal"`     // "Sổ hồng riêng", "Vi bằng", "Chờ sổ"
		Furniture string  `json:"furniture"` // "Full nội thất", "Nhà thô", "Cơ bản"
	} `json:"specs"`

	// --- Nhóm 3: Đặc điểm cho AI (Quan trọng nhất cho dự án của bạn) ---
	// AI sẽ dùng các keywords này để "chém gió" cho hay.
	Features []string `json:"features"` // Các tag: "Nở hậu", "Hẻm xe hơi", "Gần chợ", "Kinh doanh tốt"
	Vibe     string   `json:"vibe"`     // Tone bài viết: "Sang trọng", "Ấm cúng", "Giá rẻ đầu tư", "Gấp"

	// --- Nhóm 4: Media (Lưu link MinIO sau khi upload) ---
	Media []struct {
		Type string `json:"type"` // "image", "video"
		URL  string `json:"url"`
	} `json:"media"`
}
