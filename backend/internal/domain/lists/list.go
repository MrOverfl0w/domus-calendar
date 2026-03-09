package lists

type ChecklistTask struct {
	Title     string `bson:"title" json:"title"`
	Done      bool   `bson:"done" json:"done"`
	DueTime   string `bson:"dueTime,omitempty" json:"dueTime,omitempty"`
	Assignee  string `bson:"assignee,omitempty" json:"assignee,omitempty"`
	TimeOfDay string `bson:"timeOfDay,omitempty" json:"timeOfDay,omitempty"`
}

type List struct {
	ID              string          `bson:"id" json:"id"`
	Title           string          `bson:"title" json:"title"`
	AssignedMembers []string        `bson:"assignedMembers" json:"assignedMembers"`
	Tasks           []ChecklistTask `bson:"tasks" json:"tasks"`
}
