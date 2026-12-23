package dllist

import (
	"NintendoChannel/common"
	"NintendoChannel/constants"
	"NintendoChannel/v6/info"
	"regexp"
	"strings"
	"time"
	"unicode/utf16"
)

type VideoTable struct {
	ID          uint32
	VideoLength uint16
	TitleID     uint32
	VideoType   uint8
	Unknown     [14]byte
	Unknown2    uint8
	RatingID    uint8
	Unknown3    uint8
	IsNew       uint8
	VideoIndex  uint8
	Unknown4    [2]byte
	Title       [102]uint16
}

type NewVideoTable struct {
	ID          uint32
	VideoLength uint16
	TitleID     uint32
	VideoType   uint8
	Unknown     [14]byte
	Unknown2    uint8
	RatingID    uint8
	Unknown3    uint8
	Title       [102]uint16
}

type PopularVideosTable struct {
	ID          uint32
	VideoLength uint16
	TitleID     uint32
	VideoType   uint8
	_           [15]byte
	RatingID    uint8
	Unknown     uint8
	VideoRank   uint8
	Unknown2    uint8
	Title       [102]uint16
}

var videoTitleSuffix = regexp.MustCompile(`(?i)\s*[-:]?\s*(discovery\s+trailer|teaser\s+trailer|launch\s+trailer|announcement\s+trailer|gameplay\s+trailer|story\s+trailer|info\s+video|tv\s+spot|commercial|overview|gameplay|trailer|teaser|video)\s*$`)

func (l *List) MatchVideos(gameID string, fullTitle string) []info.VideoTable {
	wantCode := strings.ToUpper(strings.TrimSpace(gameID))
	wantName := normalizeTitle(fullTitle)

	rows, err := pool.Query(ctx, constants.GetVideoQueryString(l.language))
	common.CheckError(err)
	defer rows.Close()

	var matched []info.VideoTable
	for rows.Next() {
		var id int
		var queriedTitle string
		var length int
		var videoType uint8
		var dateAdded time.Time
		var vGameID string

		err = rows.Scan(&id, &queriedTitle, &length, &videoType, &dateAdded, &vGameID)
		common.CheckError(err)

		vCode := strings.ToUpper(strings.TrimSpace(vGameID))
		isMatch := len(wantCode) >= 3 && len(vCode) >= 3 && (wantCode == vCode || wantCode[:3] == vCode[:3])
		if !isMatch && wantName != "" {
			firstLine, _, _ := strings.Cut(strings.ReplaceAll(strings.TrimSpace(queriedTitle), "\r\n", "\n"), "\n")
			if normalizeTitle(firstLine) == wantName || normalizeTitle(videoTitleSuffix.ReplaceAllString(firstLine, "")) == wantName {
				isMatch = true
			}
		}
		if isMatch {
			cleanTitle := strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(queriedTitle), "\r\n", " "), "\n", " ")
			var infoTitle [51]uint16
			copy(infoTitle[:50], utf16.Encode([]rune(cleanTitle)))

			matched = append(matched, info.VideoTable{
				ID:          uint32(id),
				VideoType:   videoType,
				Unknown:     [14]byte{},
				RatingID:    9,
				VideoLength: uint16(length),
				Unknown2:    1,
				Title:       infoTitle,
			})
		}
	}

	return matched
}

func (l *List) resolveVideoTitleID(vCode string, queriedTitle string) uint32 {
	cleanCode := strings.ToUpper(strings.TrimSpace(vCode))
	if len(cleanCode) >= 3 {
		for idx := range l.TitleTable {
			t := &l.TitleTable[idx]
			tCode := strings.ToUpper(strings.TrimRight(string(t.TitleID[:]), "\x00"))
			if tCode == cleanCode || (len(tCode) == 4 && len(cleanCode) == 4 && tCode[:3] == cleanCode[:3]) {
				return t.ID
			}
		}
	}

	firstLine, _, _ := strings.Cut(strings.ReplaceAll(strings.TrimSpace(queriedTitle), "\r\n", "\n"), "\n")
	want := normalizeTitle(videoTitleSuffix.ReplaceAllString(firstLine, ""))
	if want == "" {
		want = normalizeTitle(firstLine)
	}
	if want != "" {
		for idx := range l.TitleTable {
			t := &l.TitleTable[idx]
			tMain := decodeUTF16Z(t.TitleName[:])
			tSub := decodeUTF16Z(t.Subtitle[:])
			full := strings.TrimSpace(tMain + " " + tSub)
			if normalizeTitle(full) == want || normalizeTitle(tMain) == want {
				return t.ID
			}
		}
	}

	return 0
}

func (l *List) MakeVideoTable() {
	l.Header.VideoTableOffset = l.GetCurrentSize()

	rows, err := pool.Query(ctx, constants.GetVideoQueryString(l.language))
	common.CheckError(err)

	index := 1
	defer rows.Close()
	for rows.Next() {
		var id int
		var queriedTitle string
		var length int
		var videoType uint8
		var dateAdded time.Time
		var vGameID string

		err = rows.Scan(&id, &queriedTitle, &length, &videoType, &dateAdded, &vGameID)
		common.CheckError(err)

		queriedTitle = strings.TrimSpace(queriedTitle)
		var title [102]uint16
		tempTitle := utf16.Encode([]rune(queriedTitle))
		copy(title[:], tempTitle)

		fiveDaysAfterAdded := dateAdded.AddDate(0, 0, 5)
		isNew := uint8(0)
		if time.Now().Before(fiveDaysAfterAdded) {
			isNew = 1
		}

		l.VideoTable = append(l.VideoTable, VideoTable{
			ID:          uint32(id),
			VideoLength: uint16(length),
			TitleID:     l.resolveVideoTitleID(vGameID, queriedTitle),
			VideoType:   videoType,
			Unknown:     [14]byte{},
			Unknown2:    0,
			RatingID:    9,
			Unknown3:    1,
			IsNew:       isNew,
			VideoIndex:  uint8(index),
			Unknown4:    [2]byte{222, 222},
			Title:       title,
		})
		index++
	}

	l.Header.NumberOfVideoTables = uint32(len(l.VideoTable))
}

func (l *List) MakeNewVideoTable() {
	l.Header.NewVideoTableOffset = l.GetCurrentSize()

	rows, err := pool.Query(ctx, constants.GetVideoQueryString(l.language))
	common.CheckError(err)

	defer rows.Close()
	for rows.Next() {
		var id int
		var queriedTitle string
		var length int
		var videoType uint8
		var vGameID string

		err = rows.Scan(&id, &queriedTitle, &length, &videoType, nil, &vGameID)
		common.CheckError(err)

		queriedTitle = strings.TrimSpace(queriedTitle)
		var title [102]uint16
		tempTitle := utf16.Encode([]rune(queriedTitle))
		copy(title[:], tempTitle)

		l.NewVideoTable = append(l.NewVideoTable, NewVideoTable{
			ID:          uint32(id),
			VideoLength: uint16(length),
			TitleID:     l.resolveVideoTitleID(vGameID, queriedTitle),
			VideoType:   videoType,
			Unknown:     [14]byte{},
			Unknown2:    0,
			RatingID:    9,
			Unknown3:    1,
			Title:       title,
		})
	}

	l.Header.NumberOfNewVideoTables = uint32(len(l.NewVideoTable))
}

func (l *List) MakePopularVideoTable() {
	l.Header.PopularVideoTableOffset = l.GetCurrentSize()

	rows, err := pool.Query(ctx, constants.GetVideoQueryString(l.language))
	common.CheckError(err)

	defer rows.Close()
	for rows.Next() {
		var id int
		var queriedTitle string
		var length int
		var videoType uint8
		var vGameID string

		err = rows.Scan(&id, &queriedTitle, &length, &videoType, nil, &vGameID)
		common.CheckError(err)

		queriedTitle = strings.TrimSpace(queriedTitle)
		var title [102]uint16
		tempTitle := utf16.Encode([]rune(queriedTitle))
		copy(title[:], tempTitle)

		l.PopularVideosTable = append(l.PopularVideosTable, PopularVideosTable{
			ID:          uint32(id),
			VideoLength: uint16(length),
			TitleID:     l.resolveVideoTitleID(vGameID, queriedTitle),
			VideoType:   videoType,
			RatingID:    9,
			Unknown:     1,
			VideoRank:   1,
			Unknown2:    222,
			Title:       title,
		})
	}

	l.Header.NumberOfPopularVideoTables = uint32(len(l.PopularVideosTable))
}
