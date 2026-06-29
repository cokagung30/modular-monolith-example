package validator

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/go-playground/validator/v10"
)

// Validator adalah wrapper singleton di atas go-playground/validator.
type Validator struct {
	v *validator.Validate
}

// New membuat instance Validator baru dengan semua custom validator terdaftar.
func New() *Validator {
	v := validator.New()

	// Gunakan tag json sebagai nama field di pesan error
	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})

	registerCustomValidators(v)

	return &Validator{v: v}
}

// Validate memvalidasi struct dan mengembalikan map field→pesan error (Bahasa Indonesia).
// Mengembalikan nil jika tidak ada error.
func (val *Validator) Validate(s any) map[string]string {
	err := val.v.Struct(s)
	if err == nil {
		return nil
	}

	errs := make(map[string]string)
	for _, e := range err.(validator.ValidationErrors) {
		field := e.Field()
		errs[field] = getErrorMessage(field, e.Tag(), e.Param())
	}
	return errs
}

// registerCustomValidators mendaftarkan semua custom validator project.
func registerCustomValidators(v *validator.Validate) {
	v.RegisterValidation("nik", validateNIK)
	v.RegisterValidation("phone_id", validatePhoneID)
	v.RegisterValidation("date_only", validateDateOnly)
	v.RegisterValidation("no_special_char", validateNoSpecialChar)
	v.RegisterValidation("positive_number", validatePositiveNumber)
}

// validateNIK: 16 digit angka, tidak boleh semua digit sama.
func validateNIK(fl validator.FieldLevel) bool {
	nik := fl.Field().String()
	if len(nik) != 16 {
		return false
	}
	firstChar := nik[0]
	allSame := true
	for _, c := range nik {
		if !unicode.IsDigit(c) {
			return false
		}
		if byte(c) != firstChar {
			allSame = false
		}
	}
	return !allSame
}

// validatePhoneID: diawali "08", panjang 10-13 digit, semua angka.
func validatePhoneID(fl validator.FieldLevel) bool {
	phone := fl.Field().String()
	if !strings.HasPrefix(phone, "08") {
		return false
	}
	if len(phone) < 10 || len(phone) > 13 {
		return false
	}
	for _, c := range phone {
		if !unicode.IsDigit(c) {
			return false
		}
	}
	return true
}

// validateDateOnly: format YYYY-MM-DD dan tanggal benar-benar valid.
func validateDateOnly(fl validator.FieldLevel) bool {
	_, err := time.Parse("2006-01-02", fl.Field().String())
	return err == nil
}

// validateNoSpecialChar: hanya huruf, angka, spasi, titik, koma, tanda hubung.
var reNoSpecialChar = regexp.MustCompile(`^[a-zA-Z0-9 .,\-]+$`)

func validateNoSpecialChar(fl validator.FieldLevel) bool {
	return reNoSpecialChar.MatchString(fl.Field().String())
}

// validatePositiveNumber: nilai numerik harus > 0.
func validatePositiveNumber(fl validator.FieldLevel) bool {
	field := fl.Field()
	switch field.Kind().String() {
	case "int", "int8", "int16", "int32", "int64":
		return field.Int() > 0
	case "uint", "uint8", "uint16", "uint32", "uint64":
		return field.Uint() > 0
	case "float32", "float64":
		return field.Float() > 0
	}
	return false
}

// getErrorMessage memetakan tag validator ke pesan error Bahasa Indonesia.
func getErrorMessage(field, tag, param string) string {
	label := toLabel(field)
	switch tag {
	case "required":
		return fmt.Sprintf("%s wajib diisi", label)
	case "min":
		return fmt.Sprintf("%s minimal %s karakter", label, param)
	case "max":
		return fmt.Sprintf("%s maksimal %s karakter", label, param)
	case "len":
		return fmt.Sprintf("%s harus %s karakter", label, param)
	case "email":
		return "Format email tidak valid"
	case "uuid":
		return "Format ID tidak valid"
	case "url":
		return fmt.Sprintf("%s harus berupa URL yang valid", label)
	case "oneof":
		return fmt.Sprintf("%s harus salah satu dari: %s", label, param)
	case "gte":
		return fmt.Sprintf("%s minimal bernilai %s", label, param)
	case "lte":
		return fmt.Sprintf("%s maksimal bernilai %s", label, param)
	case "gt":
		return fmt.Sprintf("%s harus lebih dari %s", label, param)
	case "lt":
		return fmt.Sprintf("%s harus kurang dari %s", label, param)
	case "numeric":
		return fmt.Sprintf("%s hanya boleh berisi angka", label)
	case "alpha":
		return fmt.Sprintf("%s hanya boleh berisi huruf", label)
	case "alphanum":
		return fmt.Sprintf("%s hanya boleh berisi huruf dan angka", label)
	case "e164":
		return "Format nomor telepon harus diawali + (contoh: +6281234567890)"
	case "datetime":
		return "Format tanggal tidak valid"
	case "nik":
		return "NIK harus 16 digit angka"
	case "phone_id":
		return "Nomor telepon harus diawali 08 dan terdiri dari 10-13 digit"
	case "date_only":
		return "Format tanggal harus YYYY-MM-DD"
	case "no_special_char":
		return fmt.Sprintf("%s tidak boleh mengandung karakter spesial", label)
	case "positive_number":
		return fmt.Sprintf("%s harus bernilai lebih dari 0", label)
	default:
		return fmt.Sprintf("%s tidak valid", label)
	}
}

// toLabel mengubah nama field (json snake_case) menjadi label yang ramah pengguna.
func toLabel(field string) string {
	labels := map[string]string{
		"nik":            "NIK",
		"full_name":      "Nama lengkap",
		"email":          "Email",
		"phone":          "Nomor telepon",
		"birth_date":     "Tanggal lahir",
		"address":        "Alamat",
		"department_id":  "Departemen",
		"position_id":    "Jabatan",
		"join_date":      "Tanggal bergabung",
		"code":           "Kode",
		"name":           "Nama",
		"level":          "Level",
		"employee_id":    "Karyawan",
		"reason":         "Alasan",
		"issued_date":    "Tanggal terbit",
		"start_date":     "Tanggal mulai",
		"end_date":       "Tanggal selesai",
		"username":       "Username",
		"password":       "Password",
		"description":    "Deskripsi",
	}

	if label, ok := labels[field]; ok {
		return label
	}
	// Fallback: ganti underscore dengan spasi dan title-case
	words := strings.Split(field, "_")
	for i, w := range words {
		if len(w) > 0 {
			words[i] = strings.ToUpper(w[:1]) + w[1:]
		}
	}
	return strings.Join(words, " ")
}
