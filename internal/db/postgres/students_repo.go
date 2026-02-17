package db

import (
	"context"
	"errors"
	"sno-webapp/internal/models"
)

// Интерфейс для работы с данными студентов
type StudentRepository interface {
	CreateStudent(ctx context.Context, st models.Student) (int64, error)
	GetStudentByTGID(ctx context.Context, tgID int64) (models.Student, error)
	GetAllStudents(ctx context.Context) ([]models.Student, error)
	UpdateStudent(ctx context.Context, st models.Student) error
	UpdateStudentBalance(ctx context.Context, tg_id int64, balance float64) error
	DeleteStudent(ctx context.Context, tgID int64) error
	GetLeaderboard(ctx context.Context) ([]models.Student, error)
}

// Конкретная реализация StudentRepository через PostgresRepository
type PostgresStudentRepository struct {
	*PostgresRepository
}

func NewPostgresStudentRepository(db *PostgresRepository) *PostgresStudentRepository {
	return &PostgresStudentRepository{
		PostgresRepository: db,
	}
}

// Создание студента
func (pg *PostgresStudentRepository) CreateStudent(ctx context.Context, st models.Student) (int64, error) {
	row := pg.db.QueryRowContext(ctx, `
INSERT INTO students (tg_id, tg_name, first_name, last_name, vk_url, profile_img, balance, total_balance)
VALUES ($1,$2,$3,$4,$5,$6, $7, $8) RETURNING tg_id
`, st.TGID, st.TGName, st.FirstName, st.LastName, st.VKURL, st.ProfileImg, st.Balance, st.TotalBalance)
	var tg_id int64
	if err := row.Scan(&tg_id); err != nil {
		return 0, err
	}
	return tg_id, nil
}

// Получение одного студента по tg_id телеграма
func (pg *PostgresStudentRepository) GetStudentByTGID(ctx context.Context, TgId int64) (models.Student, error) {
	st := models.Student{}
	err := pg.db.QueryRowContext(ctx, `
SELECT tg_id, tg_name, first_name, last_name, vk_url, profile_img, created_at, updated_at, balance, total_balance
FROM students WHERE tg_id=$1
`, TgId).Scan(&st.TGID, &st.TGName, &st.FirstName, &st.LastName, &st.VKURL, &st.ProfileImg, &st.CreatedAt, &st.UpdatedAt, &st.Balance, &st.TotalBalance)
	if err != nil {
		return models.Student{}, err
	}
	return st, nil
}

// Получение списка всех студентов
func (pg *PostgresStudentRepository) GetAllStudents(ctx context.Context) ([]models.Student, error) {
	rows, err := pg.db.QueryContext(ctx, `
SELECT tg_id, tg_name, first_name, last_name, vk_url, profile_img, created_at, updated_at, balance, total_balance
FROM students ORDER BY tg_id DESC
`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Student
	for rows.Next() {
		st := models.Student{}
		if err := rows.Scan(&st.TGID, &st.TGName, &st.FirstName, &st.LastName, &st.VKURL, &st.ProfileImg, &st.CreatedAt, &st.UpdatedAt, &st.Balance, &st.TotalBalance); err != nil {
			return nil, err
		}
		out = append(out, st)
	}
	return out, rows.Err()
}

// Обновление данных студента
func (pg *PostgresStudentRepository) UpdateStudent(ctx context.Context, st models.Student) error {
	res, err := pg.db.ExecContext(ctx, `
UPDATE students SET first_name=$1, last_name=$2, vk_url=$3, profile_img=$4, updated_at=now(), balance=$5, total_balance=$6
WHERE tg_id=$7
`, st.FirstName, st.LastName, st.VKURL, st.ProfileImg, st.Balance, st.TotalBalance, st.TGID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return errors.New("not found")
	}
	return nil
}

// Удаление студента по tg_id
func (pg *PostgresStudentRepository) DeleteStudent(ctx context.Context, tg_id int64) error {
	res, err := pg.db.ExecContext(ctx, `
DELETE FROM students WHERE tg_id=$1
`, tg_id)
	if err != nil {
		return err
	}

	n, err := res.RowsAffected()
	if n == 0 {
		return errors.New("not found")
	}

	return nil
}

// Обновление баланса студента
func (pg *PostgresStudentRepository) UpdateStudentBalance(ctx context.Context, tg_id int64, balance float64) error {
	res, err := pg.db.ExecContext(ctx, `
UPDATE students SET balance=$1, updated_at=now()
WHERE tg_id=$2
`, balance, tg_id)
	if err != nil {
		return err
	}

	n, err := res.RowsAffected()
	if n == 0 {
		return errors.New("not found")
	}

	return nil
}

// Leaderboard
func (pg *PostgresStudentRepository) GetLeaderboard(ctx context.Context) ([]models.Student, error) {
	rows, err := pg.db.QueryContext(ctx, `
		SELECT 
			tg_id,
			COALESCE(first_name, '')    AS first_name,
			COALESCE(last_name, '')     AS last_name,
			COALESCE(vk_url, '')        AS vk_url,
			COALESCE(profile_img, '')   AS profile_img,
			COALESCE(balance, 0)        AS balance
		FROM students
		ORDER BY balance DESC, tg_id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.Student
	for rows.Next() {
		var s models.Student
		// Подстраиваемся под твою модель Student (добавь недостающие поля в ней, если нужно)
		if err := rows.Scan(&s.TGID, &s.FirstName, &s.LastName, &s.VKURL, &s.ProfileImg, &s.Balance); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}
