package dllist

import (
	"NintendoChannel/common"
	"NintendoChannel/constants"
	"NintendoChannel/v6/info"
	"bytes"
	"encoding/xml"
	"fmt"
	"hash/crc32"
	"os"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf16"

	"github.com/kaitai-io/kaitai_struct_go_runtime/kaitai"
)

type DemoTable struct {
	ID            uint32
	Title         [31]uint16
	Subtitle      [31]uint16
	TitleID       uint32
	CompanyOffset uint32
	RemovalYear   uint16
	RemovalMonth  uint8
	RemovalDay    uint8
	Unknown       uint32
	RatingID      uint8
	IsNew         uint8
	NewTagIndex   uint8
	_             [205]byte
}

type DemoEntry struct {
	ID       uint32 `xml:"id,attr"`
	Title    string `xml:"title,attr"`
	Subtitle string `xml:"subtitle,attr"`
	TitleID  uint32 `xml:"titleid,attr"`
	Company  string `xml:"company,attr"`
	RatingID uint8  `xml:"rating,attr"`
	New      bool   `xml:"new,attr"`
	Expiration string `xml:"expiration,attr"`
}

func removalDate(expiration string) (uint16, uint8, uint8, error) {
	if expiration == "" {
		return 0xFFFF, 0xFF, 0xFF, nil
	}
	date, err := time.Parse("1/2/06", expiration)
	if err != nil {
		date, err = time.Parse("1/2/2006", expiration)
	}
	if err != nil {
		return 0, 0, 0, err
	}
	return uint16(date.Year()), uint8(date.Month()), uint8(date.Day()), nil
}

const demosPath = "v6/info/demos.xml"

// RegionalDemos is filled from demos.xml by PopulateDemos.
var RegionalDemos = map[constants.Region][]DemoEntry{}

var demoRegions = map[string]constants.Region{
	"USA":    constants.NTSC,
	"Europe": constants.PAL,
	"Japan":  constants.Japan,
}

func loadDemos() {
	data, err := os.ReadFile(demosPath)
	common.CheckError(err)

	var doc struct {
		Regions []struct {
			Name  string      `xml:"name,attr"`
			Demos []DemoEntry `xml:"demo"`
		} `xml:"region"`
	}
	common.CheckError(xml.Unmarshal(data, &doc))

	for _, r := range doc.Regions {
		region, ok := demoRegions[r.Name]
		if !ok {
			common.CheckError(fmt.Errorf("%s: unknown region %q", demosPath, r.Name))
		}
		RegionalDemos[region] = r.Demos
	}
}

// Limits built into the Nintendo Channel, go over either one and DS Download doesn't show.
const (
	maxDemosPerList  = 30
	maxDemosPerTitle = 5
)

func PopulateDemos() {
	loadDemos()

	dl := NewNinchDllist()
	err := dl.Read(kaitai.NewStream(bytes.NewReader(constants.DLList)), nil, dl)
	common.CheckError(err)

	origDemos, err := dl.DemosTable()
	common.CheckError(err)

	for _, entries := range RegionalDemos {
		for idx := range entries {
			e := &entries[idx]
			if e.Title != "" {
				continue
			}
			found := false
			for _, d := range origDemos {
				if d.Id != e.ID {
					continue
				}
				found = true
				e.Title, e.Subtitle = strings.TrimRight(d.Title, "\x00"), strings.TrimRight(d.Subtitle, "\x00")
				if e.RatingID == 0 {
					e.RatingID = d.RatingId
				}
				break
			}
			if !found {
				common.CheckError(fmt.Errorf("unknown title %d", e.ID))
			}
		}
	}

	origIDByKey := map[string]uint32{}
	for _, d := range origDemos {
		key := normalizeTitle(strings.TrimSpace(d.Title + " " + d.Subtitle))
		if key != "" {
			origIDByKey[key] = d.Id
		}
	}

	crcTable := crc32.MakeTable(crc32.IEEE)
	for region, entries := range RegionalDemos {
		for idx := range entries {
			if entries[idx].ID != 0 {
				continue
			}
			full := strings.TrimSpace(entries[idx].Title + " " + entries[idx].Subtitle)
			if id, ok := origIDByKey[normalizeTitle(full)]; ok {
				entries[idx].ID = id
			} else {
				entries[idx].ID = crc32.Checksum([]byte(fmt.Sprintf("%d:%s", region, full)), crcTable)
			}
		}
		if len(entries) > maxDemosPerList {
			entries = entries[:maxDemosPerList]
		}
		RegionalDemos[region] = entries
	}
}

func decodeUTF16Z(u []uint16) string {
	n := 0
	for n < len(u) && u[n] != 0 {
		n++
	}
	return string(utf16.Decode(u[:n]))
}

func (l *List) findTitleForDemo(demo DemoEntry) *TitleTable {
	combined := strings.TrimSpace(demo.Title + " " + demo.Subtitle)
	stripped := demoSuffix.ReplaceAllString(combined, "")
	baseStripped := demoSuffix.ReplaceAllString(strings.TrimSpace(demo.Title), "")

	candidates := []string{
		normalizeTitle(combined),
		normalizeTitle(stripped),
		normalizeTitle(demo.Title),
		normalizeTitle(baseStripped),
	}

	var fallback *TitleTable
	for idx := range l.TitleTable {
		t := &l.TitleTable[idx]
		if demo.TitleID != 0 && t.ID == demo.TitleID {
			return t
		}
		tName := strings.TrimSpace(decodeUTF16Z(t.TitleName[:]) + " " + decodeUTF16Z(t.Subtitle[:]))
		tBase := decodeUTF16Z(t.TitleName[:])
		nFull := normalizeTitle(tName)
		nBase := normalizeTitle(tBase)

		matched := false
		for _, want := range candidates {
			if want != "" && (nFull == want || nBase == want) {
				matched = true
				break
			}
		}
		if matched {
			if t.TitleType == constants.NintendoDS || t.TitleType == constants.NintendoDSi || t.TitleType == constants.NintendoDSiWare {
				return t
			}
			if fallback == nil {
				fallback = t
			}
		}
	}
	return fallback
}

func (l *List) companyOffsetByName(name string) uint32 {
	offset := l.Header.CompanyTableOffset
	for i, company := range activeCompanies {
		if normCompanyName(company.Name) == normCompanyName(name) {
			return l.Header.CompanyTableOffset + 128*uint32(i)
		}
		if company.Name == "Nintendo" {
			offset = l.Header.CompanyTableOffset + 128*uint32(i)
		}
	}
	return offset
}

func (l *List) MakeDemoTable() {
	l.Header.DemoTableOffset = l.GetCurrentSize()

	for _, demo := range RegionalDemos[l.region] {
		var title [31]uint16
		tempTitle := utf16.Encode([]rune(demo.Title))
		copy(title[:], tempTitle)

		var subtitle [31]uint16
		tempSubtitle := utf16.Encode([]rune(demo.Subtitle))
		copy(subtitle[:], tempSubtitle)

		titleID := demo.TitleID
		ratingID := demo.RatingID
		companyOffset := l.companyOffsetByName("Nintendo")

		if matched := l.findTitleForDemo(demo); matched != nil {
			titleID = matched.ID
			if matched.RatingID != 0 {
				ratingID = matched.RatingID
			}
			if matched.CompanyOffset != 0 {
				companyOffset = matched.CompanyOffset
			}
		}
		if demo.Company != "" {
			companyOffset = l.companyOffsetByName(demo.Company)
		}
		var isNew uint8
		if demo.New {
			isNew = 1
		}
		if ratingID < 8 {
			ratingID = 8
		}
		year, month, day, err := removalDate(demo.Expiration)
		common.CheckError(err)

		l.DemoTable = append(l.DemoTable, DemoTable{
			ID:            demo.ID,
			Title:         title,
			Subtitle:      subtitle,
			TitleID:       titleID,
			CompanyOffset: companyOffset,
			RemovalYear:   year,
			RemovalMonth:  month,
			RemovalDay:    day,
			IsNew:         isNew,
			RatingID:      ratingID,
		})
	}

	l.Header.NumberOfDemoTables = uint32(len(l.DemoTable))
}

var demoSuffix = regexp.MustCompile(`(?i)(\s*[-:&]?\s*\b(demo|trial)\b.*|\s*\([^)]*\)|\s*-\s*(anagrams|crosswords|wordsearch).*|\s*theater\s*|\s*(cleaning|gift fossil|lasagna|mac & cheese|pots de crème|roasted red potatoes).*)$`)

func normalizeTitle(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}

func MatchDemos(region constants.Region, titleID uint32, gameTitle string) []info.DemoTable {
	want := normalizeTitle(gameTitle)
	if want == "" && titleID == 0 {
		return nil
	}

	var matches []info.DemoTable
	for _, demo := range RegionalDemos[region] {
		combined := strings.TrimSpace(demo.Title + " " + demo.Subtitle)
		stripped := demoSuffix.ReplaceAllString(combined, "")
		baseStripped := demoSuffix.ReplaceAllString(strings.TrimSpace(demo.Title), "")

		idMatch := titleID != 0 && demo.TitleID == titleID
		nameMatch := want != "" && (normalizeTitle(combined) == want || normalizeTitle(stripped) == want || normalizeTitle(demo.Title) == want || normalizeTitle(baseStripped) == want)
		if !idMatch && !nameMatch {
			continue
		}

		var entry info.DemoTable
		entry.ID = demo.ID
		copy(entry.Title[:], utf16.Encode([]rune(demo.Title)))
		copy(entry.Subtitle[:], utf16.Encode([]rune(demo.Subtitle)))
		matches = append(matches, entry)
		if len(matches) == maxDemosPerTitle {
			break
		}
	}

	return matches
}
