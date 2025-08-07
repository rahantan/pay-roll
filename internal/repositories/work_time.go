package repositories

import (
	"database/sql"
	"errors"
	"net/http"
	"pay-roll/internal/dto/request"
	"pay-roll/internal/models"
	"pay-roll/internal/utils"
	"time"

	"github.com/jmoiron/sqlx"
)

type WorkTimeRepositoryImpl struct {
	*sqlx.DB
}

func NewWorkTime(db *sqlx.DB) WorkTimeRepository {
	return &WorkTimeRepositoryImpl{
		DB: db,
	}
}

func (w *WorkTimeRepositoryImpl) Create(req *request.ReqWorkTime) (*models.WorkTime, error) {

	query := "INSERT INTO work_times(title,start_time,end_time,is_active) VALUES(?,?,?,?)"

	result, err := w.DB.Exec(query, req.Title, req.StartTime, req.EndTime, false)
	if err != nil {
		return nil, utils.NewErrUtil(http.StatusInternalServerError, utils.ServerErrorStr, err.Error())
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, utils.NewErrUtil(http.StatusInternalServerError, utils.ServerErrorStr, err.Error())
	}

	return w.GetById(int(id))
}

func (w *WorkTimeRepositoryImpl) GetById(wtId int) (*models.WorkTime, error) {

	query := "SELECT * FROM work_times WHERE id=?"

	var wk models.WorkTime
	if err := w.DB.Get(&wk, query, wtId); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, utils.ErrIdNotFound
		}
		return nil, utils.NewErrUtil(http.StatusInternalServerError, utils.ServerErrorStr, err.Error())
	}

	return &wk, nil
}

func (w *WorkTimeRepositoryImpl) GetAll() ([]*models.WorkTime, error) {

	query := "SELECT * FROM work_times"

	var wks []*models.WorkTime
	if err := w.DB.Select(&wks, query); err != nil {
		return nil, utils.NewErrUtil(http.StatusInternalServerError, utils.ServerErrorStr, err.Error())
	}

	return wks, nil
}
func (w *WorkTimeRepositoryImpl) UpdateActivate(condition bool) error {

	var query string

	now := time.Now().Format("15:04:05")
	if condition {
		query = `
			UPDATE work_times
			SET is_active = true
			WHERE start_time <= ? AND end_time > ?`
	} else {
		query = `
			UPDATE work_times
			SET is_active = false
			WHERE start_time > ? OR end_time <= ?`
	}

	_, err := w.DB.Exec(query, now, now)
	if err != nil {
		return utils.NewErrUtil(http.StatusInternalServerError, utils.ServerErrorStr, err.Error())
	}

	return nil
}

func (w *WorkTimeRepositoryImpl) DeleteById(wtId int) error {

	query := "DELETE FROM work_times WHERE id=?"

	result, err := w.DB.Exec(query, wtId)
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

func (w *WorkTimeRepositoryImpl) UpdateById(req *request.ReqWorkTime, wtId int) (*models.WorkTime, error) {

	query := `UPDATE work_times SET
	title=?,
	start_time=?,
	end_time=?
	WHERE id=?
	`

	result, err := w.DB.Exec(query, req.Title, req.StartTime, req.EndTime, wtId)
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
	return w.GetById(wtId)
}
