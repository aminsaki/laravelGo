package tasks

import (
	"app/models"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

type Task struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	UserID      int64  `json:"user_id"`
	Content     string `json:"content"`
	Status      string `json:"status"`
}

func bind[T any](r *web.Request) (T, error) {
	var v T
	err := r.BindInto(&v)
	return v, err
}

func Index(r *web.Request) *web.Response {
	tasks, err := model.Query[models.Task]().Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(tasks)
}

func Store(r *web.Request) *web.Response {
	input, err := bind[Task](r)
	if err != nil {
		return web.Fail(err)
	}
	task := models.Task{
		Title:       input.Title,
		Description: input.Description,
		UserID:      input.UserID,
		Content:     input.Content,
		Status:      "start",
	}
	if err := model.Create(r, &task); err != nil {
		return web.Fail(err)
	}
	return web.JSON(task)

}
func Update(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r, "task")

	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &task, db.Values{
		"status": task.Status,
	}); err != nil {
		return web.Fail(err)
	}
	return web.JSON(task)

}
func Show(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r, "task")

	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(task)
}

func Destroy(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r, "task")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &task); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"deleted": true})
}
