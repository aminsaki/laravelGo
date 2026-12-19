package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/tasks"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Post("tasks", tasks.Store)
	route.Get("tasks", tasks.Index)
	route.Delete("/tasks/{task}", tasks.Destroy)
	route.Get("/tasks/{task}", tasks.Show)
	route.Put("/tasks/{task}", tasks.Update)
}
