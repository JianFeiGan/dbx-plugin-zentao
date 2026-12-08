package zentao

import (
	"bytes"
	"fmt"
	"html"
	"mime/multipart"
	"net/url"
	"regexp"
	"strings"
)

// ZenTao 的创建表单带隐藏 token、默认选中项和 files[] 等控件，手搓字段容易漏。
// 这里按浏览器的方式解析整张表单、只覆盖调用方指定的字段，再原样提交。
var (
	formBlockPattern   = regexp.MustCompile(`(?is)<form\b([^>]*)>(.*?)</form>`)
	inputPattern       = regexp.MustCompile(`(?is)<input\b([^>]*)>`)
	selectPatternForm  = regexp.MustCompile(`(?is)<select\b([^>]*)>(.*?)</select>`)
	optionPatternForm  = regexp.MustCompile(`(?is)<option\b([^>]*)>(.*?)</option>`)
	textareaPattern    = regexp.MustCompile(`(?is)<textarea\b([^>]*)>(.*?)</textarea>`)
	attrPattern        = regexp.MustCompile(`(?is)([a-zA-Z_:][-a-zA-Z0-9_:.]*)\s*=\s*("([^"]*)"|'([^']*)'|([^\s"'>]+))`)
	booleanAttrPattern = regexp.MustCompile(`(?is)(?:^|\s)(selected|checked|disabled|multiple)(?:\s|=|$)`)
)

func attrValue(attrs map[string]string, name string) string {
	return attrs[strings.ToLower(name)]
}

func hasAttr(attrs map[string]string, name string) bool {
	_, ok := attrs[strings.ToLower(name)]
	return ok
}

func parseAttrs(raw string) map[string]string {
	result := map[string]string{}
	for _, match := range attrPattern.FindAllStringSubmatch(raw, -1) {
		value := match[3]
		if value == "" {
			value = match[4]
		}
		if value == "" {
			value = match[5]
		}
		result[strings.ToLower(match[1])] = html.UnescapeString(value)
	}
	// selected / checked / multiple 这类布尔属性没有等号，单独识别。
	for _, match := range booleanAttrPattern.FindAllStringSubmatch(raw, -1) {
		name := strings.ToLower(match[1])
		if _, exists := result[name]; !exists {
			result[name] = ""
		}
	}
	return result
}

// formControl 是一个将被提交的字段。option 保存 select 的全部候选，供选项接口使用。
type formControl struct {
	name    string
	options []Option
	values  []string
}

// Form 是可回放的表单：保留原表单全部成功控件，调用方只覆盖自己关心的字段。
type Form struct {
	Path      string
	Fields    []formControl
	Multipart bool
}

// ParseForm 在页面里找到包含 marker 字段的那张表单（marker 忽略末尾的 []）。
func ParseForm(page []byte, marker string) (*Form, error) {
	body := string(page)
	for _, block := range formBlockPattern.FindAllStringSubmatch(body, -1) {
		formAttrs := parseAttrs(block[1])
		controls := parseControls(block[2])
		found := false
		for _, control := range controls {
			if strings.TrimSuffix(control.name, "[]") == marker {
				found = true
				break
			}
		}
		if !found {
			continue
		}
		enctype := strings.ToLower(attrValue(formAttrs, "enctype"))
		return &Form{
			Fields:    controls,
			Multipart: strings.Contains(enctype, "multipart/form-data"),
		}, nil
	}
	return nil, fmt.Errorf("%w: 未获得禅道操作表单，请检查权限和登录状态", ErrUpstream)
}

func parseControls(body string) []formControl {
	controls := make([]formControl, 0, 16)
	for _, match := range inputPattern.FindAllStringSubmatch(body, -1) {
		attrs := parseAttrs(match[1])
		if hasAttr(attrs, "disabled") {
			continue
		}
		name := attrValue(attrs, "name")
		if name == "" {
			continue
		}
		kind := strings.ToLower(attrValue(attrs, "type"))
		if kind == "" {
			kind = "text"
		}
		switch kind {
		case "file", "button", "submit", "image", "reset":
			continue
		case "checkbox", "radio":
			value := attrValue(attrs, "value")
			if value == "" {
				value = "on"
			}
			control := formControl{name: name, options: []Option{{Value: value, Label: value}}}
			if hasAttr(attrs, "checked") {
				control.values = []string{value}
			}
			controls = append(controls, control)
		default:
			controls = append(controls, formControl{name: name, values: []string{attrValue(attrs, "value")}})
		}
	}
	for _, match := range selectPatternForm.FindAllStringSubmatch(body, -1) {
		attrs := parseAttrs(match[1])
		if hasAttr(attrs, "disabled") {
			continue
		}
		name := attrValue(attrs, "name")
		if name == "" {
			continue
		}
		control := formControl{name: name}
		for _, option := range optionPatternForm.FindAllStringSubmatch(match[2], -1) {
			optionAttrs := parseAttrs(option[1])
			if hasAttr(optionAttrs, "disabled") {
				continue
			}
			label := strings.TrimSpace(htmlText(stripTags(string(option[2]))))
			value := attrValue(optionAttrs, "value")
			if value == "" {
				value = label
			}
			control.options = append(control.options, Option{Value: value, Label: label})
			if hasAttr(optionAttrs, "selected") {
				control.values = append(control.values, value)
			}
		}
		// 单选下拉默认选第一项，和浏览器提交行为一致。
		if !hasAttr(attrs, "multiple") && len(control.values) == 0 && len(control.options) > 0 {
			control.values = []string{control.options[0].Value}
		}
		controls = append(controls, control)
	}
	for _, match := range textareaPattern.FindAllStringSubmatch(body, -1) {
		attrs := parseAttrs(match[1])
		if hasAttr(attrs, "disabled") {
			continue
		}
		name := attrValue(attrs, "name")
		if name == "" {
			continue
		}
		controls = append(controls, formControl{name: name, values: []string{html.UnescapeString(string(match[2]))}})
	}
	return controls
}

// ControlValue 返回某个字段当前被选中的值。
func (f *Form) ControlValue(name string) []string {
	for _, control := range f.Fields {
		if strings.TrimSuffix(control.name, "[]") == name {
			return control.values
		}
	}
	return nil
}

// Has 表示表单里是否存在该字段（含 [] 变体）。
func (f *Form) Has(name string) bool {
	for _, control := range f.Fields {
		if strings.TrimSuffix(control.name, "[]") == name {
			return true
		}
	}
	return false
}

// Choices 返回下拉框的候选项，用于向界面暴露表单枚举。
func (f *Form) Choices(name string) []Option {
	for _, control := range f.Fields {
		if strings.TrimSuffix(control.name, "[]") == name {
			return control.options
		}
	}
	return nil
}

// checkboxValues 返回复选框/单选的候选项（用于 needNotReview 这类勾选项）。
func (f *Form) checkboxValues(name string) []string {
	for _, control := range f.Fields {
		if strings.TrimSuffix(control.name, "[]") == name {
			values := make([]string, 0, len(control.options))
			for _, option := range control.options {
				values = append(values, option.Value)
			}
			return values
		}
	}
	return nil
}

// Set 覆盖字段值；空切片表示取消勾选/清空。
func (f *Form) Set(name string, values []string) {
	for index, control := range f.Fields {
		if strings.TrimSuffix(control.name, "[]") == name {
			f.Fields[index].values = append([]string(nil), values...)
			return
		}
	}
	f.Fields = append(f.Fields, formControl{name: name, values: append([]string(nil), values...)})
}

// SetIfPresent 只在表单确实有该字段时才覆盖，避免提交表单不认识的参数。
func (f *Form) SetIfPresent(name string, values []string) {
	if f.Has(name) {
		f.Set(name, values)
	}
}

// Values 把当前字段展开成提交用的键值对。
func (f *Form) Values() url.Values {
	values := url.Values{}
	for _, control := range f.Fields {
		for _, value := range control.values {
			values.Add(control.name, value)
		}
	}
	return values
}

// EncodeMultipart 按表单的 enctype 生成请求体；没有文件字段时也走 multipart，
// 与浏览器提交保持一致。
func (f *Form) EncodeMultipart() (string, []byte, error) {
	var buffer bytes.Buffer
	writer := multipart.NewWriter(&buffer)
	for _, control := range f.Fields {
		for _, value := range control.values {
			if err := writer.WriteField(control.name, value); err != nil {
				return "", nil, fmt.Errorf("%w: %v", ErrUpstream, err)
			}
		}
	}
	if err := writer.Close(); err != nil {
		return "", nil, fmt.Errorf("%w: %v", ErrUpstream, err)
	}
	return writer.FormDataContentType(), buffer.Bytes(), nil
}
