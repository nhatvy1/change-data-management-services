package services

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"CDMS/internal/change"
	"CDMS/internal/inventory"
	"CDMS/internal/utils"

	"go.uber.org/zap"
)

const (
	minPollInterval = 5 * time.Second
	maxPollInterval = 3600 * time.Second
	pollTimeout     = 90 * time.Second
)

var ErrPollInProgress = errors.New("a polling run is already in progress")

type PollingStatus struct {
	Enabled         bool
	IntervalSeconds int
	Running         bool
	State           PollingStateRecord
	LastRun         *PollingRunRecord
	RecentRuns      []PollingRunRecord
}

type PollingController interface {
	Status(ctx context.Context) (PollingStatus, error)
	UpdateConfig(ctx context.Context, enabled *bool, intervalSeconds *int) (PollingStatus, error)
	RunNow(ctx context.Context) (PollingRunRecord, error)
	Start(ctx context.Context)
	Stop()
}

type PollingService struct {
	repo      CDMSRepository
	changes   ChangeService
	inventory inventory.Client
	log       *zap.Logger
	pageSize  int

	runMu   sync.Mutex
	running atomic.Bool

	cfgMu       sync.RWMutex
	enabled     bool
	interval    time.Duration
	reconfigure chan struct{}
	immediate   atomic.Bool

	lifecycleMu sync.Mutex
	cancel      context.CancelFunc
}

func NewPollingService(
	repo CDMSRepository,
	changes ChangeService,
	inventoryClient inventory.Client,
	log *zap.Logger,
	enabled bool,
	interval time.Duration,
	pageSize int,
) *PollingService {
	if repo == nil {
		panic("services: CDMSRepository is nil")
	}
	if changes == nil {
		panic("services: ChangeService is nil")
	}
	if inventoryClient == nil {
		panic("services: inventory.Client is nil")
	}
	if log == nil {
		log = zap.NewNop()
	}
	if interval < minPollInterval {
		interval = minPollInterval
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 100
	}
	return &PollingService{
		repo:        repo,
		changes:     changes,
		inventory:   inventoryClient,
		log:         log,
		pageSize:    pageSize,
		enabled:     enabled,
		interval:    interval,
		reconfigure: make(chan struct{}, 1),
	}
}

// Start runs the scheduler loop until Stop is called or ctx is cancelled.
func (s *PollingService) Start(ctx context.Context) {
	s.lifecycleMu.Lock()
	defer s.lifecycleMu.Unlock()
	if s.cancel != nil {
		return
	}
	loopCtx, cancel := context.WithCancel(ctx)
	s.cancel = cancel
	s.immediate.Store(true)
	go s.loop(loopCtx)
}

func (s *PollingService) Stop() {
	s.lifecycleMu.Lock()
	cancel := s.cancel
	s.cancel = nil
	s.lifecycleMu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (s *PollingService) signalReconfigure() {
	select {
	case s.reconfigure <- struct{}{}:
	default:
	}
}

func (s *PollingService) config() (bool, time.Duration) {
	s.cfgMu.RLock()
	defer s.cfgMu.RUnlock()
	return s.enabled, s.interval
}

func (s *PollingService) loop(ctx context.Context) {
	for {
		if ctx.Err() != nil {
			return
		}
		enabled, interval := s.config()
		if !enabled {
			select {
			case <-ctx.Done():
				return
			case <-s.reconfigure:
				continue
			}
		}

		wait := interval
		if s.immediate.Swap(false) {
			wait = time.Second
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-s.reconfigure:
			timer.Stop()
			continue
		case <-timer.C:
			if enabled, _ := s.config(); !enabled {
				continue
			}
			run, err := s.runPoll(ctx, "scheduled")
			switch {
			case errors.Is(err, ErrPollInProgress):
				s.log.Info("scheduled polling skipped: previous run still in progress")
			case err != nil:
				s.log.Warn("scheduled polling failed", zap.Error(err))
			default:
				s.log.Info("scheduled polling finished",
					zap.String("status", run.Status),
					zap.Int("fetched", run.Fetched),
					zap.Int("accepted", run.Accepted),
					zap.Int("duplicate", run.Duplicate),
				)
			}
		}
	}
}

func (s *PollingService) Status(ctx context.Context) (PollingStatus, error) {
	enabled, interval := s.config()
	state, err := s.repo.GetPollingState(ctx)
	if err != nil {
		return PollingStatus{}, err
	}
	runs, err := s.repo.ListPollingRuns(ctx, 10)
	if err != nil {
		return PollingStatus{}, err
	}
	if runs == nil {
		runs = []PollingRunRecord{}
	}
	status := PollingStatus{
		Enabled:         enabled,
		IntervalSeconds: int(interval.Seconds()),
		Running:         s.running.Load(),
		State:           state,
		RecentRuns:      runs,
	}
	if len(runs) > 0 {
		last := runs[0]
		status.LastRun = &last
	}
	return status, nil
}

func (s *PollingService) UpdateConfig(ctx context.Context, enabled *bool, intervalSeconds *int) (PollingStatus, error) {
	if intervalSeconds != nil {
		seconds := *intervalSeconds
		if seconds < int(minPollInterval.Seconds()) || seconds > int(maxPollInterval.Seconds()) {
			return PollingStatus{}, utils.NewAppError(
				http.StatusBadRequest,
				fmt.Sprintf("interval_seconds must be between %d and %d", int(minPollInterval.Seconds()), int(maxPollInterval.Seconds())),
				nil,
			)
		}
	}
	if enabled == nil && intervalSeconds == nil {
		return PollingStatus{}, utils.NewAppError(http.StatusBadRequest, "enabled or interval_seconds is required", nil)
	}

	s.cfgMu.Lock()
	wasEnabled := s.enabled
	if enabled != nil {
		s.enabled = *enabled
	}
	if intervalSeconds != nil {
		s.interval = time.Duration(*intervalSeconds) * time.Second
	}
	becameEnabled := !wasEnabled && s.enabled
	s.cfgMu.Unlock()

	if becameEnabled {
		s.immediate.Store(true)
	}
	s.signalReconfigure()

	return s.Status(ctx)
}

// RunNow triggers a manual poll. The poll keeps running with its own timeout if
// the caller disconnects, so partially processed data is always finalized.
func (s *PollingService) RunNow(ctx context.Context) (PollingRunRecord, error) {
	run, err := s.runPoll(context.Background(), "manual")
	if errors.Is(err, ErrPollInProgress) {
		return PollingRunRecord{}, utils.NewAppError(http.StatusConflict, "a polling run is already in progress", nil)
	}
	if err != nil {
		s.log.Error("manual polling failed", zap.Error(err))
		return PollingRunRecord{}, utils.NewAppError(http.StatusServiceUnavailable, "polling could not be completed; check the database and try again", nil)
	}
	return run, nil
}

func (s *PollingService) runPoll(parent context.Context, trigger string) (PollingRunRecord, error) {
	if !s.runMu.TryLock() {
		return PollingRunRecord{}, ErrPollInProgress
	}
	defer s.runMu.Unlock()

	s.running.Store(true)
	defer s.running.Store(false)

	ctx, cancel := context.WithTimeout(parent, pollTimeout)
	defer cancel()

	startedAt := time.Now().UTC()
	run := PollingRunParams{
		Trigger:   trigger,
		Status:    "failed",
		StartedAt: startedAt,
	}

	state, err := s.repo.GetPollingState(ctx)
	if err != nil {
		return PollingRunRecord{}, fmt.Errorf("load polling state: %w", err)
	}
	watermark := state.Watermark
	activeWatermark := watermark

	var (
		maxSourceUpdated *time.Time
		errorMessages    []string
		fetchFailed      bool
		internalFailed   bool
	)

	pages := 0
	page := 1
	for {
		pageData, err := s.inventory.ListProducts(ctx, activeWatermark, page, s.pageSize)
		if err != nil {
			fetchFailed = true
			errorMessages = append(errorMessages, err.Error())
			break
		}
		pages++
		items := pageData.Items
		run.Fetched += len(items)

		for _, dto := range items {
			if ts, parseErr := change.ParseTime(dto.UpdatedAt); parseErr == nil {
				if maxSourceUpdated == nil || ts.After(*maxSourceUpdated) {
					t := ts
					maxSourceUpdated = &t
				}
			}

			product, convErr := dto.ToProduct()
			if convErr != nil {
				run.Failed++
				s.changes.RecordRejected(ctx, change.ChannelPolling, dto.ProductID, dto.Version, convErr.Error())
				continue
			}

			result, procErr := s.changes.Process(ctx, change.ChannelPolling, "", product)
			if procErr != nil {
				run.Failed++
				var appErr *utils.AppErr
				if errors.As(procErr, &appErr) && appErr.StatusCode < 500 {
					// Validation/data error: already recorded as rejected, continue with next item.
					continue
				}
				internalFailed = true
				errorMessages = append(errorMessages, procErr.Error())
				break
			}
			switch result.Result {
			case change.ResultAccepted:
				run.Accepted++
			case change.ResultDuplicate:
				run.Duplicate++
			case change.ResultStale:
				run.Stale++
			case change.ResultConflict:
				run.Conflict++
			}
		}

		if internalFailed {
			break
		}

		totalPages := pageData.Pagination.TotalPages
		if len(items) == 0 {
			break
		}
		if totalPages > 0 && page >= totalPages {
			break
		}
		if totalPages == 0 && len(items) < s.pageSize {
			break
		}
		page++
		if page > 100000 {
			internalFailed = true
			errorMessages = append(errorMessages, "pagination safety limit reached")
			break
		}
	}
	run.Pages = pages

	newWatermark := watermark
	if maxSourceUpdated != nil && (watermark == nil || maxSourceUpdated.After(*watermark)) {
		newWatermark = maxSourceUpdated
	}

	if !fetchFailed && !internalFailed {
		if err := s.repo.UpdatePollingState(ctx, newWatermark); err != nil {
			internalFailed = true
			errorMessages = append(errorMessages, "update polling state: "+err.Error())
		}
	}

	run.Watermark = watermark
	switch {
	case fetchFailed || internalFailed:
		run.Status = "failed"
		run.Watermark = watermark
	case run.Failed > 0:
		run.Status = "partial"
		run.Watermark = newWatermark
	default:
		run.Status = "success"
		run.Watermark = newWatermark
	}
	run.ErrorMessage = strings.Join(errorMessages, "; ")
	run.FinishedAt = time.Now().UTC()

	return s.repo.InsertPollingRun(ctx, run)
}
