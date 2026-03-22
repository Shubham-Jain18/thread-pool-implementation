package main

import (
	"fmt"
	"sync"
	"time"
)


type job func()


type pool struct{
	workerQueue chan job
	wg sync.WaitGroup

}


func newPool(workerCount int) *pool{
	p := &pool{
		workerQueue: make(chan job, workerCount),
	}

	p.wg.Add(workerCount)

	for i:=0; i<workerCount;i++ {
		go func(){
			defer p.wg.Done()
			for job := range p.workerQueue {
				job()
			}
		}()
	}

	return p

}

func (p *pool) addJob(job job){
	p.workerQueue<-job
}

func (p *pool) wait(){
	close(p.workerQueue)
	p.wg.Wait()
}




func main(){
	p := newPool(5)


	for i:=0;i<30;i++ {
		job := func(){
			time.Sleep(3*time.Second)
			fmt.Println("Time: ",time.Now().Format("15:04:05")," Job completed")
		}

		p.addJob(job)
	}

	p.wait()
}