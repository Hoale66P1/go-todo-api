package main

import (
	"fmt"
	"go-todo-api/handlers"
	"net/http"
)

func main() {
	// Gọi hàm Router từ package handlers
	http.HandleFunc("/tasks/", handlers.TasksRouter)

	fmt.Println("Server đang chạy tại: http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
