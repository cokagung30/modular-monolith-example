package contract

import "context"

// EmployeeData adalah representasi data karyawan yang aman dibagikan antar module.
// Hanya berisi field yang relevan untuk konsumsi module lain — bukan full entity HR.
type EmployeeData struct {
	ID           string
	NIK          string
	FullName     string
	DepartmentID string
	PositionID   string
	JoinDate     string
	IsActive     bool
}

// EmployeeProvider mendefinisikan kontrak yang di-expose module HR ke module lain.
// Diimplementasikan oleh internal/hr/service/employee_service.go.
type EmployeeProvider interface {
	// GetEmployeeByID mengembalikan data karyawan berdasarkan UUID.
	GetEmployeeByID(ctx context.Context, id string) (*EmployeeData, error)

	// GetEmployeeByNIK mengembalikan data karyawan berdasarkan NIK.
	GetEmployeeByNIK(ctx context.Context, nik string) (*EmployeeData, error)

	// IsEmployeeActive mengecek apakah karyawan dengan ID tertentu masih aktif.
	IsEmployeeActive(ctx context.Context, id string) (bool, error)
}
