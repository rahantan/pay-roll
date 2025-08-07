package services

import (
	"fmt"
	"pay-roll/internal/dto/request"
	"pay-roll/internal/dto/response"
	"pay-roll/internal/repositories"
	"pay-roll/internal/services/exception"
)

type WorkTimeServiceImpl struct {
	repositories.WorkTimeRepository
	AttendanceService
}

func NewWorkTimeService(r repositories.WorkTimeRepository, att AttendanceService) WorkTimeService {
	return &WorkTimeServiceImpl{
		WorkTimeRepository: r,
		AttendanceService:  att,
	}
}

func (w *WorkTimeServiceImpl) Create(req *request.ReqWorkTime) (*response.ResWorkTime, error) {

	result, err := w.WorkTimeRepository.Create(req)
	if err != nil {
		return nil, err
	}

	return exception.ResWorkTime(result), nil
}

func (w *WorkTimeServiceImpl) DeleteById(wtId int) error {

	return w.WorkTimeRepository.DeleteById(wtId)
}

func (w *WorkTimeServiceImpl) UpdateById(req *request.ReqWorkTime, wtId int) (*response.ResWorkTime, error) {

	result, err := w.WorkTimeRepository.UpdateById(req, wtId)
	if err != nil {
		return nil, err
	}

	return exception.ResWorkTime(result), nil
}

func (w *WorkTimeServiceImpl) GetById(wtId int) (*response.ResWorkTime, error) {

	result, err := w.WorkTimeRepository.GetById(wtId)
	if err != nil {
		return nil, err
	}

	return exception.ResWorkTime(result), nil
}

func (w *WorkTimeServiceImpl) GetAll() ([]*response.ResWorkTime, error) {

	wts, err := w.WorkTimeRepository.GetAll()
	if err != nil {
		return nil, err
	}

	var wtsRes []*response.ResWorkTime
	for _, result := range wts {
		wtsRes = append(wtsRes, exception.ResWorkTime(result))
	}

	return wtsRes, nil
}
func (w *WorkTimeServiceImpl) UpdateActivate(condition bool) error {

	if err := w.WorkTimeRepository.UpdateActivate(condition); err != nil {
		fmt.Println("err di wk")
		return err
	}

	if condition {
		if err := w.AttendanceService.StartAttendance(); err != nil {
			fmt.Println("err di at")
			return err
		}
	}

	return nil
}
