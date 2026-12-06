package queue

import (
	"errors"
	"fmt"
	"time"
	SQL "database/sql"

	"github.com/beyond3800/hawk/database"
)

type MySqlDriver struct{}

func (sql MySqlDriver) Push(message Message) error {
	err := setUpMySQLTable()
	if err != nil {
		fmt.Println("err",err)
		return err
	}

	_,err = database.HawkDB().Table("jobs").Create(map[string]any{
		"job": message.Job,
		"attempt": message.Attempt,
		"queue": message.Queue,
		"statue": message.Statue,
		"payload": message.Payload,
		"batch_id": message.BatchID,
	})
	if err != nil {
		fmt.Println("err",err)
		return err
	}
	return nil
}
func (sql MySqlDriver) RePush(message Message) error {
	message.Statue = string(StatusPending)
	message.Attempt++
	_,err := database.HawkDB().Table("jobs").
		Where("id",message.ID).
		Update(map[string]any{
			"attempt":message.Attempt,
			"statue":message.Statue,
			"available_at": time.Now(),
			"started_at": time.Time{},
		})

	return err
}

func (sql MySqlDriver) Pop(queue string) (*Message, error) {
    db := database.HawkDB()

    tx, err := db.Conn.Begin()
    if err != nil {
        return nil, err
    }
    defer tx.Rollback()

    var message Message

    err = tx.QueryRow(`
        SELECT id, job, queue, payload, attempt, statue, batch_id
        FROM jobs
        WHERE queue = ?
          AND statue = ?
          AND available_at <= NOW()
        ORDER BY available_at ASC, id ASC
        LIMIT 1
        FOR UPDATE SKIP LOCKED
    `, queue, StatusPending).Scan(
        &message.ID,
        &message.Job,
        &message.Queue,
        &message.Payload,
        &message.Attempt,
        &message.Statue,
		&message.BatchID,
    )

    if errors.Is(err, SQL.ErrNoRows) {
        return nil, nil
    }
    if err != nil {
        return nil, err
    }

    result, err := tx.Exec(`
        UPDATE jobs
        SET statue = ?
        WHERE id = ? AND statue = ?
    `, StatusProcessing, message.ID, StatusPending)
    if err != nil {
        return nil, err
    }

    affected, err := result.RowsAffected()
    if err != nil {
        return nil, err
    }
    if affected != 1 {
        return nil, fmt.Errorf("failed to claim job %s", message.ID)
    }

    if err := tx.Commit(); err != nil {
        return nil, err
    }

    message.Statue = string(StatusProcessing)
	message.StartedAt = time.Now()
    return &message, nil
}

func (sql MySqlDriver) Completed(message Message) error{
	message.Statue = string(StatusCompleted)

	err := database.HawkDB().Transaction(func(tx *database.Builder) error {
		_,err := tx.Table("jobs").
		Where("id",message.ID).
		Update(map[string]any{"statue":message.Statue})
		if err != nil{
			fmt.Println(err)
			return err
		}
		if message.BatchID != ""{
			var jobBatch JobBatch
			if message.Statue != string(StatusPending){
				if message.Statue == string(StatusCompleted){
					
					if _,err := tx.Table("job_batches").
					Where("id", message.BatchID).
					Increment("successful_jobs",1); 
					err != nil{
						fmt.Println(err)
						return err
					}
					err := tx.Table("job_batches").Where("id", message.BatchID).First(&jobBatch)
					if err != nil {
						fmt.Println(err)
						return err
					}
					is_live := sql.IsLive(jobBatch)
					if !is_live{
						sql.StopLive(message)
					}
				}
				if message.Statue == string(StatusDead){
					if _,err := tx.Table("job_batches").
						Where("id", message.BatchID).
						Increment("failed_jobs", 1); 
						err != nil{
							fmt.Println(err)
							return err
						}
					err := tx.Table("job_batches").Where("id", message.BatchID).First(&jobBatch)
					if err != nil {
						fmt.Println(err)
						return err
					}
					is_live := sql.IsLive(jobBatch)
					if !is_live{
						sql.StopLive(message)
					}
				}
			}
		}
		return err
	})
	if err != nil{
		return err
	}
	return nil
}
func (sql MySqlDriver) Dead(message Message) error{
	message.Statue = string(StatusDead)
	err := database.HawkDB().Transaction(func(tx *database.Builder) error {

	_,err := tx.
		Table("jobs").
		Where("id",message.ID).
		Update(map[string]any{"statue":message.Statue})
	if err != nil{
		fmt.Println(err)
		return err
	}
	if message.BatchID != ""{
		var jobBatch JobBatch
		if message.Statue != string(StatusPending){
			if message.Statue == string(StatusCompleted){
				
				err := tx.Table("job_batches").Where("id", message.BatchID).First(&jobBatch)
				if err != nil {
					fmt.Println(err)
					return err
				}
				jobBatch.SuccessfulJobs += 1
				if _,err := tx.Table("job_batches").
				Where("id", message.BatchID).
				Update(map[string]any{
					"successful_jobs":jobBatch.SuccessfulJobs,
				}); err != nil{
					fmt.Println(err)
					return err
				}
				is_live := sql.IsLive(jobBatch)
				if !is_live{
					sql.StopLive(message)
				}
			}
			if message.Statue == string(StatusDead){
				err := tx.Table("job_batches").Where("id", message.BatchID).First(&jobBatch)
				if err != nil {
					fmt.Println(err)
					return err
				}
				jobBatch.FailedJobs += 1
				if _,err := tx.Table("job_batches").
				Where("id", message.BatchID).
				Update(map[string]any{
					"failed_jobs":jobBatch.FailedJobs,
				}); err != nil{
					fmt.Println(err)
					return err
				}
				is_live := sql.IsLive(jobBatch)
				if !is_live{
					sql.StopLive(message)
				}
				
			}
		}
	}
	return err
	})
	return err
}
func (sql MySqlDriver) Delete(message Message, key string) error {

	return nil
}

func (sql MySqlDriver) GetJob(jobID, queue string) (Message, error) {
	var message Message
	err := database.HawkDB().Table("jobs").Where("id", jobID).First(&message)
	if err != nil{
		fmt.Println("sql error:",err)
		return Message{}, err
	}
	return message, err
}
func (sql MySqlDriver) GetJobs(page, limit int, status JobStatus, queue string) ([]Message, error) {
	var jobs []Message
	err := database.HawkDB().Table("jobs").Where("statue", status).Where("queue", queue).Offset(page * limit).Limit(limit).Get(&jobs)
	if err != nil{
		fmt.Println("sql error:",err)
		return []Message{}, err
	}
	return jobs, err
}

func (sql MySqlDriver) GetBatch(batchID string) (JobBatch, error) {
	var jobBatch JobBatch
	err := database.HawkDB().Table("job_batches").Where("id", batchID).First(&jobBatch)
	if err != nil{
		fmt.Println("sql error:",err)
		return JobBatch{}, err
	}
	return jobBatch, err
}
func (sql MySqlDriver) GetBatches() ([]JobBatch, error) {
	var jobBatches []JobBatch
	err := database.HawkDB().Table("job_batches").Get(&jobBatches)
	if err != nil{
		fmt.Println("sql error:",err)
		return []JobBatch{}, err
	}
	return jobBatches, err
}
func (sql MySqlDriver) GetActiveBatches() ([]JobBatch, error) {
	var jobBatches []JobBatch
	err := database.HawkDB().Table("job_batches").Where("is_live", true).Get(&jobBatches)
	if err != nil{
		fmt.Println("sql error:",err)
		return []JobBatch{}, err
	}
	return jobBatches, err
}
func (sql MySqlDriver) GetBatchJobs(batchID, queue string, page, limit int) ([]Message, error) {
	var jobs []Message
	err := database.HawkDB().Table("jobs").Where("batch_id", batchID).Get(&jobs)
	if err != nil{
		fmt.Println("sql error:",err)
		return []Message{}, err
	}
	return jobs, err
}

func (sql MySqlDriver) Monitoring(batchID string) (JobBatch, error) {
	var jobBatch JobBatch
	err := database.HawkDB().Table("job_batches").Where("id", batchID).First(&jobBatch)
	if err != nil{
		fmt.Println("sql error:",err)
		return JobBatch{}, err
	}
	return jobBatch, err
}

func setUpMySQLTable() error{
	_, err := database.HawkDB().Conn.Exec(`
        CREATE TABLE IF NOT EXISTS Jobs (
            id BIGINT AUTO_INCREMENT PRIMARY KEY,
            job VARCHAR(255) NOT NULL,
            queue VARCHAR(255) NOT NULL,
            statue ENUM("pending", "processing", "completed", "dead") NOT NULL,
			attempt BIGINT NOT NULL,
            payload JSON NOT NULL,
			batch_id VARCHAR(255) NULL,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			available_at TIMESTAMP on update CURRENT_TIMESTAMP NOT NULL,
			updated_at TIMESTAMP on update CURRENT_TIMESTAMP NOT NULL
        )
    `)
	if err := createBatchTable(); err != nil{
		fmt.Println(err)
		return err
	}
	return err
}

func (sql MySqlDriver) SaveBatch(numOfJob int, batchID, queueName string) error {

	_,err := database.HawkDB().Table("job_batches").
	Create(map[string]any{
		"id": batchID,
		"jobs_dispatched": numOfJob,
		"successful_jobs": 0,
		"failed_jobs":0,
		"is_live":true,
		"queue_name": queueName,
	})

	return err
}

func createBatchTable() error {
	_, err := database.HawkDB().Conn.Exec(`
	CREATE TABLE IF NOT EXISTS Job_batches (
		id VARCHAR(50) NOT NULL , 
		jobs_dispatched INT NOT NULL , 
		successful_jobs INT NOT NULL , 
		failed_jobs INT NOT NULL , 
		is_live BOOLEAN NOT NULL , 
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP , 
		updated_at TIMESTAMP on update CURRENT_TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP , 
		UNIQUE batchID (id)
	)
    `)
	return err
}

func (sql MySqlDriver) IsLive(jobBatch JobBatch) bool{
	jobDispatched := jobBatch.JobsDispatched
	processedJob := jobBatch.FailedJobs+jobBatch.SuccessfulJobs
	if processedJob < jobDispatched{
		return true
	}
	return false

}
func (sql MySqlDriver) StopLive(message Message)error{
	if _,err := database.HawkDB().Table("job_batches").
	Where("id", message.BatchID).
	Update(map[string]any{
		"is_live":"true",
	}); err != nil{
		fmt.Println(err)
		return err
	}
	return nil
}

func (sql MySqlDriver) Recovery() error{
	err := database.HawkDB().Transaction(func(tx *database.Builder) error {
		_,err := tx.Table("jobs").
		Where("statue", StatusProcessing).
		Update(map[string]any{
			"statue":StatusPending,
			"available_at": time.Now(),
			"started_at": time.Time{},
		})
		if err != nil{
			fmt.Println(err)
			return err
		}
		return err
	})


	return err
}
func (sql MySqlDriver) DeleteBatch(batchID string) error{
	err := database.HawkDB().Transaction(func(tx *database.Builder) error {
		count,err := tx.Table("job_batches").Where("id",batchID).Count()
		if err != nil{
			fmt.Println(err)
			return err
		}
		if count > 0 {
			tx.Table("job_batches").Where("id", batchID).ForceDelete()
			tx.Table("jobs").Where("batch_id",batchID).ForceDelete()
		}
		return err
	})
	return err
}
func (sql MySqlDriver) Clear() error{
	return nil
}

