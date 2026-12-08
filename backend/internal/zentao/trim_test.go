package zentao

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestTrimBugDropsSensitiveAndUnknown(t *testing.T) {
	raw := map[string]any{
		"id":           "2001",
		"title":        "登录页报错",
		"password":     "hash",
		"steps":        "<p>复现</p>",
		"unknownField": "x",
		"severity":     "3",
		"pri":          float64(2),
		"assignedTo":   "dev1",
	}
	bug := TrimBug(raw)
	if bug.ID != 2001 || bug.Severity != 3 || bug.Pri != 2 || bug.AssignedTo != "dev1" {
		t.Fatalf("%+v", bug)
	}
	encoded, _ := json.Marshal(bug)
	if strings.Contains(string(encoded), "hash") || strings.Contains(string(encoded), "unknownField") {
		t.Fatalf("leaked: %s", encoded)
	}
}

func TestTrimBugsSkipsZeroIDs(t *testing.T) {
	bugs := TrimBugs([]map[string]any{{"id": "0"}, {"id": "7", "title": "t"}})
	if len(bugs) != 1 || bugs[0].ID != 7 {
		t.Fatalf("%+v", bugs)
	}
}

func TestParsePager(t *testing.T) {
	pager := ParsePager(json.RawMessage(`{"recTotal":355,"recPerPage":100,"pageTotal":4,"pageID":2}`))
	if pager.RecTotal != 355 || pager.RecPerPage != 100 || pager.PageID != 2 {
		t.Fatalf("%+v", pager)
	}
}

func TestBuildModules(t *testing.T) {
	modules := BuildModules(map[string]string{
		"6004": "/示例产品线",
		"6002": "/示例产品线/示例系统",
		"6003": "/示例产品线/示例系统/示例专区",
	})
	if len(modules) != 3 {
		t.Fatalf("%+v", modules)
	}
	byID := map[int]Module{}
	for _, module := range modules {
		byID[module.ID] = module
	}
	if byID[6003].Name != "示例专区" || byID[6003].Parent != 6002 {
		t.Fatalf("%+v", byID[6003])
	}
	if byID[6004].Parent != 0 {
		t.Fatalf("%+v", byID[6004])
	}
}

func TestTrimTasksSortsByIDDesc(t *testing.T) {
	tasks := TrimTasks(map[string]map[string]any{
		"3000": {"id": "3000", "name": "b"},
		"3001": {"id": "3001", "name": "a"},
	})
	if len(tasks) != 2 || tasks[0].ID != 3001 {
		t.Fatalf("%+v", tasks)
	}
}

func TestTrimBugListDropsDetailFields(t *testing.T) {
	raw := map[string]any{"id": "9", "title": "t", "steps": "<p>x</p>", "os": "mac", "browser": "chrome"}
	list := TrimBugList(raw)
	if list.Steps != "" || list.OS != "" || list.Browser != "" {
		t.Fatalf("detail fields leaked: %+v", list)
	}
	detail := TrimBug(raw)
	if detail.Steps == "" || detail.OS != "mac" {
		t.Fatalf("detail lost fields: %+v", detail)
	}
}

func TestStorePutStopsPreviousSession(t *testing.T) {
	store := NewStore()
	first := &Session{}
	first.StartKeepAlive(time.Hour)
	store.Put("c1", first)
	store.Put("c1", &Session{})
	select {
	case <-first.stop:
	default:
		t.Fatal("previous keep-alive still running")
	}
}

func TestPagerAcceptsStrings(t *testing.T) {
	var payload struct {
		Pager Pager `json:"pager"`
	}
	if err := json.Unmarshal([]byte(`{"pager":{"recTotal":"26","recPerPage":"10","pageTotal":"3","pageID":"2"}}`), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Pager.RecTotal != 26 || payload.Pager.RecPerPage != 10 || payload.Pager.PageID != 2 {
		t.Fatalf("%+v", payload.Pager)
	}
}

func TestTrimTaskDecodesEntities(t *testing.T) {
	task := TrimTask(map[string]any{"id": "1", "name": "A&amp;B", "projectName": "P&amp;Q"})
	if task.Name != "A&B" || task.ProjectName != "P&Q" {
		t.Fatalf("%+v", task)
	}
}

func TestAsMapListAcceptsBothShapes(t *testing.T) {
	array := asMapList(json.RawMessage(`[{"id":"2"},{"id":"1"}]`))
	if len(array) != 2 {
		t.Fatalf("array: %+v", array)
	}
	object := asMapList(json.RawMessage(`{"7":{"name":"a"},"8":{"id":"8"}}`))
	if len(object) != 2 {
		t.Fatalf("object: %+v", object)
	}
	for _, item := range object {
		if item["id"] == nil || item["id"] == "" {
			t.Fatalf("id not backfilled: %+v", item)
		}
	}
	if asMapList(json.RawMessage(`null`)) != nil {
		t.Fatal("null should be empty")
	}
}
