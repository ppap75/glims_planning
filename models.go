package main

import "time"

type Level string

type Employee struct {
	ID              int
	Name            string
	Role            string
	Office          string
	LastYearClients []string
	Skills          []string
	Vacations       []Vacation
	BookedUntil     time.Time
}

type Vacation struct {
	Start time.Time
	End   time.Time
}

type Engagement struct {
	ID             string
	Client         string
	Type           string
	Location       string
	Start          time.Time
	End            time.Time
	Priority       int
	ReqAuditors    int
	ReqSrAuditors  int
	ReqManagers    int
	RequiredSkills []string
}

type Assignment struct {
	Date         string `json:"date"`
	EmployeeName string `json:"employee_name"`
	EngagementID string `json:"engagement_id"`
	Client       string `json:"client"`
	Role         string `json:"role"`
}

type ScenarioOverride struct {
	EmployeeName string
	EngagementID string
}

// PlanResult maps "EngagementID:Role:Index" to "EmployeeName"
type PlanResult map[string]string

type Gap struct {
	EngagementID string `json:"engagement_id"`
	RoleMissing  string `json:"role_missing"`
	StartDate    string `json:"start_date"`
	Reason       string `json:"reason"`
}

type IdleStaff struct {
	EmployeeName string `json:"employee_name"`
	Role         string `json:"role"`
	Status       string `json:"status"`
}
