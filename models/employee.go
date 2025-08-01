package models

type Client struct {
    ID   int    `json:"id"`
    Name string `json:"name"`
}

type Department struct {
    ID   int    `json:"id"`
    Name string `json:"name"`
}

type Position struct {
    ID   int    `json:"id"`
    Name string `json:"name"`
}

type Employee struct {
    ID          int    `json:"id"`
    Name        string `json:"name"`
    Age         int    `json:"age"`
    DepartmentID int   `json:"department_id"`
    PositionID   int   `json:"position_id"`
    ClientID     int   `json:"client_id"`
}

type Project struct {
    ID       int    `json:"id"`
    Name     string `json:"name"`
    ClientID int    `json:"client_id"`
}

type EmployeeProject struct {
    EmployeeID int `json:"employee_id"`
    ProjectID  int `json:"project_id"`
}
package models
