package service

import (
	"fmt"
	"linkedin/internal/repository"
)

// ConnectionService handles connection-related business logic.
type ConnectionService struct {
	connRepo repository.ConnectionRepository
	userRepo repository.UserRepository
}

func NewConnectionService(connRepo repository.ConnectionRepository, userRepo repository.UserRepository) *ConnectionService {
	return &ConnectionService{connRepo: connRepo, userRepo: userRepo}
}

func (s *ConnectionService) Connect(userID1, userID2 string) error {
	// Validate both users exist
	if _, err := s.userRepo.GetByID(userID1); err != nil {
		return fmt.Errorf("user1: %w", err)
	}
	if _, err := s.userRepo.GetByID(userID2); err != nil {
		return fmt.Errorf("user2: %w", err)
	}
	return s.connRepo.Connect(userID1, userID2)
}

func (s *ConnectionService) GetConnections(userID string) ([]string, error) {
	if _, err := s.userRepo.GetByID(userID); err != nil {
		return nil, err
	}
	return s.connRepo.GetConnections(userID), nil
}

func (s *ConnectionService) AreConnected(userID1, userID2 string) bool {
	return s.connRepo.AreConnected(userID1, userID2)
}

