package services

import "github.com/vivekverma328/grocery-store-management-system/models"

type DashboardRepository interface {
	GetStats() (models.DashboardStats, error)
}

type DashboardService struct {
	repo DashboardRepository
}

func NewDashboardService(repo DashboardRepository) *DashboardService {
	return &DashboardService{
		repo: repo,
	}
}

func (s *DashboardService) GetStats() (models.DashboardStats, error) {
	return s.repo.GetStats()
}
