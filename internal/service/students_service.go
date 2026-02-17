package service

import (
	"context"
	db "sno-webapp/internal/db/postgres"
	"sno-webapp/internal/models"
)

type StudentService struct {
	repo db.StudentRepository
}

func NewStudentService(repo db.StudentRepository) *StudentService {
	return &StudentService{repo: repo}
}

func (s *StudentService) CreateStudent(ctx context.Context, st models.Student) (int64, error) {
	return s.repo.CreateStudent(ctx, st)
}

func (s *StudentService) GetStudentByTGID(ctx context.Context, tgID int64) (models.Student, error) {
	return s.repo.GetStudentByTGID(ctx, tgID)
}

func (s *StudentService) GetAllStudents(ctx context.Context) ([]models.Student, error) {
	return s.repo.GetAllStudents(ctx)
}

func (s *StudentService) UpdateStudent(ctx context.Context, st models.Student) error {
	return s.repo.UpdateStudent(ctx, st)
}

func (s *StudentService) UpdateStudentBalance(ctx context.Context, tg_id int64, balance float64) error {
	return s.repo.UpdateStudentBalance(ctx, tg_id, balance)
}

func (s *StudentService) DeleteStudent(ctx context.Context, tg_id int64) error {
	return s.repo.DeleteStudent(ctx, tg_id)
}

func (s *StudentService) GetLeaderBoard(ctx context.Context) ([]models.Student, error) {
	return s.repo.GetLeaderboard(ctx)
}
