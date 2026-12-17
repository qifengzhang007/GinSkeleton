package gen_api

import (
	"fmt"
	"os"
	"path/filepath"

	"ginskeleton/app/global/variable"
	"go.yaml.in/yaml/v3"
)

// PendingField 待补充含义的出参字段
type PendingField struct {
	Path  string `json:"path"`
	Field string `json:"field"`
}

// 内置通用字段含义
var commonFieldMeaning = map[string]string{
	"code": "业务状态码", "msg": "提示信息", "data": "业务数据", "count": "总条数",
	"id": "主键ID", "created_at": "创建时间", "updated_at": "更新时间", "remark": "备注",
	"user_name": "用户账号", "real_name": "真实姓名", "phone": "手机号", "token": "访问令牌",
	"page": "页码", "limit": "每页条数", "status": "状态",
	"__list_truncated__": "数组数据截断标注（非接口字段）",
}

// LoadFieldNotes 读取 docs-api/<entry>/field-notes.yml（AI 维护，命令只读）
func LoadFieldNotes(entry string) map[string]map[string]string {
	res := map[string]map[string]string{}
	path := filepath.Join(variable.BasePath, "docs-api", entry, "field-notes.yml")
	data, err := os.ReadFile(path)
	if err != nil {
		return res
	}
	var raw map[string]interface{}
	if err := yaml.Unmarshal(data, &raw); err != nil {
		fmt.Println("[gen-api] 警告：docs-api/"+entry+"/field-notes.yml 解析失败：", err.Error())
		return res
	}
	for p, v := range raw {
		if m, ok := v.(map[string]interface{}); ok {
			sub := map[string]string{}
			for k, mv := range m {
				sub[k] = fmt.Sprintf("%v", mv)
			}
			res[p] = sub
		}
	}
	return res
}

// meaningFor 查询字段含义：field-notes -> 通用字段 -> ""（待补充）
func meaningFor(fieldNotes map[string]map[string]string, apiPath, parentPath, key string) string {
	if notes, ok := fieldNotes[apiPath]; ok {
		if parentPath != "" {
			if v, ok := notes[parentPath+"."+key]; ok && v != "" {
				return v
			}
		}
		if v, ok := notes[key]; ok && v != "" {
			return v
		}
	}
	if m, ok := commonFieldMeaning[key]; ok {
		return m
	}
	return ""
}

// walkPending 解析采样出参并收集待补充字段
func walkPending(fieldNotes map[string]map[string]string, apiPath, raw, parentPath string, pending *[]PendingField) {
	node := decodeJSON(raw)
	if node == nil {
		return
	}
	collectPending(fieldNotes, apiPath, node, parentPath, pending)
}

// collectPending 递归收集待补充字段
func collectPending(fieldNotes map[string]map[string]string, apiPath string, n *jsonNode, parentPath string, pending *[]PendingField) {
	if !n.isObj {
		return
	}
	for _, k := range n.keys {
		if k == "__list_truncated__" {
			continue
		}
		child := n.vals[k]
		path := k
		if parentPath != "" {
			path = parentPath + "." + k
		}
		if meaningFor(fieldNotes, apiPath, parentPath, k) == "" {
			*pending = append(*pending, PendingField{Path: apiPath, Field: path})
		}
		if child.isObj {
			collectPending(fieldNotes, apiPath, child, path, pending)
		} else if child.isArr {
			for _, item := range child.arr {
				if item.isObj {
					collectPending(fieldNotes, apiPath, item, path, pending)
				}
			}
		}
	}
}
