package main

import (
	"fmt"
	"strings"
	"time"
)

const (
	ScoreRetention = 500
	ScoreLocation  = 50
	ScoreSkill     = 200
)

func RunPlanner(employees []Employee, engagements []Engagement, overrides []ScenarioOverride) (PlanResult, []Assignment, []Gap) {
	plan := make(PlanResult)
	var dailyAssignments []Assignment
	var gaps []Gap

	// 1. Process Overrides (Manual Assignments)
	for _, ov := range overrides {
		for i := range employees {
			if employees[i].Name == ov.EmployeeName {
				for _, eng := range engagements {
					if eng.ID == ov.EngagementID {
						// Logic: assume override fills the first available slot for their role
						key := fmt.Sprintf("%s:%s:Manual", eng.ID, employees[i].Role)
						plan[key] = employees[i].Name
						employees[i].BookedUntil = eng.End
						dailyAssignments = append(dailyAssignments, expandToDaily(eng, employees[i].Name, employees[i].Role)...)
					}
				}
			}
		}
	}

	// 2. Automated Greedy Allocation
	roleOrder := []string{"Manager", "Sr Auditor", "Auditor"}
	for _, eng := range engagements {
		for _, role := range roleOrder {
			count := getReqCount(eng, role)
			for slot := 0; slot < count; slot++ {
				key := fmt.Sprintf("%s:%s:%d", eng.ID, role, slot)
				if _, exists := plan[key]; exists {
					continue
				}

				bestIdx := -1
				highScore := -1

				for j := range employees {
					score := calculateScore(&employees[j], eng, role)
					if score > highScore {
						highScore = score
						bestIdx = j
					}
				}

				if bestIdx != -1 && highScore >= 0 {
					employees[bestIdx].BookedUntil = eng.End
					plan[key] = employees[bestIdx].Name
					dailyAssignments = append(dailyAssignments, expandToDaily(eng, employees[bestIdx].Name, role)...)
				} else {
					// RECORD THE GAP
					gaps = append(gaps, Gap{
						EngagementID: eng.ID,
						RoleMissing:  role,
						StartDate:    eng.Start.Format("2006-01-02"),
						Reason:       "No available staff matching role/skills/dates",
					})
				}
			}
		}
	}
	return plan, dailyAssignments, gaps
}

func calculateScore(emp *Employee, eng Engagement, targetRole string) int {
	if emp.Role != targetRole || emp.BookedUntil.After(eng.Start) {
		return -1
	}
	// Vacation Conflict Check
	for _, v := range emp.Vacations {
		if eng.Start.Before(v.End) && eng.End.After(v.Start) {
			return -1 // Hard conflict
		}
	}

	score := 0
	// Retention
	for _, c := range emp.LastYearClients {
		if c == eng.Client {
			score += ScoreRetention
		}
	}
	// Office
	if emp.Office == eng.Location {
		score += ScoreLocation
	}
	// Skills
	for _, req := range eng.RequiredSkills {
		for _, has := range emp.Skills {
			if strings.TrimSpace(req) == strings.TrimSpace(has) {
				score += ScoreSkill
			}
		}
	}
	return score
}

func getReqCount(eng Engagement, role string) int {
	switch role {
	case "Manager":
		return eng.ReqManagers
	case "Sr Auditor":
		return eng.ReqSrAuditors
	case "Auditor":
		return eng.ReqAuditors
	default:
		return 0
	}
}

func expandToDaily(eng Engagement, name, role string) []Assignment {
	var days []Assignment
	for d := eng.Start; !d.After(eng.End); d = d.AddDate(0, 0, 1) {
		if d.Weekday() == time.Saturday || d.Weekday() == time.Sunday {
			continue
		}
		days = append(days, Assignment{
			Date: d.Format("2006-01-02"), EmployeeName: name,
			EngagementID: eng.ID, Client: eng.Client, Role: role,
		})
	}
	return days
}
