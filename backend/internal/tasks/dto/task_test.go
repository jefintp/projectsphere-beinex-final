package dto

import (
	"testing"

	"github.com/google/uuid"
)

func TestCreateTaskValidatesRequiredProjectAndSupportedFields(t *testing.T) {
	request := CreateTaskRequest{ProjectID: uuid.New(), Title: "Plan rollout"}
	if err := request.Validate(); err != nil {
		t.Fatalf("valid task request rejected: %v", err)
	}
	request.ProjectID = uuid.Nil
	if err := request.Validate(); err == nil {
		t.Fatal("request without project_id was accepted")
	}

	request.ProjectID = uuid.New()
	request.Priority = "EXTREME"
	if err := request.Validate(); err == nil {
		t.Fatal("unsupported task priority was accepted")
	}
}

func TestTaskStatusAndDueDateValidation(t *testing.T) {
	if err := (UpdateTaskStatusRequest{Status: "DONE"}).Validate(); err == nil {
		t.Fatal("legacy status was accepted for a new status update")
	}
	if err := (UpdateTaskStatusRequest{Status: StatusReview}).Validate(); err != nil {
		t.Fatalf("REVIEW status rejected: %v", err)
	}

	date := "2026-07-14"
	if _, err := ParseDate(&date); err != nil {
		t.Fatalf("valid due date rejected: %v", err)
	}
	date = "14-07-2026"
	if _, err := ParseDate(&date); err == nil {
		t.Fatal("invalid due date format was accepted")
	}
}

func TestTaskListQueryRejectsUnsafeSortAndUnboundedPageSize(t *testing.T) {
	query := TaskListQuery{
		SortBy:    "title;drop table tasks",
		SortOrder: "asc",
		Page:      1,
		PageSize:  DefaultPageSize,
	}

	if err := query.Validate(); err == nil {
		t.Fatal("unsupported sort field was accepted")
	}
	query.SortBy = "title"
	query.PageSize = MaxPageSize + 1
	if err := query.Validate(); err == nil {
		t.Fatal("unbounded page size was accepted")
	}
}

func TestTaskListQueryValidatesInclusiveDueDateRange(t *testing.T) {
	dueAfter := "2026-07-01"
	dueBefore := "2026-07-31"
	query := TaskListQuery{
		DueAfter:  &dueAfter,
		DueBefore: &dueBefore,
		SortBy:    "due_date",
		SortOrder: "asc",
		Page:      1,
		PageSize:  DefaultPageSize,
	}
	if err := query.Validate(); err != nil {
		t.Fatalf("valid due-date range rejected: %v", err)
	}

	dueAfter = "2026-08-01"
	if err := query.Validate(); err == nil {
		t.Fatal("due-date range with lower bound after upper bound was accepted")
	}

	dueAfter = "not-a-date"
	if err := query.Validate(); err == nil {
		t.Fatal("invalid due-date filter format was accepted")
	}
}
