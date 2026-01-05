package classification

import (
    "regexp"
    "strings"
)

var categoryRegex = map[string]*regexp.Regexp{
    "movies":    regexp.MustCompile(`(?i)(movie|film|cinema)`),
    "tv":        regexp.MustCompile(`(?i)(tv|series|show)`),
    "music":     regexp.MustCompile(`(?i)(music|album|song)`),
    "porn":      regexp.MustCompile(`(?i)(porn|adult|xxx)`),
    "books":     regexp.MustCompile(`(?i)(book|ebook|novel)`),
    "software":  regexp.MustCompile(`(?i)(software|app|program)`),
    "games":     regexp.MustCompile(`(?i)(game|gaming)`),
    "documents": regexp.MustCompile(`(?i)(doc|pdf|document)`),
}

func ExtractTags(name string) (string, []string) {
    tagPattern := regexp.MustCompile(`\b(4K|WEB-DL|WEBRip|BluRay|HDTV|x265|x264|AAC|AC3|MP3|FLAC|HDR|DV|Atmos)\b`)
    matches := tagPattern.FindAllString(name, -1)
    actualName := tagPattern.ReplaceAllString(name, "")
    actualName = regexp.MustCompile(`\s+`).ReplaceAllString(actualName, " ")
    return strings.TrimSpace(actualName), matches
}

func Classify(name string, tags []string, sourceCategory string, learned map[string]map[string]float64) string {
    actualName := normalizeName(name, tags)
    scores := make(map[string]float64)
    categories := []string{"movies", "tv", "music", "porn", "books", "software", "games", "documents", "other"}
    for _, cat := range categories {
        scores[cat] = 0
    }
    // Regex match
    for cat, re := range categoryRegex {
        if re.MatchString(actualName) {
            scores[cat] += 0.2
        }
    }
    // Learned tags
    for _, tag := range tags {
        if catConf, ok := learned[tag]; ok {
            for cat, conf := range catConf {
                if _, exists := scores[cat]; exists {
                    scores[cat] += conf
                }
            }
        }
    }
    // Source hint
    if sourceCategory != "" {
        if _, exists := scores[sourceCategory]; exists {
            scores[sourceCategory] += 0.1
        }
    }
    // Choose highest
    maxScore := -1.0
    bestCat := "other"
    for cat, score := range scores {
        if score > maxScore {
            maxScore = score
            bestCat = cat
        }
    }
    return bestCat
}

func normalizeName(name string, tags []string) string {
    for _, tag := range tags {
        name = strings.ReplaceAll(name, tag, "")
    }
    return strings.TrimSpace(regexp.MustCompile(`\s+`).ReplaceAllString(name, " "))
}
