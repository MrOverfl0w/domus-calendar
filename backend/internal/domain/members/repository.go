package members

type Repository interface {
	Create(member *Member) error
	FindByID(id string) (*Member, error)
	FindAll() ([]*Member, error)
	Update(member *Member) error
	Delete(id string) error
}
