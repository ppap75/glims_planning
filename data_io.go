package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

func LoadData(path string) ([]Employee, []Engagement, error) {
	f, err := excelize.OpenFile(path)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()

	// Load Staff and attach Vacations
	employees := parseStaffAndVacations(f)
	engagements := parseEngagements(f)

	return employees, engagements, nil
}

func parseStaffAndVacations(f *excelize.File) []Employee {
	rows, _ := f.GetRows("Staff")
	vacRows, _ := f.GetRows("Vacations")
	var emps []Employee

	for i, r := range rows {
		if i == 0 {
			continue
		}
		id, _ := strconv.Atoi(r[0])
		e := Employee{
			ID: id, Name: r[1], Role: r[2], Office: r[3],
			LastYearClients: strings.Split(r[4], ", "),
			Skills:          strings.Split(r[5], ", "),
		}
		// Match vacations by ID
		for _, v := range vacRows {
			vID, _ := strconv.Atoi(v[0])
			if vID == id {
				start, _ := time.Parse("2006-01-02", v[2])
				end, _ := time.Parse("2006-01-02", v[3])
				e.Vacations = append(e.Vacations, Vacation{Start: start, End: end})
			}
		}
		emps = append(emps, e)
	}
	return emps
}

func parseEngagements(f *excelize.File) []Engagement {
	rows, _ := f.GetRows("Engagements")
	var engs []Engagement
	for i, r := range rows {
		// Index 11 is Priority, so row must have at least 12 columns
		if i == 0 || len(r) < 12 {
			continue
		}

		// Correct Indices based on Excel inspection:
		// Index 4: Start Date ("2025-03-24")
		// Index 5: End Date ("2025-04-28")
		start, err := time.Parse("2006-01-02", r[4])
		if err != nil {
			fmt.Printf("Skip %s: Start Date Error at Index 4: %v\n", r[0], err)
			continue
		}

		end, err := time.Parse("2006-01-02", r[5])
		if err != nil {
			fmt.Printf("Skip %s: End Date Error at Index 5: %v\n", r[0], err)
			continue
		}

		ra, _ := strconv.Atoi(r[7]) // Req Auditors
		rs, _ := strconv.Atoi(r[8]) // Req Sr Auditors
		rm, _ := strconv.Atoi(r[9]) // Req Managers

		prio := 1
		if r[11] == "High" {
			prio = 3
		} else if r[11] == "Medium" {
			prio = 2
		}

		engs = append(engs, Engagement{
			ID:             r[0],
			Client:         r[1],
			Type:           r[2],
			Location:       r[3],
			Start:          start,
			End:            end,
			Priority:       prio,
			ReqAuditors:    ra,
			ReqSrAuditors:  rs,
			ReqManagers:    rm,
			RequiredSkills: strings.Split(r[10], ", "),
		})
	}
	return engs
}
func ExportResults(data []Assignment, filename string) {
	f := excelize.NewFile()
	sw, _ := f.NewStreamWriter("Sheet1")
	sw.SetRow("A1", []interface{}{"Date", "Staff", "Engagement", "Client", "Role"})
	for i, d := range data {
		sw.SetRow(fmt.Sprintf("A%d", i+2), []interface{}{d.Date, d.EmployeeName, d.EngagementID, d.Client, d.Role})
	}
	sw.Flush()
	f.SaveAs(filename)
}

// ExportComparison saves both plans into two different sheets in one file
func ExportComparison(base []Assignment, scenario []Assignment, path string) error {
	f := excelize.NewFile()

	// Create/Update Base Plan Sheet
	f.SetSheetName("Sheet1", "Base Plan")
	if err := writeToSheet(f, "Base Plan", base); err != nil {
		return err
	}

	// Create Updated Plan Sheet
	f.NewSheet("Updated Plan")
	if err := writeToSheet(f, "Updated Plan", scenario); err != nil {
		return err
	}

	return f.SaveAs(path)
}

// writeToSheet is the helper function that was missing
func writeToSheet(f *excelize.File, sheetName string, data []Assignment) error {
	// Set Headers
	headers := []string{"Date", "Staff", "Engagement", "Client", "Role"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheetName, cell, h)
	}

	// Set Data
	for i, d := range data {
		row := i + 2
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), d.Date)
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), d.EmployeeName)
		f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), d.EngagementID)
		f.SetCellValue(sheetName, fmt.Sprintf("D%d", row), d.Client)
		f.SetCellValue(sheetName, fmt.Sprintf("E%d", row), d.Role)
	}
	return nil
}

func ExportFullReport(
	baseDaily []Assignment, baseGaps []Gap, baseIdle []IdleStaff,
	scenDaily []Assignment, scenGaps []Gap, scenIdle []IdleStaff,
	path string,
) error {
	f := excelize.NewFile()

	// Base Plan Data
	f.SetSheetName("Sheet1", "Base Plan")
	writeDailySheet(f, "Base Plan", baseDaily)
	f.NewSheet("Base Gaps")
	writeGapSheet(f, "Base Gaps", baseGaps)
	f.NewSheet("Base Idle Staff")
	writeIdleSheet(f, "Base Idle Staff", baseIdle)

	// Updated Plan Data
	f.NewSheet("Updated Plan")
	writeDailySheet(f, "Updated Plan", scenDaily)
	f.NewSheet("Updated Gaps")
	writeGapSheet(f, "Updated Gaps", scenGaps)
	f.NewSheet("Updated Idle Staff")
	writeIdleSheet(f, "Updated Idle Staff", scenIdle)

	return f.SaveAs(path)
}

// --- Helper Functions to Write Data ---

func writeDailySheet(f *excelize.File, sheet string, data []Assignment) {
	headers := []string{"Date", "Staff", "Engagement", "Client", "Role"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, h)
	}
	for i, d := range data {
		row := i + 2
		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), d.Date)
		f.SetCellValue(sheet, fmt.Sprintf("B%d", row), d.EmployeeName)
		f.SetCellValue(sheet, fmt.Sprintf("C%d", row), d.EngagementID)
		f.SetCellValue(sheet, fmt.Sprintf("D%d", row), d.Client)
		f.SetCellValue(sheet, fmt.Sprintf("E%d", row), d.Role)
	}
}

func writeGapSheet(f *excelize.File, sheet string, data []Gap) {
	headers := []string{"Engagement ID", "Role Missing", "Start Date", "Reason"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, h)
	}
	for i, g := range data {
		row := i + 2
		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), g.EngagementID)
		f.SetCellValue(sheet, fmt.Sprintf("B%d", row), g.RoleMissing)
		f.SetCellValue(sheet, fmt.Sprintf("C%d", row), g.StartDate)
		f.SetCellValue(sheet, fmt.Sprintf("D%d", row), g.Reason)
	}
}

func writeIdleSheet(f *excelize.File, sheet string, data []IdleStaff) {
	headers := []string{"Employee Name", "Role", "Status"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, h)
	}
	for i, s := range data {
		row := i + 2
		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), s.EmployeeName)
		f.SetCellValue(sheet, fmt.Sprintf("B%d", row), s.Role)
		f.SetCellValue(sheet, fmt.Sprintf("C%d", row), s.Status)
	}
}
