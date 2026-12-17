package company

import (
	"fmt"
	"slices"
)

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

func (f FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("[Full-Time] ID: %d, Name: %s, Monthly Salary: %.2f", f.ID, f.Name, f.MonthlySalary)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (p PartTimeEmployee) GetDetails() string {
	total := p.HourlyRate * p.HoursWorked
	return fmt.Sprintf("[Part-Time] ID: %d, Name: %s, Rate: %.2f/h, Hours: %.1f (Total: %.2f)",
		p.ID, p.Name, p.HourlyRate, p.HoursWorked, total)
}

type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{
		employees: make(map[uint64]Employee),
	}
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	c.employees[id] = e
	return nil
}

func (c *Company) ListEmployees() {
	if len(c.employees) == 0 {
		fmt.Println("No employees in the company.")
		return
	}

	ids := make([]uint64, 0, len(c.employees))
	for id := range c.employees {
		ids = append(ids, id)
	}
	slices.Sort(ids)

	for _, id := range ids {
		fmt.Println(c.employees[id].GetDetails())
	}
}

func RunDemo() {
	comp := NewCompany()

	_ = comp.AddEmployee(101, FullTimeEmployee{
		ID:            101,
		Name:          "Alice Johnson",
		MonthlySalary: 4500.00,
	})
	_ = comp.AddEmployee(102, PartTimeEmployee{
		ID:          102,
		Name:        "Bob Smith",
		HourlyRate:  25.50,
		HoursWorked: 80,
	})
	_ = comp.AddEmployee(103, FullTimeEmployee{
		ID:            103,
		Name:          "Charlie Brown",
		MonthlySalary: 5200.00,
	})

	fmt.Println("\nCompany Employees")
	comp.ListEmployees()

	if err := comp.AddEmployee(101, FullTimeEmployee{ID: 101, Name: "Duplicate", MonthlySalary: 1000}); err != nil {
		fmt.Printf("Error: %v\n", err)
	}
}
