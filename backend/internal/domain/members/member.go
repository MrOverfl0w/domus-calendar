package members

type Member struct {
	ID       string `bson:"id" json:"id"`
	Name     string `bson:"name" json:"name"`
	Birthday string `bson:"birthday" json:"birthday"`
	Color    string `bson:"color" json:"color"`
}
