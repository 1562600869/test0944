package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

type Actor struct {
	ID        int64  `json:"id"`
	StageName string `json:"stage_name"`
	RealName  string `json:"real_name"`
	JoinDate  string `json:"join_date"`
	Type      string `json:"type"`
}

type Play struct {
	ID         int64    `json:"id"`
	Title      string   `json:"title"`
	Type       string   `json:"type"`
	Writer     string   `json:"writer"`
	Characters []string `json:"characters"`
}

type Rehearsal struct {
	ID         int64   `json:"id"`
	PlayID     int64   `json:"play_id"`
	PlayTitle  string  `json:"play_title,omitempty"`
	Date       string  `json:"date"`
	Duration   float64 `json:"duration"`
	Attendees  []int64 `json:"attendees"`
}

type Performance struct {
	ID         int64   `json:"id"`
	PlayID     int64   `json:"play_id"`
	PlayTitle  string  `json:"play_title,omitempty"`
	Date       string  `json:"date"`
	Venue      string  `json:"venue"`
	BoxOffice  int64   `json:"box_office"`
	Cast       []int64 `json:"cast"`
}

type AttendanceRate struct {
	ActorID      int64   `json:"actor_id"`
	ActorName    string  `json:"actor_name"`
	Total        int     `json:"total"`
	Present      int     `json:"present"`
	Rate         float64 `json:"rate"`
}

func InitDB() error {
	var err error
	db, err = sql.Open("sqlite3", "./theater.db")
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}

	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	statements := []string{
		`CREATE TABLE IF NOT EXISTS actors (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			stage_name TEXT NOT NULL,
			real_name TEXT NOT NULL,
			join_date TEXT NOT NULL,
			type TEXT NOT NULL CHECK(type IN ('主演', '配角', '龙套', '技术人员'))
		)`,
		`CREATE TABLE IF NOT EXISTS plays (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			type TEXT NOT NULL CHECK(type IN ('话剧', '音乐剧', '喜剧', '悲剧', '儿童剧')),
			writer TEXT NOT NULL,
			characters TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS rehearsals (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			play_id INTEGER NOT NULL,
			date TEXT NOT NULL,
			duration REAL NOT NULL,
			attendees TEXT NOT NULL,
			FOREIGN KEY(play_id) REFERENCES plays(id)
		)`,
		`CREATE TABLE IF NOT EXISTS performances (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			play_id INTEGER NOT NULL,
			date TEXT NOT NULL,
			venue TEXT NOT NULL,
			box_office INTEGER NOT NULL DEFAULT 0,
			cast TEXT NOT NULL,
			FOREIGN KEY(play_id) REFERENCES plays(id)
		)`,
	}

	for _, stmt := range statements {
		_, err = db.Exec(stmt)
		if err != nil {
			return fmt.Errorf("create table: %w", err)
		}
	}

	log.Println("Database initialized successfully")
	return nil
}

func toJSON(v interface{}) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func fromJSON(s string, v interface{}) error {
	return json.Unmarshal([]byte(s), v)
}

func AddActor(a *Actor) error {
	res, err := db.Exec(`INSERT INTO actors (stage_name, real_name, join_date, type) VALUES (?, ?, ?, ?)`,
		a.StageName, a.RealName, a.JoinDate, a.Type)
	if err != nil {
		return err
	}
	a.ID, _ = res.LastInsertId()
	return nil
}

func ListActors() ([]Actor, error) {
	rows, err := db.Query(`SELECT id, stage_name, real_name, join_date, type FROM actors ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var actors []Actor
	for rows.Next() {
		var a Actor
		err := rows.Scan(&a.ID, &a.StageName, &a.RealName, &a.JoinDate, &a.Type)
		if err != nil {
			return nil, err
		}
		actors = append(actors, a)
	}
	return actors, nil
}

func DeleteActor(id int64) error {
	_, err := db.Exec(`DELETE FROM actors WHERE id = ?`, id)
	return err
}

func AddPlay(p *Play) error {
	res, err := db.Exec(`INSERT INTO plays (title, type, writer, characters) VALUES (?, ?, ?, ?)`,
		p.Title, p.Type, p.Writer, toJSON(p.Characters))
	if err != nil {
		return err
	}
	p.ID, _ = res.LastInsertId()
	return nil
}

func ListPlays() ([]Play, error) {
	rows, err := db.Query(`SELECT id, title, type, writer, characters FROM plays ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var plays []Play
	for rows.Next() {
		var p Play
		var charsStr string
		err := rows.Scan(&p.ID, &p.Title, &p.Type, &p.Writer, &charsStr)
		if err != nil {
			return nil, err
		}
		fromJSON(charsStr, &p.Characters)
		plays = append(plays, p)
	}
	return plays, nil
}

func DeletePlay(id int64) error {
	_, err := db.Exec(`DELETE FROM plays WHERE id = ?`, id)
	return err
}

func AddRehearsal(r *Rehearsal) error {
	res, err := db.Exec(`INSERT INTO rehearsals (play_id, date, duration, attendees) VALUES (?, ?, ?, ?)`,
		r.PlayID, r.Date, r.Duration, toJSON(r.Attendees))
	if err != nil {
		return err
	}
	r.ID, _ = res.LastInsertId()
	return nil
}

func ListRehearsals() ([]Rehearsal, error) {
	rows, err := db.Query(`
		SELECT r.id, r.play_id, r.date, r.duration, r.attendees, p.title
		FROM rehearsals r
		LEFT JOIN plays p ON r.play_id = p.id
		ORDER BY r.date DESC, r.id DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rehearsals []Rehearsal
	for rows.Next() {
		var r Rehearsal
		var attendeesStr string
		err := rows.Scan(&r.ID, &r.PlayID, &r.Date, &r.Duration, &attendeesStr, &r.PlayTitle)
		if err != nil {
			return nil, err
		}
		fromJSON(attendeesStr, &r.Attendees)
		rehearsals = append(rehearsals, r)
	}
	return rehearsals, nil
}

func DeleteRehearsal(id int64) error {
	_, err := db.Exec(`DELETE FROM rehearsals WHERE id = ?`, id)
	return err
}

func AddPerformance(p *Performance) error {
	res, err := db.Exec(`INSERT INTO performances (play_id, date, venue, box_office, cast) VALUES (?, ?, ?, ?, ?)`,
		p.PlayID, p.Date, p.Venue, p.BoxOffice, toJSON(p.Cast))
	if err != nil {
		return err
	}
	p.ID, _ = res.LastInsertId()
	return nil
}

func ListPerformances() ([]Performance, error) {
	rows, err := db.Query(`
		SELECT pf.id, pf.play_id, pf.date, pf.venue, pf.box_office, pf.cast, p.title
		FROM performances pf
		LEFT JOIN plays p ON pf.play_id = p.id
		ORDER BY pf.date DESC, pf.id DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var performances []Performance
	for rows.Next() {
		var p Performance
		var castStr string
		err := rows.Scan(&p.ID, &p.PlayID, &p.Date, &p.Venue, &p.BoxOffice, &castStr, &p.PlayTitle)
		if err != nil {
			return nil, err
		}
		fromJSON(castStr, &p.Cast)
		performances = append(performances, p)
	}
	return performances, nil
}

func DeletePerformance(id int64) error {
	_, err := db.Exec(`DELETE FROM performances WHERE id = ?`, id)
	return err
}

func GetAttendanceRate(actorID int64) (*AttendanceRate, error) {
	var actorName string
	err := db.QueryRow(`SELECT stage_name FROM actors WHERE id = ?`, actorID).Scan(&actorName)
	if err != nil {
		return nil, fmt.Errorf("actor not found: %w", err)
	}

	rows, err := db.Query(`SELECT attendees FROM rehearsals`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	total := 0
	present := 0

	for rows.Next() {
		var attendeesStr string
		err := rows.Scan(&attendeesStr)
		if err != nil {
			return nil, err
		}

		var attendees []int64
		fromJSON(attendeesStr, &attendees)

		total++
		for _, aid := range attendees {
			if aid == actorID {
				present++
				break
			}
		}
	}

	rate := 0.0
	if total > 0 {
		rate = float64(present) / float64(total) * 100
	}

	return &AttendanceRate{
		ActorID:   actorID,
		ActorName: actorName,
		Total:     total,
		Present:   present,
		Rate:      rate,
	}, nil
}
