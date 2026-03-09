package tasks

type Task struct {
	ID               string `bson:"id" json:"id"`
	Title            string `bson:"title" json:"title"`
	Image            string `bson:"image" json:"image"`
	TimeOfDay        string `bson:"timeOfDay" json:"timeOfDay"`
	DueTime          string `bson:"dueTime,omitempty" json:"dueTime,omitempty"`
	AssignedMemberID string `bson:"assignedMemberId" json:"assignedMemberId"`
	Recurrence       string `bson:"recurrence" json:"recurrence"`
	Completed        bool   `bson:"completed" json:"completed"`
}
