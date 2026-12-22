package dto

import "testing"

func TestCreateProjectRequestValidatesDateOrderAndFormat(t *testing.T) {
	start := "2026-03-10"
	end := "2026-03-09"
	request := CreateProjectRequest{Name: "Migration", StartDate: &start, EndDate: &end}
	if err := request.Validate(); err == nil {
		t.Fatal("request with end date before start date was accepted")
	}

	end = "10/03/2026"
	if err := request.Validate(); err == nil {
		t.Fatal("request with a non-ISO date was accepted")
	}

	end = "2026-03-15"
	if err := request.Validate(); err != nil {
		t.Fatalf("valid project request was rejected: %v", err)
	}

	update := UpdateProjectRequest{
		Name: "Migration", Status: StatusPlanned, Priority: PriorityMedium,
		StartDate: &start, EndDate: &end,
	}
	earlierEnd := "2026-03-09"
	update.EndDate = &earlierEnd
	if err := update.Validate(); err == nil {
		t.Fatal("update with end date before start date was accepted")
	}

	update.EndDate = &start
	if err := update.Validate(); err != nil {
		t.Fatalf("update with matching start and end dates was rejected: %v", err)
	}
}

func TestProjectListQueryRejectsUnsupportedSortingAndPagination(t *testing.T) {
	query := ProjectListQuery{
		SortBy:    "tenant_id; DROP TABLE projects",
		SortOrder: "asc",
		Page:      1,
		PageSize:  DefaultPageSize,
	}
	if err := query.Validate(); err == nil {
		t.Fatal("unsupported sort field was accepted")
	}

	query.SortBy = "name"
	query.PageSize = MaxPageSize + 1
	if err := query.Validate(); err == nil {
		t.Fatal("unbounded page size was accepted")
	}
}

func TestProjectPriorityValidation(t *testing.T) {
	request := CreateProjectRequest{Name: "Migration", Priority: "IMMEDIATE"}
	if err := request.Validate(); err == nil {
		t.Fatal("unsupported project priority was accepted")
	}

	request.Priority = PriorityUrgent
	if err := request.Validate(); err != nil {
		t.Fatalf("supported project priority was rejected: %v", err)
	}

	query := ProjectListQuery{
		Priority:  PriorityHigh,
		SortBy:    "priority",
		SortOrder: "desc",
		Page:      1,
		PageSize:  DefaultPageSize,
	}
	if err := query.Validate(); err != nil {
		t.Fatalf("priority filtering and sorting were rejected: %v", err)
	}

	query.Priority = "IMMEDIATE"
	if err := query.Validate(); err == nil {
		t.Fatal("unsupported project priority filter was accepted")
	}
}
