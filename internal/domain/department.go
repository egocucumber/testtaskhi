package domain

import "time"

type Department struct {
	ID        int        `json:"id" gorm:"primaryKey"`
	Name      string     `json:"name"`
	ParentID  *int       `json:"parent_id"`
	CreatedAt time.Time  `json:"created_at"`
}

type DepartmentNode struct {
	Department
	Employees []Employee       `json:"employees,omitempty"`
	Children  []DepartmentNode `json:"children,omitempty"`
}

type CreateDepartmentRequest struct {
	Name     string `json:"name"`
	ParentID *int   `json:"parent_id"`
}

type UpdateDepartmentRequest struct {
	Name     *string `json:"name"`
	ParentID *int    `json:"parent_id"`
	ClearParent bool `json:"-"`
}

type DeleteDepartmentRequest struct {
	Mode                   string
	ReassignToDepartmentID *int
}
