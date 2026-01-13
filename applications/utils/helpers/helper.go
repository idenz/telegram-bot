package helpers

import (
	"fmt"
	"strings"
)

func EscapeMd(text string) string {
	replacer := strings.NewReplacer(
		"_", "\\_", "*", "\\*", "[", "\\[", "]", "\\]", "(", "\\(",
		")", "\\)", "~", "\\~", "`", "\\`", ">", "\\>", "#", "\\#",
		"+", "\\+", "-", "\\-", "=", "\\=", "|", "\\|", "{", "\\{",
		"}", "\\}", ".", "\\.", "!", "\\!",
	)
	return replacer.Replace(text)
}

func cleanStr(s string) string {
	s = strings.ToUpper(s)
	s = strings.ReplaceAll(s, " ", "") // Hapus spasi
	// Kamu bisa tambah replace simbol lain jika perlu
	return s
}

// Fungsi Generate SKU
func GenerateSKU(category string, productName string, id int) string {
	// 1. Ambil 3 huruf pertama kategori
	catCode := cleanStr(category)
	if len(catCode) > 3 {
		catCode = catCode[:3]
	}

	// 2. Ambil 3 huruf pertama produk
	prodCode := cleanStr(productName)
	if len(prodCode) > 3 {
		prodCode = prodCode[:3]
	}

	// 4. Format ID agar selalu 4 digit (0001, 0002, dst)
	idCode := fmt.Sprintf("%04d", id)

	// Gabungkan
	return fmt.Sprintf("%s-%s-%s", catCode, prodCode, idCode)
}
