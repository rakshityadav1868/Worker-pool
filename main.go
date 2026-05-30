package main

import "fmt"

type Job struct{
	Id int
}

func worker(workerId int, job chan Job){
	fmt.Println("Worker started")
	x:=<-job
	fmt.Println(x)

}
func main(){
	fmt.Println("worker pool")
	// creating buffered job channel
	job:= make(chan Job)
	for i:=0;i<=9;i++{
		go worker(i,job)
	}
	
}