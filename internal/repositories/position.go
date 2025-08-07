package repositories

import (
	"database/sql"
	"errors"
	"net/http"
	"pay-roll/internal/dto/request"
	"pay-roll/internal/models"
	"pay-roll/internal/utils"

	"github.com/jmoiron/sqlx"
)

type PositionRepositoryImpl struct {
	*sqlx.DB
}

func NewPositionRepository(db *sqlx.DB) PositionRepository {
	return &PositionRepositoryImpl{
		DB: db,
	}
}
func (p *PositionRepositoryImpl) Create(req *request.ReqPosition) (*models.Position, error) {

	query := "INSERT INTO positions(title,salary,transport_allowance,meal_allowance) VALUE(?,?,?,?)"

	result, err := p.DB.Exec(query, req.Title, req.Salary, req.TransportAllowance, req.MealAllowance)
	if err != nil {
		return nil, utils.NewErrUtil(http.StatusInternalServerError, utils.ServerErrorStr, err.Error())
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, utils.NewErrUtil(http.StatusInternalServerError, utils.ServerErrorStr, err.Error())
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return nil, utils.NewErrUtil(http.StatusInternalServerError, utils.ServerErrorStr, err.Error())
	}

	if rows == 0 {
		return nil, utils.ErrIdNotFound
	}

	return p.GetById(int(id))
}

func (p *PositionRepositoryImpl) GetById(positionId int) (*models.Position, error) {

	query := `SELECT * FROM positions WHERE id=?`

	var position models.Position
	if err := p.DB.Get(&position, query, positionId); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, utils.ErrIdNotFound
		}
		return nil, utils.NewErrUtil(http.StatusInternalServerError, utils.ServerErrorStr, err.Error())
	}

	return &position, nil
}

func (p *PositionRepositoryImpl) UpdateById(req *request.ReqPosition, positionId int) (*models.Position, error) {

	query := "UPDATE positions SET title=?,salary=?,transport_allowance=?,meal_allowance=? WHERE id=?"

	result, err := p.DB.Exec(query, req.Title, req.Salary, req.TransportAllowance, req.MealAllowance, positionId)
	if err != nil {
		return nil, utils.NewErrUtil(http.StatusInternalServerError, utils.ServerErrorStr, err.Error())
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return nil, utils.NewErrUtil(http.StatusInternalServerError, utils.ServerErrorStr, err.Error())
	}

	if rows == 0 {
		return nil, utils.ErrIdNotFound
	}

	return p.GetById(positionId)
}

func (p *PositionRepositoryImpl) DeleteById(positionId int) error {

	query := "DELETE FROM positions WHERE id=?"

	result, err := p.DB.Exec(query, positionId)
	if err != nil {
		return utils.NewErrUtil(http.StatusInternalServerError, utils.ServerErrorStr, err.Error())
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return utils.NewErrUtil(http.StatusInternalServerError, utils.ServerErrorStr, err.Error())
	}

	if rows == 0 {
		return utils.ErrIdNotFound
	}
	return nil
}

func (p *PositionRepositoryImpl) GetAll() ([]*models.Position, error) {

	query := `SELECT * FROM positions`

	var positions []*models.Position
	if err := p.DB.Select(&positions, query); err != nil {
		return nil, utils.NewErrUtil(http.StatusInternalServerError, utils.ServerErrorStr, err.Error())
	}

	return positions, nil
}
