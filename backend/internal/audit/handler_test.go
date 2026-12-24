package audit

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"projectsphere/backend/ent"
	"projectsphere/backend/ent/auditlog"
)

func TestAuditListResponseIncludesActorNameAndHandlesMissingActor(t *testing.T) {
	items := []*ent.AuditLog{
		{
			ID:         uuid.New(),
			Action:     "project_created",
			EntityType: auditlog.EntityTypePROJECT,
			EntityID:   uuid.New(),
			Edges: ent.AuditLogEdges{
				ActorMembership: &ent.Membership{
					Edges: ent.MembershipEdges{
						User: &ent.User{Name: "Project Owner"},
					},
				},
			},
		},
		{
			ID:         uuid.New(),
			Action:     "legacy_event",
			EntityType: auditlog.EntityTypeTENANT,
			EntityID:   uuid.New(),
		},
	}

	response := auditListResponse(items, 2, 1, 20)
	if response.Logs[0].ActorName != "Project Owner" {
		t.Fatalf("actor name = %q, want Project Owner", response.Logs[0].ActorName)
	}
	if response.Logs[1].ActorName != "" {
		t.Fatalf("missing actor name = %q, want empty string", response.Logs[1].ActorName)
	}

	body, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("marshal audit response: %v", err)
	}
	var decoded struct {
		Logs []struct {
			ActorName string `json:"actor_name"`
		} `json:"logs"`
	}
	if err := json.Unmarshal(body, &decoded); err != nil {
		t.Fatalf("decode audit response: %v", err)
	}
	if len(decoded.Logs) != 2 || decoded.Logs[0].ActorName != "Project Owner" || decoded.Logs[1].ActorName != "" {
		t.Fatalf("API actor names = %+v, want Project Owner and an empty fallback", decoded.Logs)
	}
}
