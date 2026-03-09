package tasks

type Repository interface {
	Create(task *Task) error
	FindByID(id string) (*Task, error)
	FindAll() ([]*Task, error)
	Update(task *Task) error
	Delete(id string) error
}
