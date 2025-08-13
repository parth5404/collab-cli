package domain

type Status string

const (
    Completed  Status = "Completed"
    InProgress Status = "InProgress"
    Pending    Status = "Pending"
)

type Project struct {
    ID          string
    Name        string
    Description string
    OwnerID     string     // Owner user ID
    AdminIDs    []string   // Admins of this project
    Status      Status
}
