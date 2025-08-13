package domain

type Task struct {
    ID          string
    Title       string    // Name renamed to Title for clarity
    Description string
    ProjectID   string    // Associated project
    OwnerID     string    // Creator of the task
    AssigneeID  string    // Assigned user
    Status      Status
}
