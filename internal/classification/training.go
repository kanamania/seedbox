package classification

import (
    "database/sql"
    "time"
)

func Train(db *sql.DB, category string) error {
    rows, err := db.Query("SELECT t.actual_name FROM torrents t WHERE t.category = ? LIMIT 1000", category)
    if err != nil {
        return err
    }
    defer rows.Close()
    tagCounts := make(map[string]int)
    totalTorrents := 0
    for rows.Next() {
        var name string
        if err := rows.Scan(&name); err != nil {
            return err
        }
        _, tags := ExtractTags(name)
        for _, tag := range tags {
            tagCounts[tag]++
        }
        totalTorrents++
    }
    if err = rows.Err(); err != nil {
        return err
    }
    // Get global tag counts
    globalTagCounts := make(map[string]int)
    rows2, err := db.Query("SELECT tag_name, COUNT(*) FROM tags GROUP BY tag_name")
    if err != nil {
        return err
    }
    defer rows2.Close()
    for rows2.Next() {
        var tag string
        var cnt int
        if err := rows2.Scan(&tag, &cnt); err != nil {
            return err
        }
        globalTagCounts[tag] = cnt
    }
    if err = rows2.Err(); err != nil {
        return err
    }
    // Insert or update
    for tag, count := range tagCounts {
        total := globalTagCounts[tag]
        if total == 0 {
            total = count
        }
        confidence := float64(count) / float64(total)
        _, err = db.Exec("INSERT OR REPLACE INTO learned_tags (tag_name, category, count, total, confidence) VALUES (?, ?, ?, ?, ?)", tag, category, count, total, confidence)
        if err != nil {
            return err
        }
    }
    // Insert history
    _, err = db.Exec("INSERT INTO training_history (category, torrent_count, timestamp) VALUES (?, ?, ?)", category, totalTorrents, time.Now().Unix())
    return err
}

func Retrain(db *sql.DB, category string) error {
    return Train(db, category)
}

func FullRetrain(db *sql.DB) error {
    categories := []string{"movies", "tv", "music", "porn", "books", "software", "games", "documents"}
    for _, cat := range categories {
        if err := Train(db, cat); err != nil {
            return err
        }
    }
    return nil
}

func ResetLearned(db *sql.DB) error {
    _, err := db.Exec("DELETE FROM learned_tags")
    return err
}

func LoadLearned(db *sql.DB) (map[string]map[string]float64, error) {
    rows, err := db.Query("SELECT tag_name, category, confidence FROM learned_tags")
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    learned := make(map[string]map[string]float64)
    for rows.Next() {
        var tag, cat string
        var conf float64
        if err := rows.Scan(&tag, &cat, &conf); err != nil {
            return nil, err
        }
        if learned[tag] == nil {
            learned[tag] = make(map[string]float64)
        }
        learned[tag][cat] = conf
    }
    return learned, rows.Err()
}
