// the notification connection code has been disabled:
// MySQL has no equivalent of PostgreSQL's LISTEN/NOTIFY, so the queue server
// polls for pending jobs on a short interval instead of being woken by a
// notification trigger.

package server

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/bitmagnet-io/bitmagnet/internal/database/dao"
	"github.com/bitmagnet-io/bitmagnet/internal/model"
	"github.com/bitmagnet-io/bitmagnet/internal/queue"
	"github.com/bitmagnet-io/bitmagnet/internal/queue/handler"
	"go.uber.org/zap"
	"golang.org/x/sync/semaphore"
	"gorm.io/gen"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// pollInterval is how often the queue server checks for pending jobs.
// MySQL cannot notify the queue server of new jobs, so it polls instead.
const pollInterval = time.Second

type server struct {
	stopped    chan struct{}
	query      *dao.Query
	handlers   []handler.Handler
	gcInterval time.Duration
	logger     *zap.SugaredLogger
}

func (s *server) Start(ctx context.Context) (err error) {
	ctx, cancel := context.WithCancel(ctx)

	defer func() {
		if err != nil {
			cancel()
		}
	}()

	handlers := make([]serverHandler, len(s.handlers))

	for i, h := range s.handlers {
		sh := serverHandler{
			Handler: h,
			sem:     semaphore.NewWeighted(int64(h.Concurrency)),
			query:   s.query,
			logger:  s.logger.With("queue", h.Queue),
		}
		handlers[i] = sh

		go sh.start(ctx)
	}

	go func() {
		for {
			select {
			case <-s.stopped:
				cancel()
			case <-ctx.Done():
				return
			}
		}
	}()
	go s.runGarbageCollection(ctx)

	return
}

func (s *server) runGarbageCollection(ctx context.Context) {
	for {
		if err := s.collectGarbage(ctx); err != nil {
			s.logger.Errorw("error deleting old queue jobs", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(s.gcInterval):
			continue
		}
	}
}

// collectGarbage deletes processed and failed jobs that have been archived for
// longer than their archival duration.
// archival_duration is a bigint number of seconds, so the cutoff timestamp is
// calculated in Go rather than in SQL.
func (s *server) collectGarbage(ctx context.Context) error {
	archivalDurations, err := s.distinctArchivalDurations(ctx)
	if err != nil {
		return err
	}

	now := time.Now()

	for _, archivalDuration := range archivalDurations {
		cutoff := now.Add(-time.Duration(archivalDuration) * time.Second)

		tx := s.query.QueueJob.WithContext(ctx).Where(
			s.query.QueueJob.Status.In(string(model.QueueJobStatusProcessed), string(model.QueueJobStatusFailed)),
		).
			UnderlyingDB().Where(
			"queue_jobs.ran_at < ?",
			cutoff,
		).Where(
			"queue_jobs.archival_duration = ?",
			archivalDuration,
		).Delete(&model.QueueJob{})
		if tx.Error != nil {
			return tx.Error
		}

		if tx.RowsAffected > 0 {
			s.logger.Debugw("deleted old queue jobs", "count", tx.RowsAffected)
		}
	}

	return nil
}

// distinctArchivalDurations returns the distinct archival durations, in seconds,
// currently in use by the queue jobs.
func (s *server) distinctArchivalDurations(ctx context.Context) ([]int64, error) {
	var archivalDurations []int64

	rows, err := s.query.QueueJob.WithContext(ctx).UnderlyingDB().
		Raw("SELECT DISTINCT archival_duration FROM queue_jobs").Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var archivalDuration int64
		if err := rows.Scan(&archivalDuration); err != nil {
			return nil, err
		}

		archivalDurations = append(archivalDurations, archivalDuration)
	}

	return archivalDurations, rows.Err()
}

type serverHandler struct {
	handler.Handler
	sem    *semaphore.Weighted
	query  *dao.Query
	logger *zap.SugaredLogger
}

func (h *serverHandler) start(ctx context.Context) {
	checkTicker := time.NewTicker(1)
	pollTicker := time.NewTicker(pollInterval)

	defer checkTicker.Stop()
	defer pollTicker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-pollTicker.C:
			// MySQL has no notification mechanism, so poll for pending jobs.
			if semErr := h.sem.Acquire(ctx, 1); semErr != nil {
				return
			}

			go func() {
				defer h.sem.Release(1)
				jobID, _, err := h.handleJob(ctx)
				// if a job was found, we should check straight away for another job,
				// otherwise we wait for the poll interval
				if err == nil && jobID != "" {
					checkTicker.Reset(1)
				}
			}()
		case <-checkTicker.C:
			if semErr := h.sem.Acquire(ctx, 1); semErr != nil {
				return
			}

			checkTicker.Reset(h.CheckInterval)

			go func() {
				defer h.sem.Release(1)
				jobID, _, err := h.handleJob(ctx)
				// if a job was found, we should check straight away for another job,
				// otherwise we wait for the check interval
				if err == nil && jobID != "" {
					checkTicker.Reset(1)
				}
			}()
		}
	}
}

func (h *serverHandler) handleJob(
	ctx context.Context,
	conds ...gen.Condition,
) (jobID string, processed bool, err error) {
	err = h.query.Transaction(func(tx *dao.Query) error {
		job, findErr := tx.QueueJob.WithContext(ctx).Where(
			append(
				conds,
				h.query.QueueJob.Queue.Eq(h.Queue),
				h.query.QueueJob.Status.In(
					string(model.QueueJobStatusPending),
					string(model.QueueJobStatusRetry),
				),
				h.query.QueueJob.RunAfter.Lte(time.Now()),
			)...,
		).Order(
			h.query.QueueJob.Status.Eq(string(model.QueueJobStatusRetry)),
			h.query.QueueJob.Priority,
			h.query.QueueJob.RunAfter,
		).Clauses(clause.Locking{
			Strength: "UPDATE",
			Options:  "SKIP LOCKED",
		}).First()
		if findErr != nil {
			if errors.Is(findErr, gorm.ErrRecordNotFound) {
				return nil
			}

			return findErr
		}

		jobID = job.ID

		var jobErr error
		if job.Deadline.Valid && job.Deadline.Time.Before(time.Now()) {
			jobErr = ErrJobExceededDeadline

			h.logger.Debugw("job deadline is in the past, skipping", "job_id", job.ID)
		} else {
			// check if the job is being retried and increment retry count accordingly
			if job.Status != model.QueueJobStatusPending {
				job.Retries++
			}
			// execute the queue handler of this job
			jobErr = handler.Exec(ctx, h.Handler, *job)
		}

		job.RanAt = sql.NullTime{Time: time.Now(), Valid: true}

		if jobErr != nil {
			h.logger.Errorw("job failed", "error", jobErr)

			if job.Retries < job.MaxRetries {
				job.Status = model.QueueJobStatusRetry
				job.RunAfter = queue.CalculateBackoff(job.Retries)
			} else {
				job.Status = model.QueueJobStatusFailed
			}

			job.Error = model.NewNullString(jobErr.Error())
		} else {
			job.Status = model.QueueJobStatusProcessed
			processed = true
		}

		_, updateErr := tx.QueueJob.WithContext(ctx).Updates(job)

		return updateErr
	})
	if err != nil {
		h.logger.Error("error handling job", "error", err)
	} else if processed {
		h.logger.Debugw("job processed", "job_id", jobID)
	}

	return
}

var ErrJobExceededDeadline = errors.New("the job did not complete before its deadline")
