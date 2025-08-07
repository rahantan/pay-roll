package services

import (
	"pay-roll/internal/dto/request"
	"pay-roll/internal/dto/response"
	"pay-roll/internal/repositories"
	"pay-roll/internal/services/exception"
)

type PositionServiceImpl struct {
	repositories.PositionRepository
	repositories.WorkTimeRepository
}

func NewPositionService(r repositories.PositionRepository, w repositories.WorkTimeRepository) PositionService {

	return &PositionServiceImpl{
		PositionRepository: r,
		WorkTimeRepository: w,
	}
}
func (p *PositionServiceImpl) Create(req *request.ReqPosition) (*response.ResPosition, error) {

	result, err := p.PositionRepository.Create(req)
	if err != nil {
		return nil, err
	}

	return exception.ResPosition(result), nil
}

func (p *PositionServiceImpl) GetById(positionId int) (*response.ResPosition, error) {

	position, err := p.PositionRepository.GetById(positionId)
	if err != nil {
		return nil, err
	}

	return exception.ResPosition(position), nil
}

func (p *PositionServiceImpl) DeleteById(positionId int) error {

	return p.PositionRepository.DeleteById(positionId)

}

func (p *PositionServiceImpl) UpdateById(req *request.ReqPosition, positionId int) (*response.ResPosition, error) {

	result, err := p.PositionRepository.UpdateById(req, positionId)
	if err != nil {
		return nil, err
	}

	return exception.ResPosition(result), nil
}

func (p *PositionServiceImpl) GetAll() ([]*response.ResPosition, error) {

	positions, err := p.PositionRepository.GetAll()
	if err != nil {
		return nil, err
	}

	var resPostions []*response.ResPosition
	for _, result := range positions {
		resPostions = append(resPostions, exception.ResPosition(result))
	}

	return resPostions, nil
}
