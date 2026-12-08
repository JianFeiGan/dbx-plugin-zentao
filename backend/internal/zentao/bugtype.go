package zentao

import "strings"

// 部分禅道实例把「操作系统」字段定制成与 Bug 类型编号对应的问题大类：
// 类型选项的首段编号决定它归属哪个大类，调用方只掌握 Bug 类型时也能补出 os。
// 映射按实例自定义字段整理；未收录的类型返回空，由调用方让用户自行选择。
var bugTypeOS = map[string]string{
	"codeerror":                     "codeerr",
	"missing_development":           "codeerr",
	"delete_test_code":              "codeerr",
	"plug_in":                       "codeerr",
	"database_field_value_check":    "codeerr",
	"pagination":                    "codeerr",
	"importing_and_exporting_check": "codeerr",
	"not_self_tested":               "codeerr",

	"designdefect":                "requirements",
	"unclear_requirements_design": "requirements",
	"implied_business_logic":      "requirements",

	"remove_spaces_from_input_data": "optimize",
	"input_date_check":              "optimize",
	"interfacedatavalidation":       "optimize",

	"browser_version": "compatible",
	"browser":         "compatible",
	"android":         "compatible",
	"ios":             "compatible",

	"server_404":         "env",
	"network":            "env",
	"third_party_system": "env",
	"db_error":           "env",

	"sensitive_data":           "perf",
	"security_verification":    "perf",
	"security_vulnerabilities": "perf",

	"slow_interface": "performan",
	"slow_query":     "performan",
	"performance":    "performan",

	"standard":                     "specification",
	"interface_specification":      "specification",
	"code_specification_exception": "specification",

	"interaction_design": "ue",
	"ue":                 "ue",

	"code_merge_error":  "deploy",
	"missing_init_menu": "deploy",
	"missing_sql":       "deploy",
	"missing_deploy":    "deploy",
	"config":            "deploy",

	"other": "oth",
}

// ResolveBugOS maps a bug type to the matching 操作系统 value, returning ""
// when the type has no mapping.
func ResolveBugOS(bugType string) string {
	return bugTypeOS[strings.TrimSpace(bugType)]
}

// bugOSByType keeps only the mappings whose os value actually exists in the
// product's own os enum, so callers do not receive dead values.
func bugOSByType(osOptions []Option) map[string]string {
	if len(osOptions) == 0 {
		return nil
	}
	valid := make(map[string]bool, len(osOptions))
	for _, option := range osOptions {
		valid[option.Value] = true
	}
	result := make(map[string]string, len(bugTypeOS))
	for bugType, os := range bugTypeOS {
		if valid[os] {
			result[bugType] = os
		}
	}
	if len(result) == 0 {
		return nil
	}
	return result
}
