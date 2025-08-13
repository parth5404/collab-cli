package domain

type Role string

const (
    Admin  Role = "Admin"
    Member Role = "Member"
)

type User struct {
    ID    string
    Name  string
    Email string
    Role  Role
}
