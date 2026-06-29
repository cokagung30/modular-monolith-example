package contract

import (
	"context"
	"time"
)

// PayslipData adalah ringkasan slip gaji karyawan untuk periode tertentu.
// Digunakan oleh module HR untuk menampilkan riwayat penggajian karyawan.
type PayslipData struct {
	EmployeeID  string
	Period      time.Time
	BasicSalary float64
	Allowances  float64
	Deductions  float64
	NetSalary   float64
	PaidAt      *time.Time
}

// PayrollProvider mendefinisikan kontrak yang di-expose module Payroll ke module lain.
// Akan diimplementasikan oleh internal/payroll/service ketika module tersebut lengkap.
type PayrollProvider interface {
	// GetPayslipByEmployee mengembalikan daftar slip gaji karyawan.
	GetPayslipByEmployee(ctx context.Context, employeeID string) ([]PayslipData, error)

	// GetPayslipByPeriod mengembalikan slip gaji karyawan pada bulan tertentu.
	GetPayslipByPeriod(ctx context.Context, employeeID string, period time.Time) (*PayslipData, error)
}
