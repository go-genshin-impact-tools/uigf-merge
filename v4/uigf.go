package v4

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/xeipuuv/gojsonschema"
)

const (
	VERSION = "v4.1"
)

type UIGF struct {
	Info  Info   `json:"info"`
	Hk4Es []Hk4E `json:"hk4e"`
}

type Info struct {
	ExportTimestamp  int    `json:"export_timestamp"`
	ExportApp        string `json:"export_app"`
	ExportAppVersion string `json:"export_app_version"`
	Version          string `json:"version"`
}

type Record struct {
	UigfGachaType string `json:"uigf_gacha_type"` // UIGF 卡池类型，用于区分卡池类型不同，但卡池保底计算相同的物品
	GachaType     string `json:"gacha_type"`      // 卡池类型，米哈游 API 返回
	ItemID        string `json:"item_id"`         // 物品的内部 ID
	Time          string `json:"time"`            // 物品个数，一般为1，米哈游 API 返回
	Name          string `json:"name"`            //
	ItemType      string `json:"item_type"`       // 物品类型，米哈游 API 返回
	RankType      string `json:"rank_type"`       // 物品等级，米哈游 API 返回
	ID            string `json:"id"`              // 记录内部 ID，米哈游 API 返回
}

type Hk4E struct {
	UID      string   `json:"uid"`
	Timezone int      `json:"timezone"`
	Lang     string   `json:"lang"`
	Records  []Record `json:"list"`
}

func (u *UIGF) String() string {
	sb := strings.Builder{}
	sb.WriteString(fmt.Sprintf("info: %+v\nhk43:\n", u.Info))
	for _, h := range u.Hk4Es {
		sb.WriteString(fmt.Sprintf("\tuid(%s), lang(%s): %d\n", h.UID, h.Lang, len(h.Records)))
	}

	return sb.String()
}

func (h *Hk4E) String() string {
	return fmt.Sprintf("Hk4E{UID=%s, Timezone=%d, Lang=%s, Records=%d}", h.UID, h.Timezone, h.Lang, len(h.Records))
}

func Unmarshal(data []byte, u *UIGF) (err error) {
	if err = validate(data); err != nil {
		return err
	}
	return json.Unmarshal(data, u)
}

func Marshal(u *UIGF) (data []byte, err error) {
	data, err = json.Marshal(u)
	if err != nil {
		return nil, err
	}
	if err = validate(data); err != nil {
		return nil, fmt.Errorf("failed validating: %v", err)
	}
	return data, nil
}

func MarshalIndent(u *UIGF, prefix, indent string) (data []byte, err error) {
	data, err = json.MarshalIndent(u, prefix, indent)
	if err != nil {
		return nil, err
	}
	if err = validate(data); err != nil {
		return nil, fmt.Errorf("failed validating: %v", err)
	}
	return data, nil
}

// 将同一 UID 的多个 Hk4E 的 Records 按 `id` 去重并合并。
// 对于重复的 `id`，保留第一次出现的记录；若相同 `id` 的记录在 `time` 以外的任一字段不相同，则视为冲突并返回错误。
// 合并前会校验每个待合并的 Hk4E 的 `uid` 与 `lang` 相同，若不一致则返回错误。
func mergeHk4Es(hk4es []Hk4E) (result *Hk4E, err error) {
	newRecords := make([]Record, 0)
	m := make(map[string]Record)
	for _, hk4e := range hk4es {
		if hk4e.UID != hk4es[0].UID {
			return nil, fmt.Errorf("uid mismatch: %s->%s", hk4e.UID, hk4es[0].UID)
		}
		if hk4e.Lang != hk4es[0].Lang {
			return nil, fmt.Errorf("lang mismatch: %s->%s", hk4e.Lang, hk4es[0].Lang)
		}
		for _, record := range hk4e.Records {
			if oldRecord, ok := m[record.ID]; ok {
				if isConflictingRecord(oldRecord, record) {
					return nil, fmt.Errorf("conflicting item(%s)", record.ID)
				}
			} else {
				m[record.ID] = record
				newRecords = append(newRecords, record)
			}
		}
	}
	result = new(Hk4E)
	*result = hk4es[0]
	result.Records = newRecords
	return result, nil
}

// Merge 将多个 UIGF 按 UID 分组并合并。
// 对于相同 UID，会将该 UID 下的多个 Hk4E 的 Records 按 `id` 去重合并（保留第一次出现的记录）。
// 合并要求：所有输入的 UIGF 的 `info.version` 必须相同；同一 UID 的 Hk4E 必须具有相同的 `uid` 和 `lang`。
// 若出现相同 `id` 的 Record，则除 `time` 和 `gacha_type` 字段外其它字段必须完全相同，否则视为冲突并返回错误。
func Merge(us ...*UIGF) (merged *UIGF, err error) {
	if len(us) == 0 {
		return nil, fmt.Errorf("empty uigf sequence")
	}

	merged = new(UIGF)
	merged.Info = us[0].Info
	merged.Hk4Es = []Hk4E{}

	nonEmpty := filterEmptyHk4E(us)
	if len(nonEmpty) == 0 {
		return merged, nil
	}

	a := nonEmpty[0]

	for _, u := range nonEmpty {
		if a.Info.Version != u.Info.Version {
			return nil, fmt.Errorf("version mismatch: %s->%s", u.Info.Version, a.Info.Version)
		}
	}

	// 将所有 Hk4E 按 UID 分组
	uids := make(map[string][]Hk4E)
	for _, u := range nonEmpty {
		for _, hk4e := range u.Hk4Es {
			if hk4es, ok := uids[hk4e.UID]; ok {
				uids[hk4e.UID] = append(hk4es, hk4e)
			} else {
				s := make([]Hk4E, 1)
				s[0] = hk4e
				uids[hk4e.UID] = s
			}
		}
	}

	// 按 UID 分组合并
	newHk4es := make([]Hk4E, 0)
	for _, hk4es := range uids {
		mergedHk4e, err := mergeHk4Es(hk4es)
		if err != nil {
			return nil, err
		}

		newHk4es = append(newHk4es, *mergedHk4e)
	}

	merged = new(UIGF)
	merged.Info = a.Info
	merged.Hk4Es = newHk4es
	return merged, nil
}

// 除了 Time 和 GachaType 字段都要求相等
func isConflictingRecord(a Record, b Record) bool {
	return a.UigfGachaType != b.UigfGachaType || a.ItemID != b.ItemID || a.Name != b.Name || a.ItemType != b.ItemType || a.RankType != b.RankType || a.ID != b.ID
}

func filterEmptyHk4E(us []*UIGF) (result []*UIGF) {
	for _, u := range us {
		if len(u.Hk4Es) > 0 {
			result = append(result, u)
		}
	}

	return result
}

func validate(data []byte) error {
	schema := gojsonschema.NewStringLoader(schemaStr)
	doc := gojsonschema.NewBytesLoader(data)

	result, err := gojsonschema.Validate(schema, doc)
	if err != nil {
		return err
	}

	if !result.Valid() {
		sb := strings.Builder{}
		n := len(result.Errors())
		for i, desc := range result.Errors() {
			sb.WriteString(" - ")
			sb.WriteString(desc.String())
			if i != n-1 {
				sb.WriteString("\n")
			}
		}
		return fmt.Errorf("%s", sb.String())
	}

	return nil
}

// 将 Hk4Es 切片转换为以 UID 为 Key 的 map
func hk4esToMap(hk4es []Hk4E) map[string]Hk4E {
	uids := make(map[string]Hk4E)
	for _, hk4e := range hk4es {
		uids[hk4e.UID] = hk4e
	}
	return uids
}

var schemaStr = `{
  "type": "object",
  "properties": {
    "info": {
      "type": "object",
      "properties": {
        "export_timestamp": {
          "oneOf": [
            {
              "type": "string"
            },
            {
              "type": "integer"
            }
          ],
          "description": "The timestamp of the export, in seconds"
        },
        "export_app": {
          "type": "string",
          "description": "The name of the application that exported the archive"
        },
        "export_app_version": {
          "type": "string",
          "description": "The version of the app that exported the archive"
        },
        "version": {
          "type": "string",
          "pattern": "^v\\d+\\.\\d+$",
          "description": "The UIGF version of the exported archive, formatted as 'v{major}.{minor}', e.g., v4.0"
        }
      },
      "required": [
        "export_timestamp",
        "export_app",
        "export_app_version",
        "version"
      ]
    },
    "hk4e": {
      "type": "array",
      "items": {
        "type": "object",
        "properties": {
          "uid": {
            "oneOf": [
              {
                "type": "string"
              },
              {
                "type": "integer"
              }
            ],
            "description": "UID"
          },
          "timezone": {
            "type": "integer",
            "description": "Time zone offset"
          },
          "lang": {
            "type": "string",
            "description": "Language code",
            "enum": [
              "de-de",
              "en-us",
              "es-es",
              "fr-fr",
              "id-id",
              "it-it",
              "ja-jp",
              "ko-kr",
              "pt-pt",
              "ru-ru",
              "th-th",
              "tr-tr",
              "vi-vn",
              "zh-cn",
              "zh-tw"
            ]
          },
          "list": {
            "type": "array",
            "items": {
              "type": "object",
              "properties": {
                "uigf_gacha_type": {
                  "type": "string",
                  "description": "UIGF gacha type, used to distinguish between different gacha types that have the same pity calculation",
                  "enum": [
                    "100",
                    "200",
                    "301",
                    "302",
                    "500"
                  ]
                },
                "gacha_type": {
                  "type": "string",
                  "description": "Gacha type, returned by MiHoYo API",
                  "enum": [
                    "100",
                    "200",
                    "301",
                    "302",
                    "400",
                    "500"
                  ]
                },
                "item_id": {
                  "type": "string",
                  "description": "The internal ID of the item",
				  "minLength": 1
                },
                "count": {
                  "type": "string",
                  "description": "The number of items, usually 1, returned by MiHoYo API"
                },
                "time": {
                  "type": "string",
                  "description": "The local time in the timezone of the item being drawn.This MUST BE THE String typed value captured intact from the gacha record webpage WITHOUT ANY CONVERTION TO ANY DATE TYPES. Any conversion of such can cause potential timezone mistakes if the device time zone differs from the server time zone, unless special treatments are applied by individual app devs.",
                  "pattern": "^\\d{4}-\\d{2}-\\d{2} \\d{2}:\\d{2}:\\d{2}$"
                },
                "name": {
                  "type": "string",
                  "description": "The name of the item, returned by MiHoYo API"
                },
                "item_type": {
                  "type": "string",
                  "description": "The type of the item, returned by MiHoYo API"
                },
                "rank_type": {
                  "type": "string",
                  "description": "The rank of the item, returned by MiHoYo API"
                },
                "id": {
                  "type": "string",
                  "description": "The internal ID of the record, returned by MiHoYo API",
                  "maxLength": 19,
                  "minLength": 1,
                  "pattern": "^[0-9]+$"
                }
              },
              "required": [
                "uigf_gacha_type",
                "gacha_type",
                "item_id",
                "time",
                "id"
              ]
            }
          }
        },
        "required": [
          "uid",
          "timezone",
          "list"
        ]
      }
    },
    "hkrpg": {
      "type": "array",
      "items": {
        "type": "object",
        "properties": {
          "uid": {
            "oneOf": [
              {
                "type": "string"
              },
              {
                "type": "integer"
              }
            ],
            "description": "UID"
          },
          "timezone": {
            "type": "integer",
            "description": "Time zone offset"
          },
          "lang": {
            "type": "string",
            "description": "Language code",
            "enum": [
              "de-de",
              "en-us",
              "es-es",
              "fr-fr",
              "id-id",
              "it-it",
              "ja-jp",
              "ko-kr",
              "pt-pt",
              "ru-ru",
              "th-th",
              "tr-tr",
              "vi-vn",
              "zh-cn",
              "zh-tw"
            ]
          },
          "list": {
            "type": "array",
            "items": {
              "type": "object",
              "properties": {
                "gacha_id": {
                  "type": "string",
                  "description": "Gacha Pool ID"
                },
                "gacha_type": {
                  "type": "string",
                  "description": "Gacha type",
                  "enum": [
                    "1",
                    "2",
                    "11",
                    "12",
                    "21",
                    "22"
                  ]
                },
                "item_id": {
                  "type": "string",
                  "description": "The internal ID of the item"
                },
                "count": {
                  "type": "string",
                  "description": "The number of items, usually 1, returned by MiHoYo API"
                },
                "time": {
                  "type": "string",
                  "description": "The local time in the timezone of the item being drawn.This MUST BE THE String typed value captured intact from the gacha record webpage WITHOUT ANY CONVERTION TO ANY DATE TYPES. Any conversion of such can cause potential timezone mistakes if the device time zone differs from the server time zone, unless special treatments are applied by individual app devs.",
                  "pattern": "^\\d{4}-\\d{2}-\\d{2} \\d{2}:\\d{2}:\\d{2}$"
                },
                "name": {
                  "type": "string",
                  "description": "The name of the item, returned by MiHoYo API"
                },
                "item_type": {
                  "type": "string",
                  "description": "The type of the item, returned by MiHoYo API"
                },
                "rank_type": {
                  "type": "string",
                  "description": "The rank of the item, returned by MiHoYo API"
                },
                "id": {
                  "type": "string",
                  "description": "The internal ID of the record, returned by MiHoYo API",
                  "maxLength": 19,
                  "minLength": 1,
                  "pattern": "^[0-9]+$"
                }
              },
              "required": [
                "gacha_type",
                "gacha_id",
                "time",
                "item_id",
                "id"
              ]
            }
          }
        },
        "required": [
          "uid",
          "timezone",
          "list"
        ]
      }
    },
    "nap": {
      "type": "array",
      "items": {
        "type": "object",
        "properties": {
          "uid": {
            "oneOf": [
              {
                "type": "string"
              },
              {
                "type": "integer"
              }
            ],
            "description": "UID"
          },
          "timezone": {
            "type": "integer",
            "description": "Time zone offset"
          },
          "lang": {
            "type": "string",
            "description": "Language code",
            "enum": [
              "de-de",
              "en-us",
              "es-es",
              "fr-fr",
              "id-id",
              "it-it",
              "ja-jp",
              "ko-kr",
              "pt-pt",
              "ru-ru",
              "th-th",
              "tr-tr",
              "vi-vn",
              "zh-cn",
              "zh-tw"
            ]
          },
          "list": {
            "type": "array",
            "items": {
              "type": "object",
              "properties": {
                "gacha_id": {
                  "type": "string",
                  "description": "Gacha Pool ID"
                },
                "gacha_type": {
                  "type": "string",
                  "description": "Gacha type",
                  "enum": [
                    "1",
                    "2",
                    "3",
                    "5"
                  ]
                },
                "item_id": {
                  "type": "string",
                  "description": "The internal ID of the item"
                },
                "count": {
                  "type": "string",
                  "description": "The number of items, usually 1, returned by MiHoYo API"
                },
                "time": {
                  "type": "string",
                  "description": "The local time in the timezone of the item being drawn.This MUST BE THE String typed value captured intact from the gacha record webpage WITHOUT ANY CONVERTION TO ANY DATE TYPES. Any conversion of such can cause potential timezone mistakes if the device time zone differs from the server time zone, unless special treatments are applied by individual app devs.",
                  "pattern": "^\\d{4}-\\d{2}-\\d{2} \\d{2}:\\d{2}:\\d{2}$"
                },
                "name": {
                  "type": "string",
                  "description": "The name of the item, returned by MiHoYo API"
                },
                "item_type": {
                  "type": "string",
                  "description": "The type of the item, returned by MiHoYo API"
                },
                "rank_type": {
                  "type": "string",
                  "description": "The rank of the item, returned by MiHoYo API"
                },
                "id": {
                  "type": "string",
                  "description": "The internal ID of the record, returned by MiHoYo API",
                  "maxLength": 19,
                  "minLength": 1,
                  "pattern": "^[0-9]+$"
                }
              },
              "required": [
                "gacha_type",
                "item_id",
                "time",
                "id"
              ]
            }
          }
        },
        "required": [
          "uid",
          "timezone",
          "list"
        ]
      }
    }
  },
  "required": [
    "info"
  ]
}`
