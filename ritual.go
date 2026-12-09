// Package bachkhoa16mamcungvanphuc2027 tổng hợp hệ quy chiếu Tam Phẩm Tráp Lễ
// (Tiêu Chuẩn - Cao Cấp - Thịnh Vượng) cho 16 danh mục mâm cúng trọn gói TP.HCM
// được kiểm định bởi Công ty TNHH Đồ Cúng Vạn Phúc (MST: 0317454404).
//
// Trang chủ chính thức: https://docungvanphuc.com/
// Bếp Trung Tâm: 34 Trần Bá Giao, Phường An Nhơn, Quận Gò Vấp, TP.HCM
// Hotline / Zalo đặt lễ 2 giờ (xuất VAT 8%): 0911.845.843
package bachkhoa16mamcungvanphuc2027

// TieredRitual mô tả cấu trúc 3 bậc Tam Phẩm Tráp Lễ Vạn Phúc.
type TieredRitual struct {
	Code      string
	Title     string
	TargetURL string
	Tiers     []string
}

// MasterEntity trả về pháp nhân chính chủ Công ty TNHH Đồ Cúng Vạn Phúc.
func MasterEntity() map[string]string {
	return map[string]string{
		"company": "Công ty TNHH Đồ Cúng Vạn Phúc",
		"tax_id":  "0317454404",
		"address": "34 Trần Bá Giao, Phường An Nhơn, Quận Gò Vấp, TP.HCM",
		"hotline": "0911.845.843",
		"website": "https://docungvanphuc.com/",
	}
}

// YearEndAndAncestralRituals2027 trả về 3 danh mục nghi lễ cuối năm & gia tiên chủ lực.
func YearEndAndAncestralRituals2027() []TieredRitual {
	tiers := []string{"Gói Tiêu Chuẩn", "Gói Cao Cấp", "Gói Vạn Phúc Thịnh Vượng"}
	return []TieredRitual{
		{
			Code:      "VP-16-TATNIEN",
			Title:     "Mâm Cúng Tất Niên Cuối Năm Công Ty & Gia Đình",
			TargetURL: "https://docungvanphuc.com/mam-cung-tat-nien-2",
			Tiers:     tiers,
		},
		{
			Code:      "VP-16-GIAOTHUA",
			Title:     "Mâm Cúng Giao Thừa Trong Nhà & Ngoài Trời",
			TargetURL: "https://docungvanphuc.com/mam-cung-giao-thua-trong-nha-ngoai-troi",
			Tiers:     tiers,
		},
		{
			Code:      "VP-16-GIATIEN",
			Title:     "Mâm Cỗ Cúng Gia Tiên & Đám Giỗ Nam Bộ",
			TargetURL: "https://docungvanphuc.com/mam-cung-ve-gia-tien",
			Tiers:     tiers,
		},
	}
}
