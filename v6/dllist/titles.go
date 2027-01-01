package dllist

import (
	"NintendoChannel/constants"
	"NintendoChannel/gametdb"
	"NintendoChannel/v6/info"
	"encoding/binary"
	"encoding/hex"
	"encoding/xml"
	"hash/crc32"
	"math"
	"slices"
	"strconv"
	"os"
	"strings"
	"sync"
	"unicode/utf16"

	"github.com/mitchellh/go-wordwrap"
)

// CompanyTable represents a company in the dllist.bin
type CompanyTable struct {
	CompanyID     uint32
	DeveloperName [31]uint16
	PublisherName [31]uint16
}

type TitleTable struct {
	ID                         uint32
	TitleID                    [4]byte
	TitleType                  constants.TitleType
	Genre                      [3]byte
	CompanyOffset              uint32
	ReleaseYear                uint16
	ReleaseMonth               uint8
	ReleaseDay                 uint8
	RatingID                   uint8
	WithFriendsFemaleSecondRow uint8
	WithFriendsFemaleFirstRow  uint8
	WithFriendsMaleSecondRow   uint8
	WithFriendsMaleFirstRow    uint8
	WithFriendsAllSecondRow    uint8
	WithFriendsAllFirstRow     uint8
	HardcoreFemaleSecondRow    uint8
	HardcoreFemaleFirstRow     uint8
	HardcoreMaleSecondRow      uint8
	HardcoreMaleFirstRow       uint8
	HardcoreAllSecondRow       uint8
	HardcoreAllFirstRow        uint8
	GamersFemaleSecondRow      uint8
	GamersFemaleFirstRow       uint8
	GamersMaleSecondRow        uint8
	GamersMaleFirstRow         uint8
	GamersAllSecondRow         uint8
	GamersAllFirstRow          uint8
	OtherFlags                 uint8
	Unknown7                   [4]byte
	Unknown8                   uint32
	MedalType                  constants.Medal
	Unknown9                   uint8
	TitleName                  [31]uint16
	Subtitle                   [31]uint16
	ShortTitle                 [31]uint16
}

type resolvedCompany struct {
	Code string
	Name string
	ID   uint32
}

var activeCompanies []resolvedCompany

func normCompanyName(s string) string {
	low := strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	for _, r := range low {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func canonicalPublisher(raw string) string {
	n := normCompanyName(raw)
	aliases := map[string]string{
		"505games": "505 Games",
		"505gamestreet": "505 Games",
		"thegamefactory": "The Game Factory",
		"gamefactory": "The Game Factory",
		"jaleco": "JALECO",
		"jalecoentertainment": "JALECO",
		"jalecojalecoentertainment": "JALECO",
		"marvelousentertainment": "Marvelous Entertainment, USA Inc.",
		"marvelousentertainmentvicto": "Marvelous Entertainment, USA Inc.",
		"marvelousentertainmentvictor": "Marvelous Entertainment, USA Inc.",
		"marvelousinteractive": "Marvelous Entertainment, USA Inc.",
		"namcobandaigames": "Namco Bandai",
		"namcobandai": "Namco Bandai",
		"namco": "Namco Bandai",
		"bandai": "Namco Bandai",
		"nbgi": "Namco Bandai",
		"sega": "SEGA",
		"snkplaymore": "SNK PLAYMORE USA",
		"snk": "SNK PLAYMORE USA",
		"squareenix": "Square Enix",
		"enix": "Square Enix",
		"square": "Square Enix",
		"warnerbrosinteractiveentertainment": "WB Games",
		"warnerbros": "WB Games",
		"wbgames": "WB Games",
		"dkgames": "DK-Games",
		"frontier": "Frontier Developments Ltd.",
		"southpeakgames": "Southpeak Games",
		"twotribes": "Two Tribes",
	}
	if target, ok := aliases[n]; ok {
		return target
	}
	for k, target := range aliases {
		if len(k) >= 4 && strings.Contains(n, k) {
			return target
		}
	}
	return raw
}

func buildResolvedCompanies() []resolvedCompany {
	codeByNorm := make(map[string]string)
	for _, c := range gametdb.WiiTDB.Companies.Companies {
		codeByNorm[normCompanyName(c.Name)] = c.Code
	}
	codeByNorm["nintendo"] = "01"
	codeByNorm["capcom"] = "08"
	codeByNorm["konami"] = "A4"
	codeByNorm["sega"] = "8P"
	codeByNorm["ubisoft"] = "41"
	codeByNorm["electronicarts"] = "69"
	codeByNorm["activision"] = "52"
	codeByNorm["activisionblizzard"] = "52"
	codeByNorm["thq"] = "78"
	codeByNorm["squareenix"] = "GD"
	codeByNorm["namcobandai"] = "AF"
	codeByNorm["atari"] = "70"
	codeByNorm["midway"] = "5D"
	codeByNorm["lucasarts"] = "64"
	codeByNorm["disneyinteractivestudios"] = "4Q"
	codeByNorm["wbgames"] = "WR"
	codeByNorm["bethesdasoftworks"] = "4Z"
	codeByNorm["taketwointeractivegametek"] = "54"
	codeByNorm["2kgames"] = "54"
	codeByNorm["2ksports"] = "54"
	codeByNorm["2kplay"] = "54"
	codeByNorm["505games"] = "GT"
	codeByNorm["majescoentertainment"] = "5G"
	codeByNorm["d3publisher"] = "5Z"
	codeByNorm["deepsilver"] = "KM"
	codeByNorm["xseedgames"] = "XS"
	codeByNorm["nisamerica"] = "CB"
	codeByNorm["atlususainc"] = "EB"
	codeByNorm["tecmo"] = "9B"
	codeByNorm["koeicorporation"] = "C8"
	codeByNorm["tecmokoeigamescoltd"] = "C8"
	codeByNorm["hudsonentertainmentinc"] = "18"
	codeByNorm["taito"] = "C0"
	codeByNorm["snkplaymoreusa"] = "7N"
	codeByNorm["natsumeinc"] = "E9"
	codeByNorm["marvelousentertainmentusainc"] = "99"
	codeByNorm["popcapgamesinc"] = "4Z"
	codeByNorm["gameloft"] = "VN"
	codeByNorm["telltalegames"] = "TT"
	codeByNorm["wayforward"] = "WF"
	codeByNorm["nicalisinc"] = "NC"
	codeByNorm["shinenmultimedia"] = "SM"
	codeByNorm["2dboy"] = "2D"

	var names []string
	if raw, err := os.ReadFile("v6/info/publishers.xml"); err == nil {
		var doc struct {
			Publishers []string `xml:"publisher"`
		}
		if xml.Unmarshal(raw, &doc) == nil {
			for _, line := range doc.Publishers {
				name := strings.TrimSpace(line)
				if name != "" {
					names = append(names, name)
				}
			}
		}
	} else {
		for _, c := range gametdb.WiiTDB.Companies.Companies {
			names = append(names, strings.TrimSpace(c.Name))
		}
	}

	slices.SortFunc(names, func(a, b string) int {
		la, lb := strings.ToLower(a), strings.ToLower(b)
		if la != lb {
			return strings.Compare(la, lb)
		}
		return strings.Compare(a, b)
	})

	var out []resolvedCompany
	for i, name := range names {
		code := codeByNorm[normCompanyName(name)]
		var id uint32
		if len(code) == 2 {
			if parsed, err := strconv.ParseUint(hex.EncodeToString([]byte(code)), 16, 32); err == nil {
				id = uint32(parsed)
			}
		}
		if id == 0 {
			id = uint32(0x8000 + i)
		}
		out = append(out, resolvedCompany{Code: code, Name: name, ID: id})
	}
	return out
}

func (l *List) MakeCompaniesTable() {
	l.Header.CompanyTableOffset = l.GetCurrentSize()
	activeCompanies = buildResolvedCompanies()

	for _, company := range activeCompanies {
		var finalDeveloperName [31]uint16
		developerName := utf16.Encode([]rune(company.Name))
		copy(finalDeveloperName[:30], developerName)

		table := CompanyTable{
			CompanyID:     company.ID,
			DeveloperName: finalDeveloperName,
			PublisherName: finalDeveloperName,
		}

		l.CompaniesTable = append(l.CompaniesTable, table)
	}

	l.Header.NumberOfCompanyTables = uint32(len(l.CompaniesTable))
}

var langaugeToLocale = map[constants.Language]string{
	constants.Japanese:            "JA",
	constants.English:             "EN",
	constants.German:              "DE",
	constants.French:              "FR",
	constants.Spanish:             "ES",
	constants.Italian:             "IT",
	constants.Dutch:               "NL",
	constants.BrazilianPortuguese: "PTBR",
}

var regionToGameTDB = map[constants.Region]string{
	constants.NTSC:  "NTSC-U",
	constants.PAL:   "PAL",
	constants.Japan: "NTSC-J",
}

// Titles that are always listed, whatever their region letter.
var whitelistIDs = map[string]bool{
	"HACA": true, // Mii Channel
	"HABA": true, // Wii Shop Channel
	"AX8A": true, // Dr. Mario: Miracle Cure (3DS)
}

var regionToCodeTDB = map[constants.Region]byte{
	constants.NTSC:  'E',
	constants.PAL:   'P',
	constants.Japan: 'J',
}

var gameTDBRatingToRatingID = map[string]map[string]uint8{
	"CERO": {
		"A": 8,
		"B": 9,
		"C": 10,
		"D": 11,
		"Z": 12,
	},
	"ESRB": {
		// For some reason GameTDB has EC as 3 for some titles
		"3":    8,
		"EC":   8,
		"E":    9,
		"E10+": 10,
		"T":    11,
		"M":    12,
	},
	"PEGI": {
		"3":  8,
		"4":  8,
		"6":  9,
		"7":  9,
		"12": 10,
		"15": 11,
		"16": 11,
		"18": 12,
	},
}

var (
	blacklistOnce sync.Once
	blacklistIDs  map[string]bool
)

func loadBlacklist() {
	blacklistIDs = make(map[string]bool)
	data, err := os.ReadFile("v6/info/blacklist.xml")
	if err != nil {
		return
	}
	var doc struct {
		Games []struct {
			ID string `xml:"id,attr"`
		} `xml:"game"`
	}
	if xml.Unmarshal(data, &doc) != nil {
		return
	}
	for _, g := range doc.Games {
		line := strings.ToUpper(strings.TrimSpace(g.ID))
		if line != "" {
			blacklistIDs[line] = true
		}
	}
}

func isBlacklisted(gameID string) bool {
	blacklistOnce.Do(loadBlacklist)
	id := strings.ToUpper(strings.TrimSpace(gameID))
	return blacklistIDs[id] || (len(id) >= 4 && blacklistIDs[id[:4]])
}

func (l *List) MakeTitleTable() {
	l.Header.TitleTableOffset = l.GetCurrentSize()

	// Wii
	l.GenerateTitleStruct(&gametdb.WiiTDB.Games, constants.Wii)
	// DS
	l.GenerateTitleStruct(&gametdb.DSTDB.Games, constants.NintendoDS)
	// 3DS
	l.GenerateTitleStruct(&gametdb.ThreeDSTDB.Games, constants.NintendoThreeDS)

	l.Header.NumberOfTitleTables = uint32(len(l.TitleTable))
}

func (l *List) GenerateTitleStruct(games *[]gametdb.Game, defaultTitleType constants.TitleType) {
	// Internally only created once, but it doesn't hurt to have it on the stack.
	// Required for generating a unique checksum for title ids.
	crcTable := crc32.MakeTable(crc32.IEEE)

	for _, game := range *games {
		if game.Locale == nil {
			// Game doesn't exist for this region?
			// Whatever the reason is, we have no metadata to use.
			continue
		}

		whitelisted := len(game.ID) >= 4 && whitelistIDs[game.ID[:4]]

		if game.Region == regionToGameTDB[l.region] || game.Region == "ALL" || whitelisted {
			titleType := defaultTitleType
			if game.Type != "" {
				if mapped, ok := constants.TitleTypeMap[game.Type]; ok && mapped != 0 {
					titleType = mapped
				}
				if defaultTitleType == constants.NintendoThreeDS && strings.HasPrefix(game.Type, "VC-") {
					titleType = constants.ThreeDSDownload
				}
			}
			// (Sketch) The first locale will always be English from what I have observed
			title := game.Locale[0].Title
			fullTitle := game.Locale[0].Title
			synopsis := game.Locale[0].Synopsis
			for _, locale := range game.Locale {
				if locale.Language == langaugeToLocale[l.language] {
					if game.Type != "" {
						title = locale.Title
						fullTitle = locale.Title
						synopsis = locale.Synopsis
					}
				}
			}

			// We will not include mods, GameCube games, demos, DS Download Stations, or Pokemon distributions
			if game.Type == "CUSTOM" || game.Type == "GameCube" || game.Type == "Homebrew" ||
				strings.Contains(title, "(Demo)") || strings.Contains(title, "Download") ||
				strings.Contains(title, "Distribution") || strings.Contains(title, "DSi XL") ||
				strings.Contains(title, "Exclusive") || strings.Contains(title, "Toys R Us") ||
				strings.Contains(title, "GameStop") || strings.Contains(title, "Target") ||
				strings.Contains(title, "Best Buy") || strings.Contains(title, "Walmart") ||
				strings.Contains(title, "Limited Edition") || strings.Contains(title, "Collector's Edition") ||
				strings.Contains(title, "(Beta)") || strings.Contains(title, "Relay") ||
				slices.Contains(constants.DevAppIDs, game.ID[:4]) {
				continue
			}

			if game.ID[3] != regionToCodeTDB[l.region] && !whitelisted {
				continue
			}

			if isBlacklisted(game.ID) {
				continue
			}

			var titleID [4]byte
			copy(titleID[:], game.ID)

			// Wii, DS and 3DS games may share the same IDs are one another. XOR to avoid conflict.
			id := crc32.Checksum([]byte(game.ID), crcTable)
			if defaultTitleType == constants.NintendoDS {
				id ^= 0x22222222
			} else if defaultTitleType == constants.NintendoThreeDS {
				id ^= 0x33333333
			}

			var releaseYear uint16 = 0xFFFF
			if game.ReleaseDate.Year != "" {
				temp, _ := strconv.ParseUint(game.ReleaseDate.Year, 10, 32)
				releaseYear = uint16(temp)
			}

			var releaseMonth uint8 = 0xFF
			if game.ReleaseDate.Month != "" {
				temp, _ := strconv.ParseUint(game.ReleaseDate.Month, 10, 32)
				releaseMonth = uint8(temp) - 1
			}

			var releaseDay uint8 = 0xFF
			if game.ReleaseDate.Day != "" {
				temp, _ := strconv.ParseUint(game.ReleaseDate.Day, 10, 32)
				releaseDay = uint8(temp)
			}

			subtitle := ""
			if len(title) > 30 {
				wrappedTitle := wordwrap.WrapString(title, 30)
				for i, s := range strings.Split(wrappedTitle, "\n") {
					switch i {
					case 0:
						title = s
						break
					case 1:
						subtitle = s
						break
					default:
						break
					}
				}
			}

			var byteTitle [31]uint16
			tempTitle := utf16.Encode([]rune(title))
			copy(byteTitle[:], tempTitle)

			var byteSubtitle [31]uint16
			tempSubtitle := utf16.Encode([]rune(subtitle))
			copy(byteSubtitle[:], tempSubtitle)

			medal := constants.None
			if num, ok := recommendations[game.ID[:4]]; ok {
				medal = GetMedal(num.NumberOfRecommendations)
			}

			companyOffset, companyID := l.GetCompany(&game)
			ratingID := GetRatingID(game.Rating, titleType)
			descriptors := game.Rating.Descriptor
			isDSFamily := defaultTitleType == constants.NintendoDS || defaultTitleType == constants.NintendoDSiWare
			if isDSFamily && isDSiWareWithoutRating(game.ID, fullTitle) {
				ratingID = 0
				descriptors = nil
			}
			table := TitleTable{
				ID:                         id,
				TitleID:                    titleID,
				TitleType:                  titleType,
				Genre:                      l.SetGenre(&game),
				CompanyOffset:              companyOffset,
				ReleaseYear:                releaseYear,
				ReleaseMonth:               releaseMonth,
				ReleaseDay:                 releaseDay,
				RatingID:                   ratingID,
				WithFriendsFemaleSecondRow: 0,
				WithFriendsFemaleFirstRow:  0,
				WithFriendsMaleSecondRow:   0,
				WithFriendsMaleFirstRow:    0,
				WithFriendsAllSecondRow:    0,
				WithFriendsAllFirstRow:     0,
				HardcoreFemaleSecondRow:    0,
				HardcoreFemaleFirstRow:     0,
				HardcoreMaleSecondRow:      0,
				HardcoreMaleFirstRow:       0,
				HardcoreAllSecondRow:       0,
				HardcoreAllFirstRow:        0,
				GamersFemaleSecondRow:      0,
				GamersFemaleFirstRow:       0,
				GamersMaleSecondRow:        0,
				GamersMaleFirstRow:         0,
				GamersAllSecondRow:         0,
				GamersAllFirstRow:          0,
				OtherFlags:                 0,
				Unknown7:                   GetLanguageFlags(game.Languages),
				Unknown8:                   0,
				MedalType:                  medal,
				Unknown9:                   222,
				TitleName:                  byteTitle,
				Subtitle:                   byteSubtitle,
				ShortTitle:                 [31]uint16{},
			}

			table.PopulateCriteria(l, game.ID[:4])
			table.DetermineOtherFlags(game)

			l.TitleTable = append(l.TitleTable, table)
			if !generateTitles {
				continue
			}

			// DS games that have a demo get a "DS Download Service" tab on their info page.
			var demos []info.DemoTable
			if defaultTitleType == constants.NintendoDS {
				demos = MatchDemos(l.region, id, fullTitle)
			}
			// The channel appears to hide the tab for DSi-enhanced titles, so list those as DS.
			if len(demos) > 0 && table.TitleType == constants.NintendoDSi {
				table.TitleType = constants.NintendoDS
				l.TitleTable[len(l.TitleTable)-1].TitleType = constants.NintendoDS
			}

			i := info.Info{}
			i.MakeHeader(id, titleID, game.Controllers.Players, companyID, table.TitleType, table.ReleaseYear, table.ReleaseMonth, table.ReleaseDay)
			i.RatingID = table.RatingID

			videos := l.MatchVideos(game.ID, fullTitle)
			if len(videos) > 0 {
				l.TitleTable[len(l.TitleTable)-1].OtherFlags |= 2
			}
			i.MakeInfo(id, &game, fullTitle, synopsis, l.region, l.language, defaultTitleType, descriptors, recommendations, demos, videos)
		}
	}
}

// isDSiWareWithoutRating reports whether a DSi app should be listed with no age rating.
func isDSiWareWithoutRating(gameID, title string) bool {
	lowerTitle := strings.ToLower(strings.TrimSpace(title))
	for _, name := range []string{"dsi shop", "dsi browser", "flipnote studio", "photo clock", "countdown calendar"} {
		if strings.Contains(lowerTitle, name) {
			return true
		}
	}
	if len(gameID) >= 3 {
		// HNF: DSi Shop, HNG: DSi Browser, KGU: Flipnote Studio, KPC: Photo Clock
		switch strings.ToUpper(gameID[:3]) {
		case "HNF", "HNG", "KGU", "KPC":
			return true
		}
	}
	return false
}

func GetRatingID(rating gametdb.Rating, titleType constants.TitleType) uint8 {
	if titleType == constants.WiiChannel {
		return 0
	}
	if rating.Value == "" {
		// Default to E/7/B
		return 9
	}

	return gameTDBRatingToRatingID[rating.Type][rating.Value]
}

func (l *List) GetCompany(game *gametdb.Game) (uint32, uint32) {
	if len(activeCompanies) == 0 {
		activeCompanies = buildResolvedCompanies()
	}
	nintendoIdx := 0
	for i, c := range activeCompanies {
		if strings.EqualFold(c.Name, "Nintendo") {
			nintendoIdx = i
			break
		}
	}

	if len(game.ID) >= 6 {
		code := strings.ToUpper(game.ID[4:6])
		for i, company := range activeCompanies {
			if company.Code != "" && strings.EqualFold(code, company.Code) {
				return l.Header.CompanyTableOffset + (128 * uint32(i)), company.ID
			}
		}
	}

	pubNorm := normCompanyName(canonicalPublisher(game.Publisher))
	if pubNorm != "" {
		for i, company := range activeCompanies {
			cNorm := normCompanyName(company.Name)
			if cNorm != "" && (pubNorm == cNorm || strings.Contains(pubNorm, cNorm) || strings.Contains(cNorm, pubNorm)) {
				return l.Header.CompanyTableOffset + (128 * uint32(i)), company.ID
			}
		}
	}

	if len(activeCompanies) > 0 {
		return l.Header.CompanyTableOffset + (128 * uint32(nintendoIdx)), activeCompanies[nintendoIdx].ID
	}
	return l.Header.CompanyTableOffset, 12337
}

func (l *List) SetGenre(game *gametdb.Game) [3]byte {
	gameTDBToGenre := map[string]uint8{
		"arcade":               15,
		"party":                13,
		"puzzle":               5,
		"action":               1,
		"2D platformer":        1,
		"3D platformer":        1,
		"shooter":              12,
		"first-person shooter": 12,
		"third-person shooter": 12,
		"rail shooter":         12,
		"run and gun":          12,
		"shoot 'em up":         12,
		"stealth action":       1,
		"survival horror":      1,
		"sports":               4,
		"adventure":            2,
		"hidden object":        13,
		"interactive fiction":  2,
		"interactive movie":    2,
		"point-and-click":      13,
		"music":                10,
		"rhythm":               10,
		"dance":                10,
		"karaoke":              10,
		"racing":               7,
		"fighting":             14,
		"simulation":           9,
		"role-playing":         6,
		"strategy":             8,
		"traditional":          11,
		"health":               3,
		"others":               13,
	}

	genre := [3]byte{0, 0, 0}
	for i, s := range strings.Split(game.Genre, ",") {
		if i == 3 {
			break
		}

		genre[i] = gameTDBToGenre[s]
	}

	return genre
}

func (l *List) MakeNewTitleTable() {
	l.Header.NewTitleTableOffset = l.GetCurrentSize()

	var newTitles []int
	for i, title := range l.TitleTable {
		if title.ReleaseYear != 0xFFFF && title.ReleaseMonth != 0xFF &&
			title.ReleaseDay != 0xFF && title.ReleaseYear >= 2019 {
			newTitles = append(newTitles, i)
		}
	}

	releaseDate := func(i int) int {
		title := l.TitleTable[i]
		return int(title.ReleaseYear)<<16 | int(title.ReleaseMonth)<<8 | int(title.ReleaseDay)
	}
	slices.SortStableFunc(newTitles, func(a, b int) int {
		return releaseDate(b) - releaseDate(a)
	})

	titleSize := uint32(binary.Size(TitleTable{}))
	for _, i := range newTitles {
		offset := l.Header.TitleTableOffset + uint32(i)*titleSize
		l.NewTitleTable = append(l.NewTitleTable, offset)
	}

	l.Header.NumberOfNewTitleTables = uint32(len(l.NewTitleTable))
}

func GetMedal(numberOfTimesVotes int) constants.Medal {
	if numberOfTimesVotes >= 50 {
		return constants.Platinum
	} else if numberOfTimesVotes >= 35 {
		return constants.Gold
	} else if numberOfTimesVotes >= 20 {
		return constants.Silver
	} else if numberOfTimesVotes >= 15 {
		return constants.Bronze
	}

	return constants.None
}

// PopulateCriteria fills the bitfield entries in TitleTable
func (t *TitleTable) PopulateCriteria(l *List, gameId string) {
	if _, ok := recommendations[gameId]; !ok {
		return
	}

	// First we will go after the `All` category.
	// First 4 entries in the tables are the upper half.
	for i := 0; i < 4; i++ {
		// If it is none, then the bit will be set to nothing.
		if recommendations[gameId].AllRecommendations[i].IsGamers == constants.True {
			t.GamersAllFirstRow |= uint8(int(math.Pow(2, float64(i))) << i)
		} else if recommendations[gameId].AllRecommendations[i].IsGamers == constants.False {
			t.GamersAllFirstRow |= uint8(int(math.Pow(2, float64(i+1))) << i)
		}
	}

	for i := 4; i < 8; i++ {
		if recommendations[gameId].AllRecommendations[i].IsGamers == constants.True {
			t.GamersAllSecondRow |= uint8(int(math.Pow(2, float64(i))) << i)
		} else if recommendations[gameId].AllRecommendations[i].IsGamers == constants.False {
			t.GamersAllSecondRow |= uint8(int(math.Pow(2, float64(i+1))) << i)
		}
	}

	for i := 0; i < 4; i++ {
		if recommendations[gameId].AllRecommendations[i].IsHardcore == constants.True {
			t.HardcoreAllFirstRow |= uint8(int(math.Pow(2, float64(i))) << i)
		} else if recommendations[gameId].AllRecommendations[i].IsHardcore == constants.False {
			t.HardcoreAllFirstRow |= uint8(int(math.Pow(2, float64(i+1))) << i)
		}
	}

	for i := 4; i < 8; i++ {
		if recommendations[gameId].AllRecommendations[i].IsHardcore == constants.True {
			t.HardcoreAllSecondRow |= uint8(int(math.Pow(2, float64(i))) << i)
		} else if recommendations[gameId].AllRecommendations[i].IsHardcore == constants.False {
			t.HardcoreAllSecondRow |= uint8(int(math.Pow(2, float64(i+1))) << i)
		}
	}

	for i := 0; i < 4; i++ {
		if recommendations[gameId].AllRecommendations[i].IsWithFriends == constants.True {
			t.WithFriendsAllFirstRow |= uint8(int(math.Pow(2, float64(i))) << i)
		} else if recommendations[gameId].AllRecommendations[i].IsWithFriends == constants.False {
			t.WithFriendsAllFirstRow |= uint8(int(math.Pow(2, float64(i+1))) << i)
		}
	}

	for i := 4; i < 8; i++ {
		if recommendations[gameId].AllRecommendations[i].IsWithFriends == constants.True {
			t.WithFriendsAllSecondRow |= uint8(int(math.Pow(2, float64(i))) << i)
		} else if recommendations[gameId].AllRecommendations[i].IsWithFriends == constants.False {
			t.WithFriendsAllSecondRow |= uint8(int(math.Pow(2, float64(i+1))) << i)
		}
	}

	// Next is male.
	for i := 0; i < 4; i++ {
		// If it is none, then the bit will be set to nothing.
		if recommendations[gameId].MaleRecommendations[i].IsGamers == constants.True {
			t.GamersMaleFirstRow |= uint8(int(math.Pow(2, float64(i))) << i)
		} else if recommendations[gameId].MaleRecommendations[i].IsGamers == constants.False {
			t.GamersMaleFirstRow |= uint8(int(math.Pow(2, float64(i+1))) << i)
		}
	}

	for i := 4; i < 8; i++ {
		if recommendations[gameId].MaleRecommendations[i].IsGamers == constants.True {
			t.GamersMaleSecondRow |= uint8(int(math.Pow(2, float64(i))) << i)
		} else if recommendations[gameId].MaleRecommendations[i].IsGamers == constants.False {
			t.GamersMaleSecondRow |= uint8(int(math.Pow(2, float64(i+1))) << i)
		}
	}

	for i := 0; i < 4; i++ {
		if recommendations[gameId].MaleRecommendations[i].IsHardcore == constants.True {
			t.HardcoreMaleFirstRow |= uint8(int(math.Pow(2, float64(i))) << i)
		} else if recommendations[gameId].MaleRecommendations[i].IsHardcore == constants.False {
			t.HardcoreMaleFirstRow |= uint8(int(math.Pow(2, float64(i+1))) << i)
		}
	}

	for i := 4; i < 8; i++ {
		if recommendations[gameId].MaleRecommendations[i].IsHardcore == constants.True {
			t.HardcoreMaleSecondRow |= uint8(int(math.Pow(2, float64(i))) << i)
		} else if recommendations[gameId].MaleRecommendations[i].IsHardcore == constants.False {
			t.HardcoreMaleSecondRow |= uint8(int(math.Pow(2, float64(i+1))) << i)
		}
	}

	for i := 0; i < 4; i++ {
		if recommendations[gameId].MaleRecommendations[i].IsWithFriends == constants.True {
			t.WithFriendsMaleFirstRow |= uint8(int(math.Pow(2, float64(i))) << i)
		} else if recommendations[gameId].MaleRecommendations[i].IsWithFriends == constants.False {
			t.WithFriendsMaleFirstRow |= uint8(int(math.Pow(2, float64(i+1))) << i)
		}
	}

	for i := 4; i < 8; i++ {
		if recommendations[gameId].MaleRecommendations[i].IsWithFriends == constants.True {
			t.WithFriendsMaleSecondRow |= uint8(int(math.Pow(2, float64(i))) << i)
		} else if recommendations[gameId].MaleRecommendations[i].IsWithFriends == constants.False {
			t.WithFriendsMaleSecondRow |= uint8(int(math.Pow(2, float64(i+1))) << i)
		}
	}

	// Finally is female
	for i := 0; i < 4; i++ {
		// If it is none, then the bit will be set to nothing.
		if recommendations[gameId].FemaleRecommendations[i].IsGamers == constants.True {
			t.GamersFemaleFirstRow |= uint8(int(math.Pow(2, float64(i))) << i)
		} else if recommendations[gameId].FemaleRecommendations[i].IsGamers == constants.False {
			t.GamersFemaleFirstRow |= uint8(int(math.Pow(2, float64(i+1))) << i)
		}
	}

	for i := 4; i < 8; i++ {
		if recommendations[gameId].FemaleRecommendations[i].IsGamers == constants.True {
			t.GamersFemaleSecondRow |= uint8(int(math.Pow(2, float64(i))) << i)
		} else if recommendations[gameId].FemaleRecommendations[i].IsGamers == constants.False {
			t.GamersFemaleSecondRow |= uint8(int(math.Pow(2, float64(i+1))) << i)
		}
	}

	for i := 0; i < 4; i++ {
		if recommendations[gameId].FemaleRecommendations[i].IsHardcore == constants.True {
			t.HardcoreFemaleFirstRow |= uint8(int(math.Pow(2, float64(i))) << i)
		} else if recommendations[gameId].FemaleRecommendations[i].IsHardcore == constants.False {
			t.HardcoreFemaleFirstRow |= uint8(int(math.Pow(2, float64(i+1))) << i)
		}
	}

	for i := 4; i < 8; i++ {
		if recommendations[gameId].FemaleRecommendations[i].IsHardcore == constants.True {
			t.HardcoreFemaleSecondRow |= uint8(int(math.Pow(2, float64(i))) << i)
		} else if recommendations[gameId].FemaleRecommendations[i].IsHardcore == constants.False {
			t.HardcoreFemaleSecondRow |= uint8(int(math.Pow(2, float64(i+1))) << i)
		}
	}

	for i := 0; i < 4; i++ {
		if recommendations[gameId].FemaleRecommendations[i].IsWithFriends == constants.True {
			t.WithFriendsFemaleFirstRow |= uint8(int(math.Pow(2, float64(i))) << i)
		} else if recommendations[gameId].FemaleRecommendations[i].IsWithFriends == constants.False {
			t.WithFriendsFemaleFirstRow |= uint8(int(math.Pow(2, float64(i+1))) << i)
		}
	}

	for i := 4; i < 8; i++ {
		if recommendations[gameId].FemaleRecommendations[i].IsWithFriends == constants.True {
			t.WithFriendsFemaleSecondRow |= uint8(int(math.Pow(2, float64(i))) << i)
		} else if recommendations[gameId].FemaleRecommendations[i].IsWithFriends == constants.False {
			t.WithFriendsFemaleSecondRow |= uint8(int(math.Pow(2, float64(i+1))) << i)
		}
	}
}

func (t *TitleTable) DetermineOtherFlags(game gametdb.Game) {
	value := 0xFF
	mask := 0

	// One player or Multiplayer
	if game.Controllers.Players > 1 {
		mask |= 1
	}

	// Is the game online
	isOnline := false
	for _, s := range game.Features.Feature {
		if strings.Contains(s, "online") {
			isOnline = true
		}
	}

	if isOnline {
		if t.TitleType == constants.NintendoThreeDS || t.TitleType == constants.ThreeDSDownload {
			mask |= 4
		} else {
			mask |= 12
		}
	}

	// TODO: We don't have titles with any videos at the moment (or do we)
	t.OtherFlags = uint8(value & mask)
}

func GetLanguageFlags(languages string) [4]byte {
	flags := [4]byte{0xA8, 0x03, 0, 0}
	for _, s := range strings.Split(languages, ",") {
		switch strings.ToUpper(strings.TrimSpace(s)) {
		case "FR", "FRCA":
			flags[0] |= 1
		case "ES", "ESLA":
			flags[0] |= 4
		}
	}
	return flags
}
