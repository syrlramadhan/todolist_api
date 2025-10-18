package main

import (
	"fmt"
	"net/http"

	"github.com/julienschmidt/httprouter"
	"github.com/syrlramadhan/todolist_api/config"
	"github.com/syrlramadhan/todolist_api/controllers"
	"github.com/syrlramadhan/todolist_api/repositories"
	"github.com/syrlramadhan/todolist_api/services"
)

func main() {
	db, err := config.ConnectToDatabase()
	if err != nil {
		fmt.Println("error saat koneksi ke database:", err)
		return
	}
	defer db.Close()

	router := httprouter.New()

	todolistRepo := repositories.NewTodoListRepository()
	todolistService := services.NewTodoListService(todolistRepo, db)
	todolistController := controllers.NewTodoListController(todolistService)

	// TodoList endpoints
	router.POST("/api/todolist", todolistController.Create)
	router.GET("/api/todolist", todolistController.GetAll)
	router.GET("/api/todolist/:id", todolistController.GetById)
	router.PUT("/api/todolist/:id", todolistController.Update)
	router.DELETE("/api/todolist/:id", todolistController.Delete)

	port := "8080"

	server := http.Server{
		Addr:    ":" + port,
		Handler: router,
	}

	errServer := server.ListenAndServe()
	if errServer != nil {
		fmt.Printf("error saat memulai server: %v\n", errServer)
		return
	}

	fmt.Println("api berjalan di port:" + port)
}
