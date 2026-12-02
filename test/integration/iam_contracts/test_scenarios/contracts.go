package test_scenarios

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	applicationv1 "github.com/siti-nabila/api-contracts/pb/application/v1"
	auditv1 "github.com/siti-nabila/api-contracts/pb/audit/v1"
	authv1 "github.com/siti-nabila/api-contracts/pb/auth/v1"
	authorizationv1 "github.com/siti-nabila/api-contracts/pb/authorization/v1"
	permissionv1 "github.com/siti-nabila/api-contracts/pb/permission/v1"
	profilev1 "github.com/siti-nabila/api-contracts/pb/profile/v1"
	rolev1 "github.com/siti-nabila/api-contracts/pb/role/v1"
	sessionv1 "github.com/siti-nabila/api-contracts/pb/session/v1"
	userv1 "github.com/siti-nabila/api-contracts/pb/user/v1"
	"github.com/siti-nabila/rest-orc/test/shared/fixtures"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
	"google.golang.org/grpc"
)

func All() []testutils.Scenario {
	return []testutils.Scenario{
		{Name: "all forty inert examples preserve HTTP paths and domain response shapes", Run: documentedExamples},
		{Name: "all pinned business RPCs have a REST disposition", Run: rpcCoverage},
		{Name: "documented operation matrix matches explicit consumer inventory", Run: documentedInventory},
		{Name: "consumer document links and inert JSON examples are valid", Run: documentReferences},
	}
}

func root() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Clean(filepath.Join(filepath.Dir(file), "../../../.."))
}
func read(t *testing.T, path string) string {
	t.Helper()
	b, e := os.ReadFile(filepath.Join(root(), path))
	if e != nil {
		t.Fatal(e)
	}
	return string(b)
}

func rpcCoverage(t *testing.T) {
	services := []grpc.ServiceDesc{userv1.UserService_ServiceDesc, authv1.AuthService_ServiceDesc, sessionv1.SessionService_ServiceDesc, rolev1.RoleService_ServiceDesc, applicationv1.ApplicationService_ServiceDesc, permissionv1.PermissionService_ServiceDesc, profilev1.ProfileService_ServiceDesc, authorizationv1.AuthorizationService_ServiceDesc, auditv1.AuditService_ServiceDesc}
	declared := map[string]bool{}
	for _, s := range services {
		for _, m := range s.Methods {
			declared["/"+s.ServiceName+"/"+m.MethodName] = true
		}
	}
	if len(declared) != 37 {
		t.Fatalf("pinned RPC inventory changed: %d", len(declared))
	}
	delete(declared, userv1.UserService_TesRPC_FullMethodName) // Diagnostic; deliberately not a public API.
	seen := map[string]bool{}
	ids := map[string]bool{}
	paths := map[string]bool{}
	kinds := map[string]int{}
	ops := fixtures.IAMOperations()
	for _, op := range ops {
		if ids[op.ID] || paths[op.Method+" "+op.Path] {
			t.Fatal("duplicate operation", op.ID)
		}
		ids[op.ID] = true
		paths[op.Method+" "+op.Path] = true
		kinds[op.Kind]++
		if op.RPC != "-" {
			if !declared[op.RPC] {
				t.Fatal("undeclared or excluded RPC", op.ID)
			}
			seen[op.RPC] = true
		}
	}
	if len(ops) != 40 || len(seen) != 36 || kinds["business"] != 36 || kinds["derived"] != 3 || kinds["local"] != 1 {
		t.Fatal("operation classifications changed", len(ops), len(seen), kinds)
	}
	for method := range declared {
		if !seen[method] {
			t.Error("unmapped pinned business RPC", method)
		}
	}
}

func documentedInventory(t *testing.T) {
	doc := read(t, "docs/iam-rest-api.md")
	rows := map[string]string{}
	for _, line := range strings.Split(doc, "\n") {
		if !strings.HasPrefix(line, "| ") {
			continue
		}
		cells := strings.Split(line, " | ")
		if len(cells) != 5 || !strings.HasPrefix(cells[2], "/api/v1/") {
			continue
		}
		id := strings.TrimPrefix(cells[0], "| ")
		if _, exists := rows[id]; exists {
			t.Fatal("duplicate documented operation", id)
		}
		rows[id] = line
	}
	for _, op := range fixtures.IAMOperations() {
		want := "| " + strings.Join([]string{op.ID, op.Method, op.Path, op.RPC, op.Kind}, " | ") + " |"
		if rows[op.ID] != want {
			t.Error("documented inventory differs", op.ID)
		}
		delete(rows, op.ID)
		for _, ref := range []string{op.Spec, op.Source, op.Scenario} {
			read(t, ref)
			if !strings.Contains(doc, "(../"+ref+")") {
				t.Error("missing contract reference", op.ID, ref)
			}
		}
	}
	if len(rows) != 0 {
		t.Fatal("undisposed documented routes", rows)
	}
}

func documentReferences(t *testing.T) {
	links := regexp.MustCompile(`\]\(([^)]+)\)`)
	blocks := regexp.MustCompile("(?s)```json\\n(.*?)\\n```")
	for _, name := range []string{"iam-rest-api.md", "iam-rest-readiness.md", "iam-rest-evidence.md"} {
		path := "docs/" + name
		doc := read(t, path)
		for _, match := range links.FindAllStringSubmatch(doc, -1) {
			target := strings.SplitN(match[1], "#", 2)[0]
			if target == "" || strings.Contains(target, "://") {
				continue
			}
			if _, e := os.Stat(filepath.Join(root(), "docs", target)); e != nil {
				t.Error(path, "broken link", target)
			}
		}
		for _, match := range blocks.FindAllStringSubmatch(doc, -1) {
			if !json.Valid([]byte(match[1])) {
				t.Error(path, "invalid inert JSON example")
			}
		}
	}
}
