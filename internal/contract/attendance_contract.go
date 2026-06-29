package contract

import (
	"context"
	"time"
)

// AttendanceSummary adalah ringkasan kehadiran karyawan dalam periode tertentu.
// Digunakan oleh module Payroll untuk perhitungan gaji.
type AttendanceSummary struct {
	EmployeeID   string
	PeriodStart  time.Time
	PeriodEnd    time.Time
	WorkingDays  int
	PresentDays  int
	AbsentDays   int
	OvertimeHours float64
}

// AttendanceProvider mendefinisikan kontrak yang di-expose module Attendance ke module lain.
// Akan diimplementasikan oleh internal/attendance/service ketika module tersebut lengkap.
type AttendanceProvider interface {
	// GetAttendanceSummary mengembalikan ringkasan kehadiran karyawan dalam periode tertentu.
	GetAttendanceSummary(ctx context.Context, employeeID string, start, end time.Time) (*AttendanceSummary, error)
}
