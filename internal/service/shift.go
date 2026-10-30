package service

import (
	"context"
	"errors"

	"github.com/iqbalans/coffee-pos/internal/entity"
	"github.com/iqbalans/coffee-pos/internal/repository"
)

type ShiftService struct {
	shiftRepo repository.ShiftRepository
	orderRepo repository.OrderRepository
}

func NewShiftService(shiftRepo repository.ShiftRepository, orderRepo repository.OrderRepository) *ShiftService {
	return &ShiftService{
		shiftRepo: shiftRepo,
		orderRepo: orderRepo,
	}
}

func (s *ShiftService) Open(ctx context.Context, cashierID string, req entity.OpenShiftRequest) (*entity.Shift, error) {
	activeShift, err := s.shiftRepo.FindOpenByCashierID(ctx, cashierID)
	if err != nil {
		return nil, err
	}
	if activeShift != nil {
		return nil, errors.New("kamu sudah punya shift yang sedang aktif")
	}

	shift := &entity.Shift{
		CashierID:   cashierID,
		OpeningCash: req.OpeningCash,
		Notes:       req.Notes,
		Status:      entity.ShiftStatusOpen,
	}

	if err := s.shiftRepo.Create(ctx, shift); err != nil {
		return nil, err
	}

	return s.shiftRepo.FindByID(ctx, shift.ID)
}

func (s *ShiftService) GetCurrent(ctx context.Context, cashierID string) (*entity.Shift, error) {
	shift, err := s.shiftRepo.FindOpenByCashierID(ctx, cashierID)
	if err != nil {
		return nil, err
	}
	if shift == nil {
		return nil, errors.New("tidak ada shift yang sedang aktif")
	}

	return s.shiftRepo.FindByID(ctx, shift.ID)
}

func (s *ShiftService) Close(ctx context.Context, cashierID string, req entity.CloseShiftRequest) (*entity.Shift, error) {
	shift, err := s.shiftRepo.FindOpenByCashierID(ctx, cashierID)
	if err != nil {
		return nil, err
	}
	if shift == nil {
		return nil, errors.New("tidak ada shift yang sedang aktif")
	}

	totalTransactions, err := s.orderRepo.CountPaidByShiftID(ctx, shift.ID)
	if err != nil {
		return nil, err
	}

	if err := s.shiftRepo.UpdateTotalTransactions(ctx, shift.ID, totalTransactions); err != nil {
		return nil, err
	}
	if err := s.shiftRepo.Close(ctx, shift.ID, req.ClosingCash, req.Notes); err != nil {
		return nil, err
	}

	return s.shiftRepo.FindByID(ctx, shift.ID)
}
