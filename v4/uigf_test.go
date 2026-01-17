package v4

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

var (
	goodNames  []string
	badNames   []string
	emptyNames []string

	langs = []string{
		"de-de", "en-us", "es-es", "fr-fr", "id-id", "it-it", "ja-jp", "ko-kr",
		"pt-pt", "ru-ru", "th-th", "tr-tr", "vi-vn", "zh-cn", "zh-tw",
	}
)

func TestMain(m *testing.M) {
	log.SetFlags(log.Lshortfile | log.Ldate | log.Ltime)

	var err error
	goodNames, err = filepath.Glob("testdata/uigf_good*.json")
	if err != nil {
		log.Fatalln("failed globbing:", err)
	}

	badNames, err = filepath.Glob("testdata/uigf_bad*.json")
	if err != nil {
		log.Fatalln("failed globbing:", err)
	}

	emptyNames, err = filepath.Glob("testdata/uigf_good_empty*.json")
	if err != nil {
		log.Fatalln("failed globbing:", err)
	}

	os.Exit(m.Run())
}

func TestUnmarshalGoods(t *testing.T) {
	for _, tt := range goodNames {
		t.Run(tt, func(t *testing.T) {
			data, err := os.ReadFile(tt)
			assert.NoError(t, err)

			var u UIGF
			err = Unmarshal(data, &u)
			assert.NoError(t, err)
			assert.Equal(t, VERSION, u.Info.Version)
			if !strings.Contains(tt, "empty") {
				for i, h := range u.Hk4Es {
					t.Run(fmt.Sprintf("test-hk4e#%d", i), func(t *testing.T) {
						assert.Contains(t, langs, h.Lang)
						assert.GreaterOrEqual(t, len(h.UID), 1)
					})
				}
			} else {
				assert.Empty(t, u.Hk4Es)
			}
		})
	}
}

func TestUnmarshalBads(t *testing.T) {
	for _, tt := range badNames {
		t.Run(tt, func(t *testing.T) {
			data, err := os.ReadFile(tt)
			assert.NoError(t, err)

			var u UIGF
			err = Unmarshal(data, &u)
			assert.Error(t, err)
			log.Println(err)
		})
	}
}

func TestMarshalGoods(t *testing.T) {
	tests := []UIGF{
		{
			Info: Info{
				ExportTimestamp:  1672531201,
				ExportApp:        "go-genshin",
				ExportAppVersion: "0.1.1",
				Version:          "v4.0",
			},
			Hk4Es: []Hk4E{
				{
					UID:      "100000001",
					Timezone: 8,
					Lang:     "zh-cn",
					Records: []Record{
						{
							UigfGachaType: "100",
							GachaType:     "100",
							ItemID:        "2001",
							Time:          "2024-01-01 12:00:00",
							Name:          "Test Character",
							ItemType:      "角色",
							RankType:      "5",
							ID:            "1",
						},
					},
				},
			},
		},
	}

	for i, tt := range tests {
		t.Run(fmt.Sprintf("case-%d", i), func(t *testing.T) {
			data, err := Marshal(&tt)
			assert.NoError(t, err)

			var u UIGF
			err = Unmarshal(data, &u)
			assert.NoError(t, err)
			assert.Equal(t, tt, u)
		})
	}
}

func TestMarshalBads(t *testing.T) {
	tests := []UIGF{
		{
			Info: Info{
				ExportTimestamp:  1672531201,
				ExportApp:        "go-genshin",
				ExportAppVersion: "0.1.1",
				Version:          "v4.0",
			},
			Hk4Es: []Hk4E{
				{
					UID:      "100000001",
					Timezone: 8,
					Lang:     "zh-cn",
					Records: []Record{
						{
							UigfGachaType: "100",
							GachaType:     "100",
							Time:          "2024-01-01 12:00:00",
							Name:          "Test Character",
							ItemType:      "角色",
							RankType:      "5",
							ID:            "1",
						},
					},
				},
			},
		},
	}

	for i, tt := range tests {
		t.Run(fmt.Sprintf("case-%d", i), func(t *testing.T) {
			_, err := Marshal(&tt)
			assert.Error(t, err)
			log.Println("err:", err)
		})
	}
}

func TestMergeGood(t *testing.T) {
	us := []*UIGF{}
	for _, name := range goodNames {
		data, err := os.ReadFile(name)
		assert.NoError(t, err)

		var u UIGF
		err = Unmarshal(data, &u)
		assert.NoError(t, err)
		us = append(us, &u)
	}

	merged, err := Merge(us...)
	assert.NoError(t, err)
	assert.NotNil(t, merged)
	assert.Equal(t, us[0].Info, merged.Info)

	for _, hs := range merged.Hk4Es {
		assert.Contains(t, langs, hs.Lang)
		assert.NotEqual(t, hs.UID, "")
		assert.NotEqual(t, hs.Timezone, "")
		assert.NotNil(t, hs.Records)
		assert.NotEqual(t, 0, len(hs.Records))
		records := hs.Records
		// 确保无重复记录
		for i, r := range records {
			t.Run(fmt.Sprintf("no-dup-%d", i), func(t *testing.T) {
				index := slices.IndexFunc(records, func(e Record) bool {
					return e.ID == r.ID
				})
				assert.Equal(t, i, index)
			})
		}
	}

	for i, u := range us {
		t.Run(fmt.Sprintf("Hk4E-%d", i), func(t *testing.T) {
			for _, h := range u.Hk4Es {
				// 确保每个 UID 都合并
				index := slices.IndexFunc(merged.Hk4Es, func(e Hk4E) bool {
					return e.UID == h.UID
				})
				assert.NotEqual(t, -1, index)

				if index != -1 {
					// 确保 UID 的每个记录都合并
					for j, r := range h.Records {
						t.Run(fmt.Sprintf("Record-%d", j), func(t *testing.T) {
							index1 := slices.IndexFunc(merged.Hk4Es[index].Records, func(e Record) bool {
								return e.ID == r.ID
							})
							assert.NotEqual(t, -1, index1)
							assert.NotEqual(t, true, isConflictingRecord(r, merged.Hk4Es[index].Records[index1]))
						})
					}
				}
			}
		})
	}
}

func TestMergeEmpty(t *testing.T) {
	us := []*UIGF{}
	for _, name := range emptyNames {
		data, err := os.ReadFile(name)
		assert.NoError(t, err)

		var u UIGF
		err = Unmarshal(data, &u)
		assert.NoError(t, err)
		us = append(us, &u)
	}

	assert.NotEmpty(t, us)

	merged, err := Merge(us...)
	assert.NoError(t, err)
	assert.Equal(t, VERSION, merged.Info.Version)
	assert.Empty(t, merged.Hk4Es)
}

func TestMergeNon(t *testing.T) {
	us := []*UIGF{}

	merged, err := Merge(us...)
	assert.Error(t, err)
	assert.Nil(t, merged)
}

func TestMergeMismatchedVersion(t *testing.T) {
	us := []*UIGF{}
	for i, name := range goodNames {
		data, err := os.ReadFile(name)
		assert.NoError(t, err)

		var u UIGF
		err = Unmarshal(data, &u)
		assert.NoError(t, err)
		u.Info.Version += strconv.FormatInt(int64(i), 10)
		us = append(us, &u)
	}

	merged, err := Merge(us...)
	if (assert.Error(t, err)) {
		log.Println(err)
	}
	assert.Nil(t, merged)
}

func TestMergeConflictingRecordRankType(t *testing.T) {
	us := []*UIGF{}
	names := []string{goodNames[0], goodNames[0]}
	for i, name := range names {
		data, err := os.ReadFile(name)
		assert.NoError(t, err)

		var u UIGF
		err = Unmarshal(data, &u)
		assert.NoError(t, err)
		u.Hk4Es[0].Records[0].RankType += strconv.FormatInt(int64(i), 10)
		us = append(us, &u)
	}

	merged, err := Merge(us...)
	assert.Error(t, err)
	log.Println(err)
	assert.Nil(t, merged)
}

func TestMergeConflictingRecordItemType(t *testing.T) {
	us := []*UIGF{}
	names := []string{goodNames[0], goodNames[0]}
	for i, name := range names {
		data, err := os.ReadFile(name)
		assert.NoError(t, err)

		var u UIGF
		err = Unmarshal(data, &u)
		assert.NoError(t, err)
		u.Hk4Es[0].Records[0].ItemType += strconv.FormatInt(int64(i), 10)
		us = append(us, &u)
	}

	merged, err := Merge(us...)
	assert.Error(t, err)
	log.Println(err)
	assert.Nil(t, merged)
}

func TestMergeConflictingRecordIName(t *testing.T) {
	us := []*UIGF{}
	names := []string{goodNames[0], goodNames[0]}
	for i, name := range names {
		data, err := os.ReadFile(name)
		assert.NoError(t, err)

		var u UIGF
		err = Unmarshal(data, &u)
		assert.NoError(t, err)
		u.Hk4Es[0].Records[0].Name += strconv.FormatInt(int64(i), 10)
		us = append(us, &u)
	}

	merged, err := Merge(us...)
	assert.Error(t, err)
	log.Println(err)
	assert.Nil(t, merged)
}

func TestMergeConflictingRecordItemID(t *testing.T) {
	us := []*UIGF{}
	names := []string{goodNames[0], goodNames[0]}
	for i, name := range names {
		data, err := os.ReadFile(name)
		assert.NoError(t, err)

		var u UIGF
		err = Unmarshal(data, &u)
		assert.NoError(t, err)
		u.Hk4Es[0].Records[0].ItemID += strconv.FormatInt(int64(i), 10)
		us = append(us, &u)
	}

	merged, err := Merge(us...)
	assert.Error(t, err)
	log.Println(err)
	assert.Nil(t, merged)
}

func TestMergeConflictingUigfGachaType(t *testing.T) {
	us := []*UIGF{}
	names := []string{goodNames[0], goodNames[0]}
	for i, name := range names {
		data, err := os.ReadFile(name)
		assert.NoError(t, err)

		var u UIGF
		err = Unmarshal(data, &u)
		assert.NoError(t, err)
		u.Hk4Es[0].Records[0].UigfGachaType += strconv.FormatInt(int64(i), 10)
		us = append(us, &u)
	}

	merged, err := Merge(us...)
	assert.Error(t, err)
	log.Println(err)
	assert.Nil(t, merged)
}
