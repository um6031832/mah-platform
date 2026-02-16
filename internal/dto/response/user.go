package response

import "time"

type User struct {
    ID        int64     `json:"id"`
    Username  string    `json:"username"`
    Email     string    `json:"email"`
    FullName  string    `json:"full_name,omitempty"`
    Role      string    `json:"role"`
    Age       int8      `json:"age,omitempty"`
    Class     int8      `json:"class,omitempty"`
    CreatedAt time.Time `json:"created_at"`
}