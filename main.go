package main

import (
	"encoding/json"
	"fmt"
	"sort"
)

func main() {
	filePath := "TestData.xlsx"

	// --- 1. BASE PLAN RUN ---
	empsBase, engsBase, err := LoadData(filePath)
	if err != nil {
		fmt.Printf("Error loading base data: %v\n", err)
		return
	}
	sortEngagements(engsBase)

	// Capture all 3 returns: plan, daily assignments, and gaps
	_, baseDaily, baseGaps := RunPlanner(empsBase, engsBase, nil)

	// Identify Base Idle Staff
	var baseIdle []IdleStaff
	for _, emp := range empsBase {
		if emp.BookedUntil.IsZero() {
			baseIdle = append(baseIdle, IdleStaff{
				EmployeeName: emp.Name,
				Role:         emp.Role,
				Status:       "Unassigned",
			})
		}
	}

	// --- 2. SCENARIO RUN (Manual Override) ---
	empsScenario, engsScenario, err := LoadData(filePath)
	if err != nil {
		fmt.Printf("Error loading scenario data: %v\n", err)
		return
	}
	sortEngagements(engsScenario)

	overrides := []ScenarioOverride{
		{EmployeeName: "Auditor_2", EngagementID: "Audit_Shell_FY25_002"},
	}

	// Capture all 3 returns for the scenario
	scenarioPlan, scenarioDaily, scenarioGaps := RunPlanner(empsScenario, engsScenario, overrides)

	// Identify Scenario Idle Staff
	var scenarioIdle []IdleStaff
	for _, emp := range empsScenario {
		if emp.BookedUntil.IsZero() {
			scenarioIdle = append(scenarioIdle, IdleStaff{
				EmployeeName: emp.Name,
				Role:         emp.Role,
				Status:       "Unassigned",
			})
		}
	}

	// --- 3. REPORTING & EXPORT ---

	// Re-run the base plan logic for comparison (optional, but good for the CLI report)
	basePlan, _, _ := RunPlanner(empsBase, engsBase, nil)

	fmt.Println("\n--- RIPPLE EFFECT ANALYSIS ---")
	diffCount := 0
	//for key, scName := range scenarioPlan {
	//	if baseName, exists := basePlan[key]; !exists || baseName != scName {
	//		fmt.Printf("[CHANGE] %s: %s -> %s\n", key, baseName, scName)
	//		diffCount++
	//	}
	//}

	for key, scName := range scenarioPlan {
		baseName := basePlan[key]
		// Only report if they are different AND the base plan wasn't just empty
		if baseName != scName && baseName != "" {
			fmt.Printf("[CHANGE] %s: %s -> %s\n", key, baseName, scName)
			diffCount++
		}
	}

	// The big export call - all variables now defined!
	// Use = instead of := if 'err' was already declared at the top
	err = ExportFullReport(
		baseDaily, baseGaps, baseIdle,
		scenarioDaily, scenarioGaps, scenarioIdle,
		"Comprehensive_Audit_Planning_Report.xlsx",
	)

	if err != nil {
		fmt.Printf("\nExport failed: %v\n", err)
	} else {
		fmt.Println("\nSuccess: Comprehensive_Audit_Planning_Report.xlsx generated.")
		fmt.Printf("Gaps found in Updated Plan: %d\n", len(scenarioGaps))
	}

	// JSON Preview
	jsonOut, _ := json.MarshalIndent(scenarioDaily, "", "  ")
	if len(jsonOut) > 500 {
		fmt.Println("\nJSON Preview:", string(jsonOut[:500]), "...")
	}
}

func sortEngagements(engs []Engagement) {
	sort.Slice(engs, func(i, j int) bool {
		// 1. Priority (High > Medium > Low)
		if engs[i].Priority != engs[j].Priority {
			return engs[i].Priority > engs[j].Priority
		}

		// 2. Date (Earliest first)
		if !engs[i].Start.Equal(engs[j].Start) {
			return engs[i].Start.Before(engs[j].Start)
		}

		// 3. Client Name (Alphabetical A-Z)
		return engs[i].Client < engs[j].Client
	})
}
