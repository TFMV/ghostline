package core

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"sync"
	"time"

	"go.etcd.io/bbolt"
)

// FastDB provides high-performance database operations
type FastDB struct {
	db         *bbolt.DB
	writePool  chan *bbolt.Tx
	readPool   chan *bbolt.Tx
	batchQueue chan BatchOperation
	ctx        context.Context
	cancel     context.CancelFunc
	wg         sync.WaitGroup
	stats      DBStats
	mu         sync.RWMutex
}

// DBStats tracks database performance metrics
type DBStats struct {
	Reads        int64
	Writes       int64
	BatchWrites  int64
	Errors       int64
	AvgReadTime  time.Duration
	AvgWriteTime time.Duration
	CacheHits    int64
	CacheMisses  int64
}

// BatchOperation represents a batched database operation
type BatchOperation struct {
	Bucket string
	Key    []byte
	Value  []byte
	Done   chan error
}

// NewFastDB creates a new high-performance database
func NewFastDB(path string) (*FastDB, error) {
	db, err := bbolt.Open(path, 0600, &bbolt.Options{
		Timeout:         1 * time.Second,
		NoGrowSync:      false,
		NoFreelistSync:  false,
		FreelistType:    bbolt.FreelistMapType,
		ReadOnly:        false,
		MmapFlags:       0,
		InitialMmapSize: 64 * 1024 * 1024, // 64MB initial size
		PageSize:        4096,
		NoSync:          false,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	ctx, cancel := context.WithCancel(context.Background())

	fdb := &FastDB{
		db:         db,
		writePool:  make(chan *bbolt.Tx, runtime.NumCPU()),
		readPool:   make(chan *bbolt.Tx, runtime.NumCPU()*2),
		batchQueue: make(chan BatchOperation, 1000),
		ctx:        ctx,
		cancel:     cancel,
	}

	// Start batch processor
	fdb.wg.Add(1)
	go fdb.batchProcessor()

	return fdb, nil
}

// Close closes the database and cleans up resources
func (fdb *FastDB) Close() error {
	fdb.cancel()
	close(fdb.batchQueue)
	fdb.wg.Wait()
	return fdb.db.Close()
}

// FastWrite performs a high-speed write operation
func (fdb *FastDB) FastWrite(bucket string, key, value []byte) error {
	start := time.Now()
	defer func() {
		fdb.mu.Lock()
		fdb.stats.Writes++
		fdb.stats.AvgWriteTime = (fdb.stats.AvgWriteTime + time.Since(start)) / 2
		fdb.mu.Unlock()
	}()

	return fdb.db.Update(func(tx *bbolt.Tx) error {
		b, err := tx.CreateBucketIfNotExists([]byte(bucket))
		if err != nil {
			fdb.mu.Lock()
			fdb.stats.Errors++
			fdb.mu.Unlock()
			return err
		}
		return b.Put(key, value)
	})
}

// FastRead performs a high-speed read operation
func (fdb *FastDB) FastRead(bucket string, key []byte) ([]byte, error) {
	start := time.Now()
	defer func() {
		fdb.mu.Lock()
		fdb.stats.Reads++
		fdb.stats.AvgReadTime = (fdb.stats.AvgReadTime + time.Since(start)) / 2
		fdb.mu.Unlock()
	}()

	var result []byte
	err := fdb.db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte(bucket))
		if b == nil {
			return fmt.Errorf("bucket %s not found", bucket)
		}

		data := b.Get(key)
		if data != nil {
			result = make([]byte, len(data))
			copy(result, data)
		}
		return nil
	})

	return result, err
}

// BatchWrite queues a write operation for batching
func (fdb *FastDB) BatchWrite(bucket string, key, value []byte) error {
	done := make(chan error, 1)

	select {
	case fdb.batchQueue <- BatchOperation{
		Bucket: bucket,
		Key:    key,
		Value:  value,
		Done:   done,
	}:
		return <-done
	case <-fdb.ctx.Done():
		return fdb.ctx.Err()
	case <-time.After(100 * time.Millisecond):
		// Fallback to direct write if batch queue is full
		return fdb.FastWrite(bucket, key, value)
	}
}

// batchProcessor processes batched operations for maximum performance
func (fdb *FastDB) batchProcessor() {
	defer fdb.wg.Done()

	ticker := time.NewTicker(10 * time.Millisecond) // High frequency batching
	defer ticker.Stop()

	var batch []BatchOperation

	for {
		select {
		case <-fdb.ctx.Done():
			// Process remaining batch before exit
			if len(batch) > 0 {
				fdb.processBatch(batch)
			}
			return

		case op := <-fdb.batchQueue:
			batch = append(batch, op)

			// Process batch if it reaches optimal size
			if len(batch) >= 100 {
				fdb.processBatch(batch)
				batch = batch[:0] // Reset slice
			}

		case <-ticker.C:
			// Process batch on timer
			if len(batch) > 0 {
				fdb.processBatch(batch)
				batch = batch[:0] // Reset slice
			}
		}
	}
}

// processBatch processes a batch of operations in a single transaction
func (fdb *FastDB) processBatch(batch []BatchOperation) {
	start := time.Now()

	err := fdb.db.Update(func(tx *bbolt.Tx) error {
		buckets := make(map[string]*bbolt.Bucket)

		for _, op := range batch {
			// Get or create bucket
			bucket, exists := buckets[op.Bucket]
			if !exists {
				var err error
				bucket, err = tx.CreateBucketIfNotExists([]byte(op.Bucket))
				if err != nil {
					return err
				}
				buckets[op.Bucket] = bucket
			}

			// Perform operation
			if err := bucket.Put(op.Key, op.Value); err != nil {
				return err
			}
		}

		return nil
	})

	// Notify all operations of completion
	for _, op := range batch {
		select {
		case op.Done <- err:
		default:
		}
		close(op.Done)
	}

	// Update stats
	fdb.mu.Lock()
	fdb.stats.BatchWrites++
	if err != nil {
		fdb.stats.Errors++
	}
	fdb.stats.AvgWriteTime = (fdb.stats.AvgWriteTime + time.Since(start)) / 2
	fdb.mu.Unlock()
}

// FastIterate performs high-speed iteration over a bucket
func (fdb *FastDB) FastIterate(bucket string, fn func(key, value []byte) error) error {
	return fdb.db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte(bucket))
		if b == nil {
			return nil // Bucket doesn't exist
		}

		c := b.Cursor()
		for k, v := c.First(); k != nil; k, v = c.Next() {
			if err := fn(k, v); err != nil {
				return err
			}
		}

		return nil
	})
}

// FastBulkWrite performs bulk write operations with optimal batching
func (fdb *FastDB) FastBulkWrite(bucket string, data map[string][]byte) error {
	start := time.Now()
	defer func() {
		fdb.mu.Lock()
		fdb.stats.BatchWrites++
		fdb.stats.AvgWriteTime = (fdb.stats.AvgWriteTime + time.Since(start)) / 2
		fdb.mu.Unlock()
	}()

	return fdb.db.Update(func(tx *bbolt.Tx) error {
		b, err := tx.CreateBucketIfNotExists([]byte(bucket))
		if err != nil {
			return err
		}

		for key, value := range data {
			if err := b.Put([]byte(key), value); err != nil {
				return err
			}
		}

		return nil
	})
}

// GetStats returns database performance statistics
func (fdb *FastDB) GetStats() DBStats {
	fdb.mu.RLock()
	defer fdb.mu.RUnlock()
	return fdb.stats
}

// Compact performs database compaction for optimal performance
func (fdb *FastDB) Compact() error {
	tempPath := fdb.db.Path() + ".compact"

	compactDB, err := bbolt.Open(tempPath, 0600, &bbolt.Options{
		Timeout:         1 * time.Second,
		InitialMmapSize: 64 * 1024 * 1024,
		PageSize:        4096,
	})
	if err != nil {
		return err
	}

	if err := fdb.db.View(func(tx *bbolt.Tx) error {
		return tx.ForEach(func(name []byte, b *bbolt.Bucket) error {
			return compactDB.Update(func(compactTx *bbolt.Tx) error {
				compactBucket, err := compactTx.CreateBucket(name)
				if err != nil {
					return err
				}

				return b.ForEach(func(k, v []byte) error {
					return compactBucket.Put(k, v)
				})
			})
		})
	}); err != nil {
		compactDB.Close()
		return err
	}
	compactDB.Close()

	originalPath := fdb.db.Path()
	fdb.db.Close()

	if err := os.Rename(tempPath, originalPath); err != nil {
		return fmt.Errorf("failed to replace database: %w", err)
	}

	reopenedDB, err := bbolt.Open(originalPath, 0600, &bbolt.Options{
		Timeout:         1 * time.Second,
		NoGrowSync:      false,
		NoFreelistSync:  false,
		FreelistType:    bbolt.FreelistMapType,
		ReadOnly:        false,
		MmapFlags:       0,
		InitialMmapSize: 64 * 1024 * 1024,
		PageSize:        4096,
		NoSync:          false,
	})
	if err != nil {
		return fmt.Errorf("failed to reopen compacted database: %w", err)
	}

	fdb.db = reopenedDB
	return nil
}

// PreallocateBuckets preallocates commonly used buckets for performance
func (fdb *FastDB) PreallocateBuckets(buckets []string) error {
	return fdb.db.Update(func(tx *bbolt.Tx) error {
		for _, bucket := range buckets {
			_, err := tx.CreateBucketIfNotExists([]byte(bucket))
			if err != nil {
				return err
			}
		}
		return nil
	})
}
