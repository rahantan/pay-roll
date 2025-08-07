package api

import (
	"pay-roll/internal/config"
	"pay-roll/internal/handlers"
	"pay-roll/internal/middlewares"
	"pay-roll/internal/services/exception"

	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	*config.Config
	Employee   handlers.EmployeeHandler
	Position   handlers.PositionHandler
	WorkTime   handlers.WorkTimeHandler
	Salary     handlers.SalaryHandler
	Attendance handlers.AttendanceHandler
	// TokenUtil  *utils.TokenUtil
}

func NewApi(app *fiber.App, handler *Handler) {
	// ======== AUTH ROUTE ========
	app.Post("/auth/login", handler.Employee.Login)

	auth := app.Group("/api", middlewares.JwtValidation(handler.Config.JWTSecretKey))
	auth.Post("/log-out", handler.Employee.Logout)

	auth.Get("/image", exception.LoadImage)

	// ======== ADMIN ROUTE ========
	admin := auth.Group("/admin", middlewares.RoleMiddleWare(1))

	admin.Get("", func(c *fiber.Ctx) error {
		return c.SendString("hay ini admin")
	})

	// ======== EMPLOYEE ROUTES ========
	admin.Get("/employees", handler.Employee.GetAllEmployee) //tess done
	admin.Post("/employees", handler.Employee.AddEmployee)   //tess done

	// ABSENSI — SPESIFIK DULUAN
	admin.Get("/employees/attendances", handler.Attendance.GetAttendancesByDate)                       //tess done
	admin.Get("/employees/:employeeId/attendances", handler.Attendance.GetAttendanceByEmployeeAndDate) //tess done

	// SALARY — PER EMPLOYEE
	admin.Post("/employees/salary-recaps", handler.Salary.AddSalaryRecaps)          //tess done
	admin.Get("/employees/salary-recaps", handler.Salary.GetAllSalaryRecapsByMonth) //tess done

	// EMPLOYEE DETAIL (paling bawah agar tidak override attendances)
	admin.Patch("/employees/:employeeId", handler.Employee.UpdateEmployeeById) //tess done
	admin.Get("/employees/:employeeId", handler.Employee.GetEmployeeByParamId) //tess done
	// admin.Delete("/employees/:employeeId", handler.Admin.DeleteEmployeeById) // optional

	// ======== POSITION ROUTES ========
	admin.Get("/positions", handler.Position.GetAllPosition)                         //tess done
	admin.Get("/positions/:positionId", handler.Position.GetPositionByIdParam)       //tess done
	admin.Post("/positions", handler.Position.CreatePosition)                        //tess done
	admin.Put("/positions/:positionId", handler.Position.UpdatePositionByIdParam)    //tess done
	admin.Delete("/positions/:positionId", handler.Position.DeletePositionByIdParam) //tess done

	// ======== WORKTIME ROUTES ========
	admin.Get("/work-times", handler.WorkTime.GetAllWorkTime)                   //tess done
	admin.Get("/work-times/:wtId", handler.WorkTime.GetWorkTimeByIdParam)       //tess done
	admin.Post("/work-times", handler.WorkTime.CreateWorkTime)                  //tess done
	admin.Patch("/work-times/:wtId", handler.WorkTime.UpdateWorkTimeByIdParam)  //tess done
	admin.Delete("/work-times/:wtId", handler.WorkTime.DeleteWorkTimeByIdParam) //tess done

	// Aktivasi jam kerja
	admin.Post("/work-times/activation", handler.WorkTime.ActivationWorkTimes) // tess done

	// ======== EMPLOYEE SELF-ACCESS ROUTES ========
	employee := auth.Group("/employee", middlewares.RoleMiddleWare(1, 2)) //tess done

	// BASIC PROFILE
	employee.Get("", handler.Employee.GetEmployeeByLocalId) //tess done

	// SALARY BY EMPLOYEE
	employee.Get("/salary-recaps", handler.Salary.GetSalariesByEmployeeAndYears) //tess done

	// ABSEN BY EMPLOYEE
	employee.Get("/attendances", handler.Attendance.GetAttendanceByLocalEmployeeAndDate) //tess done
	employee.Post("/attendances", handler.Attendance.AddAttendanceByEmployee)            //tess done
}
