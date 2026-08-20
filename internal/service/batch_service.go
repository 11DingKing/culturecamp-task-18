package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"culturecamp/internal/auditlog"
	"culturecamp/internal/domain"
	"culturecamp/internal/store"
)

type BatchService struct {
	store   store.Store
	itemSvc *ItemService
	clock   domain.Clock
}

func NewBatchService(s store.Store, itemSvc *ItemService, clock domain.Clock) *BatchService {
	return &BatchService{store: s, itemSvc: itemSvc, clock: clock}
}

type BatchImportRequest struct {
	WindowID string                `json:"service_station_id"`
	Items    []RegisterItemRequest `json:"items"`
}

func (s *BatchService) Import(ctx context.Context, req BatchImportRequest) (*domain.BatchImportResult, error) {
	now := s.clock.Now()
	result := &domain.BatchImportResult{
		BatchID:   uuid.NewString(),
		TotalRows: len(req.Items),
	}

	for i, itemReq := range req.Items {
		item, err := s.itemSvc.Register(ctx, itemReq)
		if err != nil {
			result.Results = append(result.Results, domain.BatchRowResult{
				RowIndex:    i,
				ExternalRef: itemReq.ExternalRef,
				Error:       err.Error(),
			})
			result.FailureCount++
			continue
		}
		result.Results = append(result.Results, domain.BatchRowResult{
			RowIndex:    i,
			ExternalRef: itemReq.ExternalRef,
			Success:     true,
			ItemID:      item.ID,
		})
		result.SuccessCount++
	}

	batch := &domain.ImportBatch{
		ID:           result.BatchID,
		WindowID:     req.WindowID,
		BatchDate:    now,
		TotalRows:    result.TotalRows,
		SuccessCount: result.SuccessCount,
		FailureCount: result.FailureCount,
		ImportedAt:   now,
		DataVersion:  domain.DataVersion,
	}

	if err := s.store.WithTx(ctx, func(tx store.Tx) error {
		if err := tx.SaveBatch(ctx, batch); err != nil {
			return fmt.Errorf("save batch: %w", err)
		}
		audit := auditlog.NewEntry(batch.ID, "batch", auditlog.ActionBatchImport, req.WindowID, now,
			fmt.Sprintf("%d success, %d fail", result.SuccessCount, result.FailureCount))
		return tx.SaveAudit(ctx, audit)
	}); err != nil {
		return nil, fmt.Errorf("save import batch: %w", err)
	}

	return result, nil
}

type BatchExportRequest struct {
	From time.Time `json:"from"`
	To   time.Time `json:"to"`
}

func (s *BatchService) Export(ctx context.Context, req BatchExportRequest) ([]*domain.RightsCase, int, error) {
	var exported []*domain.RightsCase
	offset := 0
	for {
		if err := ctx.Err(); err != nil {
			return nil, 0, err
		}
		items, total, err := s.store.ListItems(ctx, domain.ItemFilter{
			From: req.From, To: req.To, PageSize: domain.ExportPageSize, PageOffset: offset,
		})
		if err != nil {
			return nil, 0, err
		}
		exported = append(exported, items...)
		next, done := domain.NextExportPage(offset, len(items))
		if done {
			return exported, total, nil
		}
		if next <= offset {
			return nil, 0, fmt.Errorf("export pagination did not advance")
		}
		offset = next
	}
}
