package zentao

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// BuildOption 是「版本」下拉的一项，附带创建人/日期和已关联需求。
type BuildOption struct {
	Value    string `json:"value"`
	Label    string `json:"label"`
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Builder  string `json:"builder,omitempty"`
	Date     string `json:"date,omitempty"`
	StoryIDs []int  `json:"storyIds"`
}

// StoryFormOptions 是创建需求表单的选项，随迭代变化。
type StoryFormOptions struct {
	Modules    []Option `json:"modules"`
	Plans      []Option `json:"plans"`
	Reviewers  []Option `json:"reviewers"`
	Priorities []Option `json:"priorities"`
	NoReview   bool     `json:"noReview"`
}

// CreateStoryInput 对应创建需求表单。
type CreateStoryInput struct {
	ProductID   int
	ProjectID   int
	ModuleID    int
	PlanID      int
	Title       string
	Priority    int
	NoReview    bool
	Reviewer    string
	Description string
	Acceptance  string
}

// CreateBuildInput 对应创建版本表单。
type CreateBuildInput struct {
	ProductID   int
	ProjectID   int
	Name        string
	Builder     string
	Date        string
	Description string
}

// ProjectBuilds 列出某迭代下的版本（只保留该产品的记录）。
func (s *Session) ProjectBuilds(ctx context.Context, productID, projectID int) ([]BuildOption, error) {
	if productID <= 0 || projectID <= 0 {
		return nil, fmt.Errorf("%w: productId/projectId", ErrInvalidParam)
	}
	data, err := s.get(ctx, fmt.Sprintf("project-build-%d.json", projectID))
	if err != nil {
		return nil, err
	}
	return parseBuildOptions(data, productID, projectID)
}

func parseBuildOptions(data json.RawMessage, productID, projectID int) ([]BuildOption, error) {
	var payload struct {
		Builds json.RawMessage `json:"builds"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUpstream, err)
	}
	rows := asMapList(payload.Builds)
	if rows == nil {
		return nil, fmt.Errorf("%w: 禅道未返回迭代版本列表", ErrUpstream)
	}
	result := make([]BuildOption, 0, len(rows))
	for _, row := range rows {
		if asInt(asString(rawField(row, "product"))) != productID {
			continue
		}
		if project := asInt(asString(rawField(row, "project"))); project != 0 && project != projectID {
			continue
		}
		id := asInt(asString(rawField(row, "id")))
		name := htmlText(asString(rawField(row, "name")))
		if id <= 0 || name == "" {
			continue
		}
		result = append(result, BuildOption{
			Value:    Itoa(id),
			Label:    name,
			ID:       id,
			Name:     name,
			Builder:  asString(rawField(row, "builder")),
			Date:     asString(rawField(row, "date")),
			StoryIDs: idList(rawField(row, "stories")),
		})
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID > result[j].ID })
	return result, nil
}

func rawField(row map[string]any, key string) any {
	return row[key]
}

// idList 兼容 "2,4," / [2,4] / {"2":{...}} 三种形态。
func idList(raw any) []int {
	switch value := raw.(type) {
	case string:
		parts := strings.Split(value, ",")
		result := make([]int, 0, len(parts))
		for _, part := range parts {
			if id := asInt(strings.TrimSpace(part)); id > 0 {
				result = append(result, id)
			}
		}
		return result
	case []any:
		result := make([]int, 0, len(value))
		for _, item := range value {
			if id := asInt(asString(item)); id > 0 {
				result = append(result, id)
			}
		}
		return result
	case map[string]any:
		result := make([]int, 0, len(value))
		for key := range value {
			if id := asInt(key); id > 0 {
				result = append(result, id)
			}
		}
		return result
	default:
		return []int{}
	}
}

// storyFormHTML 读取创建需求表单；marker 取 title 可以跳过同页的自定义字段表单。
func (s *Session) getForm(ctx context.Context, path, marker string) (*Form, error) {
	var page []byte
	err := s.Read(ctx, func(inner context.Context) error {
		var fetchErr error
		page, fetchErr = s.Client.GetHTML(inner, path)
		return fetchErr
	})
	if err != nil {
		return nil, err
	}
	form, err := ParseForm(page, marker)
	if err != nil {
		return nil, err
	}
	form.Path = path
	return form, nil
}

// StoryFormOptions 读取创建需求表单的模块/计划/评审人/优先级。
func (s *Session) StoryFormOptions(ctx context.Context, productID, projectID int) (StoryFormOptions, error) {
	options := StoryFormOptions{Modules: []Option{}, Plans: []Option{}, Reviewers: []Option{}, Priorities: []Option{}}
	if productID <= 0 || projectID <= 0 {
		return options, fmt.Errorf("%w: productId/projectId", ErrInvalidParam)
	}
	form, err := s.getForm(ctx, fmt.Sprintf("story-create-%d-0-0-0-%d.html", productID, projectID), "title")
	if err != nil {
		return options, err
	}
	options.Modules = form.Choices("module")
	options.Plans = form.Choices("plan")
	options.Priorities = form.Choices("pri")
	for _, name := range []string{"assignedTo", "reviewer", "reviewers", "reviewedBy"} {
		if choices := form.Choices(name); len(choices) > 0 {
			options.Reviewers = choices
			break
		}
	}
	options.NoReview = len(form.checkboxValues("needNotReview")) > 0
	return options, nil
}

func (f *Form) require(fields ...string) error {
	for _, field := range fields {
		if values := f.ControlValue(field); len(values) == 0 || (len(values) == 1 && strings.TrimSpace(values[0]) == "" && field != "needNotReview") {
			return fmt.Errorf("%w: 表单字段 %s 不能为空", ErrInvalidParam, field)
		}
	}
	return nil
}

func (s *Session) submitForm(ctx context.Context, form *Form) error {
	contentType := "application/x-www-form-urlencoded"
	var body []byte
	if form.Multipart {
		var err error
		contentType, body, err = form.EncodeMultipart()
		if err != nil {
			return err
		}
	} else {
		body = []byte(form.Values().Encode())
	}
	data, err := s.Client.postEncoded(ctx, form.Path, contentType, body)
	if err != nil {
		return err
	}
	if _, err := parseWritePayload(data, form.Path); err != nil {
		return err
	}
	return nil
}

// CreateStory 回放创建需求表单，并在提交后回读校验。
func (s *Session) CreateStory(ctx context.Context, input CreateStoryInput) (map[string]any, error) {
	if err := s.guardWrite(); err != nil {
		return nil, err
	}
	if input.ProductID <= 0 || input.ProjectID <= 0 {
		return nil, fmt.Errorf("%w: productId/projectId", ErrInvalidParam)
	}
	if strings.TrimSpace(input.Title) == "" {
		return nil, fmt.Errorf("%w: title", ErrInvalidParam)
	}
	form, err := s.getForm(ctx, fmt.Sprintf("story-create-%d-0-0-0-%d.html", input.ProductID, input.ProjectID), "title")
	if err != nil {
		return nil, err
	}
	form.Set("product", []string{Itoa(input.ProductID)})
	form.Set("title", []string{strings.TrimSpace(input.Title)})
	form.SetIfPresent("module", []string{Itoa(input.ModuleID)})
	form.SetIfPresent("plan", []string{Itoa(input.PlanID)})
	if input.Priority > 0 {
		form.SetIfPresent("pri", []string{Itoa(input.Priority)})
	}
	form.SetIfPresent("spec", []string{input.Description})
	form.SetIfPresent("verify", []string{input.Acceptance})

	if form.Has("needNotReview") {
		if input.NoReview {
			choices := form.checkboxValues("needNotReview")
			if len(choices) == 0 {
				return nil, fmt.Errorf("%w: 该需求表单没有无需评审选项", ErrUpstream)
			}
			form.Set("needNotReview", []string{choices[0]})
			for _, name := range []string{"assignedTo", "reviewer", "reviewers", "reviewedBy"} {
				if form.Has(name) {
					form.Set(name, nil)
				}
			}
		} else {
			form.Set("needNotReview", nil)
			reviewer := strings.TrimSpace(input.Reviewer)
			if reviewer == "" {
				return nil, fmt.Errorf("%w: 请选择评审人", ErrInvalidParam)
			}
			for _, name := range []string{"assignedTo", "reviewer", "reviewers", "reviewedBy"} {
				if form.Has(name) {
					form.Set(name, []string{reviewer})
					break
				}
			}
		}
	} else if input.NoReview {
		return nil, fmt.Errorf("%w: 该需求表单没有无需评审选项", ErrUpstream)
	}
	if err := form.require("product", "module", "plan", "title"); err != nil {
		return nil, err
	}
	if err := s.submitForm(ctx, form); err != nil {
		return nil, err
	}

	id := s.findStoryByTitle(ctx, input.ProductID, input.ProjectID, input.Title)
	if id <= 0 {
		return nil, fmt.Errorf("%w: 需求已提交，但未能在迭代列表中找到，请刷新后核对", ErrUpstream)
	}
	title := ""
	if data, err := s.get(ctx, fmt.Sprintf("story-view-%d.json", id)); err == nil {
		var payload struct {
			Story map[string]any `json:"story"`
		}
		if json.Unmarshal(data, &payload) == nil {
			title = TrimStory(payload.Story).Title
		}
	}
	if title != "" && title != strings.TrimSpace(input.Title) {
		return nil, fmt.Errorf("%w: 新需求 #%d 的标题与提交数据不一致，请在禅道核对", ErrUpstream, id)
	}
	return map[string]any{"ok": true, "storyId": id, "verified": true}, nil
}

func (s *Session) findStoryByTitle(ctx context.Context, productID, projectID int, title string) int {
	data, err := s.get(ctx, fmt.Sprintf("project-story-%d-id_desc-all-0-0-50-1.json", projectID))
	if err != nil {
		return 0
	}
	var payload struct {
		Stories json.RawMessage `json:"stories"`
	}
	if json.Unmarshal(data, &payload) != nil {
		return 0
	}
	for _, row := range asMapList(payload.Stories) {
		if strings.TrimSpace(asString(rawField(row, "title"))) != strings.TrimSpace(title) {
			continue
		}
		if product := asInt(asString(rawField(row, "product"))); product != 0 && product != productID {
			continue
		}
		if id := asInt(asString(rawField(row, "id"))); id > 0 {
			return id
		}
	}
	return 0
}

// CreateBuild 回放创建版本表单。
func (s *Session) CreateBuild(ctx context.Context, input CreateBuildInput) (map[string]any, error) {
	if err := s.guardWrite(); err != nil {
		return nil, err
	}
	if input.ProductID <= 0 || input.ProjectID <= 0 {
		return nil, fmt.Errorf("%w: productId/projectId", ErrInvalidParam)
	}
	if strings.TrimSpace(input.Name) == "" {
		return nil, fmt.Errorf("%w: name", ErrInvalidParam)
	}
	if strings.TrimSpace(input.Builder) == "" {
		return nil, fmt.Errorf("%w: builder", ErrInvalidParam)
	}
	if strings.TrimSpace(input.Date) == "" {
		return nil, fmt.Errorf("%w: date", ErrInvalidParam)
	}
	form, err := s.getForm(ctx, fmt.Sprintf("build-create-%d.html", input.ProjectID), "builder")
	if err != nil {
		return nil, err
	}
	form.Set("product", []string{Itoa(input.ProductID)})
	form.Set("name", []string{strings.TrimSpace(input.Name)})
	form.Set("builder", []string{strings.TrimSpace(input.Builder)})
	form.Set("date", []string{strings.TrimSpace(input.Date)})
	form.SetIfPresent("desc", []string{input.Description})
	if err := form.require("product", "name", "builder", "date"); err != nil {
		return nil, err
	}
	if err := s.submitForm(ctx, form); err != nil {
		return nil, err
	}
	id := 0
	if builds, err := s.ProjectBuilds(ctx, input.ProductID, input.ProjectID); err == nil {
		for _, build := range builds {
			if build.Name == strings.TrimSpace(input.Name) {
				id = build.ID
				break
			}
		}
	}
	if id <= 0 {
		return nil, fmt.Errorf("%w: 版本已提交，但未能在迭代列表中找到，请刷新后核对", ErrUpstream)
	}
	return map[string]any{"ok": true, "buildId": id, "verified": true}, nil
}

// LinkStories 把需求关联到版本；已关联的需求会跳过，提交后回读校验。
func (s *Session) LinkStories(ctx context.Context, buildID int, storyIDs []int) (map[string]any, error) {
	if err := s.guardWrite(); err != nil {
		return nil, err
	}
	if buildID <= 0 || len(storyIDs) == 0 {
		return nil, fmt.Errorf("%w: buildId/storyIds", ErrInvalidParam)
	}
	before, err := s.buildStoryIDs(ctx, buildID)
	if err != nil {
		return nil, err
	}
	existing := map[int]bool{}
	for _, id := range before {
		existing[id] = true
	}
	missing := make([]int, 0, len(storyIDs))
	requested := make([]int, 0, len(storyIDs))
	for _, id := range storyIDs {
		if id <= 0 {
			return nil, fmt.Errorf("%w: storyIds", ErrInvalidParam)
		}
		requested = append(requested, id)
		if !existing[id] {
			missing = append(missing, id)
		}
	}
	if len(missing) == 0 {
		return map[string]any{"ok": true, "verified": true, "alreadyLinked": true}, nil
	}
	form, err := s.getForm(ctx, fmt.Sprintf("build-linkStory-%d--0.html", buildID), "stories")
	if err != nil {
		return nil, err
	}
	values := make([]string, 0, len(missing))
	for _, id := range missing {
		values = append(values, Itoa(id))
	}
	form.Set("stories", values)
	if err := s.submitForm(ctx, form); err != nil {
		return nil, err
	}
	after, err := s.buildStoryIDs(ctx, buildID)
	if err != nil {
		return nil, fmt.Errorf("%w: 关联已提交，但回读版本详情失败，请刷新后核对", ErrUpstream)
	}
	linked := map[int]bool{}
	for _, id := range after {
		linked[id] = true
	}
	for _, id := range requested {
		if !linked[id] {
			return nil, fmt.Errorf("%w: 禅道已接受提交，但需求 #%d 未出现在版本关联中，请刷新后核对", ErrUpstream, id)
		}
	}
	return map[string]any{"ok": true, "verified": true}, nil
}

func (s *Session) buildStoryIDs(ctx context.Context, buildID int) ([]int, error) {
	data, err := s.get(ctx, fmt.Sprintf("build-view-%d.json", buildID))
	if err != nil {
		return nil, err
	}
	var payload struct {
		Build   map[string]any `json:"build"`
		Stories any            `json:"stories"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUpstream, err)
	}
	if asInt(asString(payload.Build["id"])) != buildID {
		return nil, fmt.Errorf("%w: 无法核对版本编号", ErrUpstream)
	}
	if raw, ok := payload.Build["stories"]; ok {
		return idList(raw), nil
	}
	return idList(payload.Stories), nil
}
