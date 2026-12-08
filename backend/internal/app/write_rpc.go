package app

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	dbxpluginsdk "github.com/t8y2/dbx/plugins/sdk/go/dbx-plugin-sdk"

	"github.com/JianFeiGan/dbx-plugin-zentao/backend/internal/zentao"
)

func forbidden(message string) *dbxpluginsdk.PluginError {
	return dbxpluginsdk.NewError(-32000, "forbidden: "+message)
}

func requiredID(values map[string]any, key string) (int, *dbxpluginsdk.PluginError) {
	id := intValue(values[key])
	if id <= 0 {
		return 0, invalidParams(key + " 必须是正整数")
	}
	return id, nil
}

func (h *Handler) writeRPC(method string, params json.RawMessage) (any, *dbxpluginsdk.PluginError) {
	var values map[string]any
	if err := json.Unmarshal(params, &values); err != nil {
		return nil, invalidParams("参数无法解析")
	}
	session, pluginErr := h.session(stringValue(values["connectionId"]))
	if pluginErr != nil {
		return nil, pluginErr
	}
	if session.Config.ReadOnly {
		return nil, forbidden("只读模式已开启，写操作被拒绝")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	switch method {
	case "zentao/bug/create":
		productID, pe := requiredID(values, "productId")
		if pe != nil {
			return nil, pe
		}
		result, err := session.CreateBug(ctx, zentao.CreateBugInput{
			ProductID:   productID,
			ModuleID:    intValue(values["moduleId"]),
			ProjectID:   intValue(values["projectId"]),
			Title:       stringValue(values["title"]),
			Severity:    intValue(values["severity"]),
			Pri:         intValue(values["pri"]),
			Type:        stringValue(values["type"]),
			Steps:       stringValue(values["steps"]),
			AssignedTo:  stringValue(values["assignedTo"]),
			OpenedBuild: stringValue(values["openedBuild"]),
			OS:          stringValue(values["os"]),
			Browser:     stringValue(values["browser"]),
			Keywords:    stringValue(values["keywords"]),
			Deadline:    stringValue(values["deadline"]),
			StoryID:     intValue(values["storyId"]),
			TaskID:      intValue(values["taskId"]),
			MailTo:      stringValue(values["mailto"]),
		})
		return rpcResult(result, err)
	case "zentao/story/create":
		productID, pe := requiredID(values, "productId")
		if pe != nil {
			return nil, pe
		}
		projectID, pe := requiredID(values, "projectId")
		if pe != nil {
			return nil, pe
		}
		return rpcResult(session.CreateStory(ctx, zentao.CreateStoryInput{
			ProductID:   productID,
			ProjectID:   projectID,
			ModuleID:    intValue(values["moduleId"]),
			PlanID:      intValue(values["planId"]),
			Title:       stringValue(values["title"]),
			Priority:    intValue(values["priority"]),
			NoReview:    boolValue(values["noReview"]),
			Reviewer:    stringValue(values["reviewer"]),
			Description: stringValue(values["description"]),
			Acceptance:  stringValue(values["acceptance"]),
		}))
	case "zentao/build/create":
		productID, pe := requiredID(values, "productId")
		if pe != nil {
			return nil, pe
		}
		projectID, pe := requiredID(values, "projectId")
		if pe != nil {
			return nil, pe
		}
		return rpcResult(session.CreateBuild(ctx, zentao.CreateBuildInput{
			ProductID:   productID,
			ProjectID:   projectID,
			Name:        stringValue(values["name"]),
			Builder:     stringValue(values["builder"]),
			Date:        stringValue(values["date"]),
			Description: stringValue(values["description"]),
		}))
	case "zentao/build/link-stories":
		buildID, pe := requiredID(values, "buildId")
		if pe != nil {
			return nil, pe
		}
		ids := intSlice(values["storyIds"])
		if len(ids) == 0 {
			return nil, invalidParams("storyIds 必须是非空数组")
		}
		return rpcResult(session.LinkStories(ctx, buildID, ids))
	case "zentao/bug/resolve":
		bugID, pe := requiredID(values, "bugId")
		if pe != nil {
			return nil, pe
		}
		resolvedDate := stringValue(values["resolvedDate"])
		if resolvedDate == "" {
			resolvedDate = time.Now().Format("2006-01-02")
		}
		result, err := session.ResolveBug(ctx, bugID,
			stringValue(values["resolution"]),
			stringValue(values["resolvedBuild"]),
			resolvedDate,
			stringValue(values["assignedTo"]),
			stringValue(values["comment"]),
			intValue(values["duplicateBug"]))
		return rpcResult(result, err)
	case "zentao/bug/edit":
		bugID, pe := requiredID(values, "bugId")
		if pe != nil {
			return nil, pe
		}
		productID, pe := requiredID(values, "productId")
		if pe != nil {
			return nil, pe
		}
		result, err := session.EditBug(ctx, zentao.EditBugInput{
			BugID:         bugID,
			ProductID:     productID,
			ModuleID:      intValue(values["moduleId"]),
			ProjectID:     intValue(values["projectId"]),
			PlanID:        intValue(values["planId"]),
			StoryID:       intValue(values["storyId"]),
			TaskID:        intValue(values["taskId"]),
			Title:         stringValue(values["title"]),
			Severity:      intValue(values["severity"]),
			Pri:           intValue(values["pri"]),
			Type:          stringValue(values["type"]),
			Status:        stringValue(values["status"]),
			Steps:         stringValue(values["steps"]),
			AssignedTo:    stringValue(values["assignedTo"]),
			OpenedBuild:   stringValue(values["openedBuild"]),
			Deadline:      stringValue(values["deadline"]),
			OS:            stringValue(values["os"]),
			Browser:       stringValue(values["browser"]),
			Keywords:      stringValue(values["keywords"]),
			Color:         stringValue(values["color"]),
			Comment:       stringValue(values["comment"]),
			Resolution:    stringValue(values["resolution"]),
			ResolvedBuild: stringValue(values["resolvedBuild"]),
			ResolvedBy:    stringValue(values["resolvedBy"]),
			ResolvedDate:  stringValue(values["resolvedDate"]),
			ClosedBy:      stringValue(values["closedBy"]),
			ClosedDate:    stringValue(values["closedDate"]),
			DuplicateBug:  intValue(values["duplicateBug"]),
		})
		return rpcResult(result, err)
	case "zentao/bug/confirm":
		bugID, pe := requiredID(values, "bugId")
		if pe != nil {
			return nil, pe
		}
		return rpcResult(session.ConfirmBug(ctx, bugID, stringValue(values["comment"]), stringValue(values["assignedTo"])))
	case "zentao/bug/close":
		bugID, pe := requiredID(values, "bugId")
		if pe != nil {
			return nil, pe
		}
		return rpcResult(session.CloseBug(ctx, bugID, stringValue(values["comment"])))
	case "zentao/bug/assign":
		bugID, pe := requiredID(values, "bugId")
		if pe != nil {
			return nil, pe
		}
		return rpcResult(session.AssignBug(ctx, bugID, stringValue(values["assignedTo"]), stringValue(values["comment"])))
	case "zentao/testtask/create":
		productID, pe := requiredID(values, "productId")
		if pe != nil {
			return nil, pe
		}
		result, err := session.CreateTestTask(ctx, zentao.CreateTestTaskInput{
			ProductID: productID,
			ProjectID: intValue(values["projectId"]),
			BuildID:   intValue(values["buildId"]),
			Owner:     stringValue(values["owner"]),
			Pri:       intValue(values["pri"]),
			Begin:     stringValue(values["begin"]),
			End:       stringValue(values["end"]),
			Name:      stringValue(values["name"]),
			Desc:      stringValue(values["desc"]),
		})
		return rpcResult(result, err)
	case "zentao/testtask/edit":
		taskID, pe := requiredID(values, "taskId")
		if pe != nil {
			return nil, pe
		}
		productID, pe := requiredID(values, "productId")
		if pe != nil {
			return nil, pe
		}
		result, err := session.EditTestTask(ctx, zentao.EditTestTaskInput{
			TaskID: taskID,
			CreateTestTaskInput: zentao.CreateTestTaskInput{
				ProductID: productID,
				ProjectID: intValue(values["projectId"]),
				BuildID:   intValue(values["buildId"]),
				Owner:     stringValue(values["owner"]),
				Pri:       intValue(values["pri"]),
				Begin:     stringValue(values["begin"]),
				End:       stringValue(values["end"]),
				Name:      stringValue(values["name"]),
				Desc:      stringValue(values["desc"]),
			},
			Status: stringValue(values["status"]),
		})
		return rpcResult(result, err)
	case "zentao/testtask/start":
		taskID, pe := requiredID(values, "taskId")
		if pe != nil {
			return nil, pe
		}
		return rpcResult(session.TestTaskState(ctx, taskID, "start", stringValue(values["comment"])))
	case "zentao/testtask/block":
		taskID, pe := requiredID(values, "taskId")
		if pe != nil {
			return nil, pe
		}
		return rpcResult(session.TestTaskState(ctx, taskID, "block", stringValue(values["comment"])))
	case "zentao/testtask/activate":
		taskID, pe := requiredID(values, "taskId")
		if pe != nil {
			return nil, pe
		}
		return rpcResult(session.TestTaskState(ctx, taskID, "activate", stringValue(values["comment"])))
	case "zentao/testtask/close":
		taskID, pe := requiredID(values, "taskId")
		if pe != nil {
			return nil, pe
		}
		return rpcResult(session.TestTaskState(ctx, taskID, "close", stringValue(values["comment"])))
	}
	return nil, dbxpluginsdk.MethodNotFound(method)
}

// intSlice 兼容 [1,2] / ["1","2"] / "1,2" 三种传法。
func intSlice(value any) []int {
	switch typed := value.(type) {
	case []any:
		result := make([]int, 0, len(typed))
		for _, item := range typed {
			if id := intValue(item); id > 0 {
				result = append(result, id)
			}
		}
		return result
	case []string:
		result := make([]int, 0, len(typed))
		for _, item := range typed {
			if id := intValue(item); id > 0 {
				result = append(result, id)
			}
		}
		return result
	case string:
		result := make([]int, 0, 4)
		for _, part := range strings.Split(typed, ",") {
			if id := intValue(strings.TrimSpace(part)); id > 0 {
				result = append(result, id)
			}
		}
		return result
	default:
		if id := intValue(value); id > 0 {
			return []int{id}
		}
		return nil
	}
}
