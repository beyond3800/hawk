# Queue System


Hawk Queue System 

The hawk queue system is use to register job to the queue system using the the provider 
driver in the background allowing fast and smooth running for hawk app, for now hawk supports redis and MYSQL 

what is a Job ?
Job is a declared to do a certain function with some the neccessary and required method

So how do you declare a job

* The easy way by running 

Use the Hawk CLI to generate a job:
```bash 
    hawk make job
```
* The hard way declaring it yourself
By creating the neccessary method the job needs 

The job structure 

A Struct that has this three method
* Struct
* Handle
* Name
* Queue

Example of a Job 

```go

    package Jobs

    import (
        "fmt"

        "github.com/beyond3800/hawk/queue"
    )

    type SendEmail struct {
        UserID int64 `json:"user_id"`
    }

    func (data SendEmail) Handle() error {
        fmt.Printf("sending messeage to user %v", data.UserID)
        return nil
    }
    func (data SendEmail) Name() string {
        return "send_email"
    }

    func (data SendEmail) Queue() string {
        // you can name your queue
        return "emails"
    }

    func init() {
        queue.Register(&SendEmail{})
    }
```

SendEmail takes the details of what you're sending and it is used to create a payload 
it is a most it takes Handle, Name and Queue as a method, without any of the three you get an error

* Handle
This method is what get called any time the queue job is been processed which runs the 
logic you have written, has this example implies handle has the logic use in sending mail to user 

* Name 
This method is use in saving the job so that the queue can access the register job and call it handle 

* Queue
This method is use to save the  of each queue in the queue storage you choose

How to save job in queue driver storage 

```go
    # This is use for jobs you don't have interest in tracking or single job
    err := queue.Dispatch(context.Background(), Jobs.SendEmail{
		UserID: "the id",
    })

    # use for group jobs or jobs you want to keep track of  
    batchID, err := queue.DispatchByBatch(func(b *queue.Batch) error {
        for _, user := range users {
            b.Add(Jobs.GenerateInvoice{
                UserID: user.ID,
            })
        }
        return nil
    })
```
Dispatch saves the job in the queue for worker to consume it 

queue cli 

```bash
hawk make job       # use to make job file
hawk queue check    # use to check registered queues
hawk queue jobs     # use to check registered jobs
hawk queue work     # use to run all the registered jobs