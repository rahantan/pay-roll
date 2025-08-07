package repositories

import (
	"database/sql"
	"errors"
	"net/http"
	"pay-roll/internal/models"
	"pay-roll/internal/utils"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
)

type AttendanceRepositoryImpl struct {
	*sqlx.DB
}

func NewAttendanceRepository(db *sqlx.DB) AttendanceRepository {
	return &AttendanceRepositoryImpl{
		DB: db,
	}
}

/*
rule
1.sistem setiap saat start absen dengan status tidak hadir
- ambil semua id karyawan berdasarkan jam kerja dan di tampung di slice
- gunakan repo StartAllEmployeeAttendance dan kirim semua id karyawan yg sudah di tampung
-

2.karyawan bisa melakukan update absen untuk kehadiran
- hanya hari ini dan
- hanya bisa update sekali jika udah absen

3.
*/

// seluruh karyawan perbulan
func (a *AttendanceRepositoryImpl) GetEmployeeAttendancesByMonth(year string, month string) ([]*models.JoinAttendanceEmployee, error) {

	// _, err := time.Parse(utils.FormatYearMonth, year+"-"+month)
	// if err != nil {
	// 	return nil, utils.ErrInvalidDate
	// }

	query := `SELECT
	e.*,
	a.status as attendance_status,
	a.penalty as attendance_penalty,
	emp.name as employee_name
	FROM employee_attendances e 
	JOIN attendances a ON a.id=e.attendance_id 
	JOIN employees emp ON emp.id=e.employee_id
	WHERE YEAR(e.date)=? AND MONTH(e.date)=?`

	var ae []*models.JoinAttendanceEmployee
	if err := a.DB.Select(&ae, query, year, month); err != nil {
		return nil, utils.NewErrUtil(http.StatusInternalServerError, utils.ServerErrorStr, err.Error())
	}

	return ae, nil
}

// seluruh karyawan per hari
func (a *AttendanceRepositoryImpl) GetEmployeeAttendancesByDay(date string) ([]*models.JoinAttendanceEmployee, error) {

	// _, err := time.Parse(utils.FormatYearMonthDay, date)
	// if err != nil {
	// 	return nil, utils.ErrInvalidDate
	// }

	query := `SELECT
	e.*,
	a.status as attendance_status,
	a.penalty as attendance_penalty,
	emp.name as employee_name
	FROM employee_attendances e 
	JOIN attendances a ON a.id=e.attendance_id 
	JOIN employees emp ON emp.id=e.employee_id
	WHERE e.date=?`

	var ae []*models.JoinAttendanceEmployee
	if err := a.DB.Select(&ae, query, date); err != nil {
		return nil, utils.NewErrUtil(http.StatusInternalServerError, utils.ServerErrorStr, err.Error())
	}

	return ae, nil
}

// 1 karyawan perbulan
func (a *AttendanceRepositoryImpl) GetEmployeeAttendancesByEmployeeIdAndMonth(employeeId int, year, month string) ([]*models.JoinAttendanceEmployee, error) {

	// _, err := time.Parse(utils.FormatYearMonth, year+"-"+month)
	// if err != nil {
	// 	return nil, utils.ErrInvalidDate
	// }

	query := `SELECT
	e.*,
	a.status as attendance_status,
	a.penalty as attendance_penalty,
	emp.name as employee_name
	FROM employee_attendances e 
	JOIN attendances a ON a.id=e.attendance_id 
	JOIN employees emp ON emp.id=e.employee_id
	WHERE YEAR(e.date)=? AND MONTH(e.date)=? AND e.employee_id=?`

	var ae []*models.JoinAttendanceEmployee
	if err := a.DB.Select(&ae, query, year, month, employeeId); err != nil {
		return nil, utils.NewErrUtil(http.StatusInternalServerError, utils.ServerErrorStr, err.Error())
	}

	return ae, nil
}

// 1 karyawan 1 hari
func (a *AttendanceRepositoryImpl) GetEmployeeAttendanceByEmployeeIdAndDay(employeeId int, date string) (*models.JoinAttendanceEmployee, error) {

	// _, err := time.Parse(utils.FormatYearMonthDay, date)
	// if err != nil {
	// 	return nil, utils.ErrInvalidDate
	// }

	query := `SELECT
	e.*,
	a.status as attendance_status,a.penalty as attendance_penalty,
	emp.name as employee_name
	FROM employee_attendances e 
	JOIN attendances a ON a.id=e.attendance_id 
	JOIN employees emp ON emp.id=e.employee_id
	WHERE e.employee_id=? AND e.date=?`

	var ae models.JoinAttendanceEmployee
	if err := a.DB.Get(&ae, query, employeeId, date); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, utils.NewErrUtil(http.StatusBadRequest, utils.BadRequestStr, "data kosong")
		}

		return nil, utils.NewErrUtil(http.StatusInternalServerError, utils.ServerErrorStr, err.Error())
	}

	return &ae, nil
}

// ubah kehadiran karyawan berdasarkan waktu (karyawan hanya sekali,admin bebas)

// start semua absen karyawan dengan status tidak hadir (admin)
func (a *AttendanceRepositoryImpl) StartAllEmployeeAttendances(employeeId []int) ([]*models.JoinAttendanceEmployee, error) {

	if len(employeeId) == 0 {
		return []*models.JoinAttendanceEmployee{}, nil
	}
	const attendancePendingId = 4

	query := "INSERT IGNORE INTO employee_attendances(employee_id, attendance_id) VALUES "
	args := []any{}
	valueStr := []string{}

	for _, e := range employeeId {
		args = append(args, e, attendancePendingId)
		valueStr = append(valueStr, "(?, ?)")
	}

	query += strings.Join(valueStr, ", ")

	_, err := a.DB.Exec(query, args...)
	if err != nil {
		return nil, utils.NewErrUtil(http.StatusInternalServerError, utils.ServerErrorStr, err.Error())
	}

	now := time.Now()

	return a.GetEmployeeAttendancesByDay(now.Format(utils.FormatYearMonthDay))
}

func (a *AttendanceRepositoryImpl) UpdateEmployeeAttendanceByEmployeeId(employeeId int, attendanceId int, date string) (*models.JoinAttendanceEmployee, error) {

	// if _, err := time.Parse(utils.FormatYearMonthDay, date); err != nil {
	// 	return nil, utils.ErrInvalidDate
	// }

	query := "UPDATE employee_attendances SET attendance_id=? WHERE date=? AND employee_id=?"

	result, err := a.DB.Exec(query, attendanceId, date, employeeId)
	if err != nil {
		return nil, utils.NewErrUtil(http.StatusInternalServerError, utils.ServerErrorStr, err.Error())
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return nil, utils.NewErrUtil(http.StatusInternalServerError, utils.ServerErrorStr, err.Error())
	}

	if rows == 0 {
		return nil, utils.NewErrUtil(http.StatusBadRequest, utils.BadRequestStr, "gagal insert data")
	}

	return a.GetEmployeeAttendanceByEmployeeIdAndDay(employeeId, time.Now().Format(utils.FormatYearMonthDay))

}

func (a *AttendanceRepositoryImpl) GetAllAttendances() ([]*models.Attendance, error) {
	query := "SELECT * FROM attendances"
	var attendances []*models.Attendance
	err := a.DB.Select(&attendances, query)
	if err != nil {
		return nil, err
	}
	return attendances, nil
}
func (a *AttendanceRepositoryImpl) GetAttendanceById(attendanceId int) (*models.Attendance, error) {
	query := "SELECT * FROM attendances WHERE id=?"
	var attendance *models.Attendance
	err := a.DB.Select(&attendance, query, attendanceId)
	if err != nil {
		return nil, err
	}
	return attendance, nil
}

func (a *AttendanceRepositoryImpl) UpdateAttendancePenalty(AttendanceId int, penalty float64) (*models.Attendance, error) {
	query := "UPDATE attendances SET penalty=? WHERE id=?"
	_, err := a.DB.Exec(query, AttendanceId, penalty)
	if err != nil {
		return nil, err
	}
	return a.GetAttendanceById(AttendanceId)
}
